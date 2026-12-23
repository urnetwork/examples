package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"
)

// A package that a file names.
type mention struct {
	manager string
	name    string
	// Empty when the file names no version.
	version string
	// Whether the text is a command that installs from the registry.
	command bool
	line    int
}

// The commands that install from each manager's registry.
var installCommands = []struct {
	manager string
	pattern *regexp.Regexp
}{
	{"pypi", installPattern(`(?:pip3?|pipx|uv pip) install|(?:uv|poetry) add`)},
	{"rubygems", installPattern(`gem install|bundle add`)},
	{"crates", installPattern(`cargo (?:add|install)`)},
	{"npm", installPattern(`npm (?:install|i|add)|(?:pnpm|yarn|bun) add|npx`)},
	{"nuget", installPattern(`dotnet add package|dotnet package add|nuget install`)},
	{"vcpkg", installPattern(`vcpkg (?:add port|install)`)},
	{"conan", installPattern(`conan install`)},
	{"go", installPattern(`go (?:get|install)`)},
}

func installPattern(commands string) *regexp.Regexp {
	return regexp.MustCompile("\\b(?:" + commands + ")[ \t]+([^`\n|&;]+)")
}

// The other ways a file names a package: a dependency, an import or a
// coordinate. The first group is the name, the second its version if any.
var references = []struct {
	manager string
	files   *regexp.Regexp
	pattern *regexp.Regexp
}{
	{"rubygems", nil, regexp.MustCompile(`\bgem ["']([\w.-]+)["'](?:, ["'][<>=~ ]*([^"']+)["'])?`)},
	{"crates", regexp.MustCompile(`\.(?:toml|md)$`), regexp.MustCompile(`(?m)^\s*([\w-]+) = "=?([^"]+)"`)},
	{"crates", nil, regexp.MustCompile(`patch\.crates-io\.([\w-]+)\.`)},
	{"npm", regexp.MustCompile(`package\.json$`), regexp.MustCompile(`"(urnetwork|@urnetwork/[\w.-]+)": "([^"]+)"`)},
	{"npm", regexp.MustCompile(`\.(?:[cm]?[jt]sx?|md)$`), regexp.MustCompile(`(?:\bfrom |\bimport |\bimport\(|\brequire\()["'](@[\w.-]+/[\w.-]+|[\w.-]+)`)},
	{"nuget", nil, regexp.MustCompile(`PackageReference Include="([^"]+)"`)},
	{"maven", nil, regexp.MustCompile(`\b(io\.ur:[\w.-]+)(?::(\d[\w.-]*))?`)},
	{"cmake", nil, regexp.MustCompile(`\bfind_package\(\s*([\w.-]+)`)},
	{"cocoapods", nil, regexp.MustCompile(`\bpod ["']([^"']+)["']`)},
	{"swiftpm", nil, regexp.MustCompile(`\burl:\s*"(https://github\.com/urnetwork/[^"]+)"(?:,\s*(?:exact|from):\s*"([^"]+)")?`)},
	{"go", regexp.MustCompile(`(?:\.md|go\.mod)$`), regexp.MustCompile(`\b(github\.com/urnetwork/sdk/v\d+)[@ ](v\d[\w.-]*)`)},
}

// Maven splits a coordinate in two elements.
var mavenElements = regexp.MustCompile(`<groupId>(io\.ur)</groupId>\s*<artifactId>([^<]+)</artifactId>`)

// A package name that is ours or looks like it.
var oursPattern = regexp.MustCompile(`(?i)^(?:@?urnetwork\b|io\.ur:|github\.com/urnetwork/|https://github\.com/urnetwork/)|urnetwork[-_.]?sdk`)

// A package name in a guide's text: the SDK under a name of its own.
var quotedName = regexp.MustCompile("(?i)`(@urnetwork/[\\w-]+|urnetwork[-_.]sdk(?:[-_.]android)?)`")

var ignoredFolders = map[string]bool{
	"node_modules": true, "dist": true, "build": true, "target": true,
	"bin": true, "obj": true, "__pycache__": true, "Pods": true,
}

// Finds the packages with a name like ours that a text names.
func findMentions(path string, text string) []mention {
	var mentions []mention
	add := func(offset int, m mention) {
		if oursPattern.MatchString(m.name) {
			m.line = 1 + strings.Count(text[:offset], "\n")
			mentions = append(mentions, m)
		}
	}
	for _, install := range installCommands {
		for _, match := range install.pattern.FindAllStringSubmatchIndex(text, -1) {
			for _, m := range commandMentions(install.manager, text[match[2]:match[3]]) {
				add(match[0], m)
			}
		}
	}
	for _, reference := range references {
		if reference.files != nil && !reference.files.MatchString(path) {
			continue
		}
		for _, match := range reference.pattern.FindAllStringSubmatchIndex(text, -1) {
			m := mention{manager: reference.manager, name: text[match[2]:match[3]]}
			if 4 < len(match) && 0 <= match[4] {
				m.version = text[match[4]:match[5]]
			}
			if m.manager == "npm" {
				m = npmMention(m)
			}
			add(match[2], m)
		}
	}
	for _, match := range mavenElements.FindAllStringSubmatchIndex(text, -1) {
		add(match[0], mention{manager: "maven", name: text[match[2]:match[3]] + ":" + text[match[4]:match[5]]})
	}
	return mentions
}

// Reads the package names in an install command's arguments. A file or a
// repository is no registry package.
func commandMentions(manager string, arguments string) []mention {
	if strings.Contains(arguments, "git+") {
		return nil
	}
	var mentions []mention
	version := ""
	words := strings.Fields(arguments)
	for i := 0; i < len(words); i += 1 {
		word := strings.Trim(words[i], `"',.)`)
		if required, ok := strings.CutPrefix(word, "--requires="); ok {
			word = required
		}
		if word == "-v" || word == "--version" {
			if i+1 < len(words) {
				i += 1
				version = strings.Trim(words[i], `"',.)`)
			}
			continue
		}
		if strings.HasPrefix(word, "-") || strings.ContainsAny(word, `\*`) || strings.HasPrefix(word, ".") || strings.HasPrefix(word, "/") {
			continue
		}
		m := mention{manager: manager, name: word, command: true}
		switch manager {
		case "pypi":
			m.name, m.version, _ = strings.Cut(word, "==")
		case "crates", "go":
			m.name, m.version, _ = strings.Cut(word, "@")
		case "conan":
			m.name, m.version, _ = strings.Cut(word, "/")
		case "npm":
			if j := strings.Index(word[min(1, len(word)):], "@"); 0 <= j {
				m.name, m.version = word[:j+1], word[j+2:]
			}
			m = npmMention(m)
		case "vcpkg":
			m.name = strings.FieldsFunc(word+" ", func(r rune) bool { return r == ':' || r == '[' || r == ' ' })[0]
		}
		scoped := manager == "npm" && strings.HasPrefix(m.name, "@") || manager == "go"
		if strings.Contains(m.name, "/") && !scoped {
			continue
		}
		mentions = append(mentions, m)
	}
	for i := range mentions {
		if mentions[i].version == "" {
			mentions[i].version = version
		}
	}
	return mentions
}

// Replaces an npm alias by the package it stands for.
func npmMention(m mention) mention {
	if target, ok := strings.CutPrefix(m.version, "npm:"); ok {
		if i := strings.LastIndex(target, "@"); 0 < i {
			m.name, m.version = target[:i], target[i+1:]
		}
	}
	return m
}

// Checks every package that the repository's files name against the table.
func checkMentions(root string, table *packageTable) ([]string, error) {
	var problems []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := entry.Name()
		if entry.IsDir() {
			if path != root && (strings.HasPrefix(name, ".") || ignoredFolders[name]) {
				return fs.SkipDir
			}
			return nil
		}
		if !entry.Type().IsRegular() || name == "packages.json" || name == "package-lock.json" || name == "go.sum" {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !utf8.Valid(data) {
			return nil
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		problems = append(problems, checkText(filepath.ToSlash(relative), string(data), table)...)
		return nil
	})
	return problems, err
}

func checkText(path string, text string, table *packageTable) []string {
	var problems []string
	problem := func(line int, format string, arguments ...any) {
		problems = append(problems, fmt.Sprintf("%s:%d: ", path, line)+fmt.Sprintf(format, arguments...))
	}
	for _, m := range findMentions(path, text) {
		if table.isStranger(m.manager, m.name) {
			problem(m.line, "%s %s isn't ours", m.manager, m.name)
			continue
		}
		p := table.find(m.manager, m.name)
		if m.manager == "cmake" {
			// Conan and vcpkg install the same CMake package
			p = table.find("conan", m.name)
		}
		switch {
		case p == nil:
			problem(m.line, "%s %s isn't in packages.json", m.manager, m.name)
		case m.command && !p.Live:
			problem(m.line, "shows how to install %s from %s, where it isn't published", m.name, p.Registry)
		case releasePattern.MatchString(m.version) && m.version != p.Pin() && m.version != p.PinUntilLive && p.proofOf(m.version) == nil:
			problem(m.line, "%s %s isn't in packages.json", m.name, m.version)
		case releasePattern.MatchString(m.version) && m.version == p.Version && !p.Live:
			problem(m.line, "%s %s isn't published", m.name, m.version)
		}
	}
	for i, line := range strings.Split(text, "\n") {
		if !strings.HasSuffix(path, ".md") {
			break
		}
		for _, match := range quotedName.FindAllStringSubmatch(line, -1) {
			known, warned := false, false
			for _, p := range table.Packages {
				known = known || p.Name == match[1]
			}
			for _, s := range table.Strangers {
				warned = warned || s.Name == match[1] && strings.Contains(line, "Don't install")
			}
			if !known && !warned {
				problem(i+1, "%s isn't in packages.json", match[1])
			}
		}
	}
	return problems
}

// A version number, unlike a placeholder such as <version> or a tag such as latest.
var releasePattern = regexp.MustCompile(`^v?\d`)
