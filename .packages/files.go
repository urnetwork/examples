package main

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"text/template"
)

//go:embed guides/*.md
var guideFiles embed.FS

// A line that pins a package in the files a glob matches. "{version}" stands
// for the pinned version. Each file has the line once.
type pin struct {
	manager string
	name    string
	files   string
	line    string
}

var pins = []pin{
	{"pypi", "urnetwork", "python/*/requirements.txt", "urnetwork=={version}"},
	{"rubygems", "urnetwork", "ruby/*/Gemfile", `gem "urnetwork", "{version}"`},
	{"crates", "urnetwork", "rust/*/Cargo.toml", `urnetwork = "={version}"`},
	{"npm", "urnetwork", "javascript/*/package.json", `"urnetwork": "{version}"`},
	{"npm", "urnetwork", "typescript/*/package.json", `"urnetwork": "{version}"`},
	{"npm", "urnetwork", "javascript/messages/package-lock.json", `"urnetwork": "{version}"`},
	{"npm", "urnetwork", "typescript/messages/package-lock.json", `"urnetwork": "{version}"`},
	{"nuget", "URnetwork", "csharp/*/*.csproj", `<UrSdkVersion Condition="'$(UrSdkVersion)' == ''">{version}</UrSdkVersion>`},
	{"maven", "io.ur:urnetwork", "java/*/pom.xml", "<urnetwork.sdk.version>{version}</urnetwork.sdk.version>"},
	{"maven", "io.ur:urnetwork", "kotlin/*/build.gradle.kts", `(findProperty("sdkVersion") ?: "{version}")`},
	{"maven", "io.ur:urnetwork-android", "android/*/build.gradle.kts", `${urnetworkSdkVersion ?: "{version}"}`},
	{"swiftpm", "https://github.com/urnetwork/sdk-swift", "swift/integration/Package.swift", `environment["URNETWORK_SDK_VERSION"] ?? "{version}"`},
	{"go", "github.com/urnetwork/sdk/v2026", "go/*/go.mod", "github.com/urnetwork/sdk/v2026 {version}"},
	{"go", "github.com/urnetwork/sdk/v2026", "go/README.md", "Pin a release with `go get github.com/urnetwork/sdk/v2026@{version}`"},
	{"go", "github.com/urnetwork/sdk/v2026", "go/embed/README.md", "pins the SDK release `github.com/urnetwork/sdk/v2026 {version}`"},
}

// The installation guides. The part of each between the publication status and
// the supported platforms comes from the template guides/<language>.md.
var installationGuides = []string{
	"android", "c", "cpp", "csharp", "java", "javascript", "kotlin", "python",
	"ruby", "rust", "swift", "typescript",
}

const guideStart = "**Publication status:**"
const guideEnd = "## Supported platforms"

// The guides of the examples that install a package. One line of each says
// where the package comes from.
type exampleGuides struct {
	files   string
	manager string
	name    string
	// The installation guide, seen from the example.
	installation string
}

var packageLines = []exampleGuides{
	{"python/{integration,messages,socket,provider,embed}/README.md", "pypi", "urnetwork", "../README.md"},
	{"ruby/{integration,messages,socket,provider,embed}/README.md", "rubygems", "urnetwork", "../README.md"},
	{"rust/{integration,messages,socket,provider,embed}/README.md", "crates", "urnetwork", "../README.md"},
	{"tauri/{provider,embed}/README.md", "crates", "urnetwork", "../../rust/README.md"},
	{"csharp/{integration,messages,socket,provider,embed}/README.md", "nuget", "URnetwork", "../README.md"},
	{"java/{integration,messages,socket,provider,embed}/README.md", "maven", "io.ur:urnetwork", "../README.md"},
	{"kotlin/{integration,messages,socket,provider,embed}/README.md", "maven", "io.ur:urnetwork", "../README.md"},
	{"android/{provider,embed}/README.md", "maven", "io.ur:urnetwork-android", "../README.md"},
	{"swift/{integration,messages,socket}/README.md", "swiftpm", "https://github.com/urnetwork/sdk-swift", "../README.md"},
	{"javascript/{integration,messages,socket}/README.md", "npm", "urnetwork", "../README.md"},
	{"typescript/{integration,messages,socket}/README.md", "npm", "urnetwork", "../README.md"},
}

const packageLineStart = "**SDK package:**"

// The files in which each npm project locks its packages.
var npmLocks = []string{
	"javascript/messages/package-lock.json",
	"typescript/messages/package-lock.json",
}

// Reads the files that carry package state and brings each to the table's
// state. It returns every file's old and new text by path.
func renderFiles(root string, table *packageTable) (map[string][2]string, error) {
	files := map[string][2]string{}
	change := func(path string, edit func(string) (string, error)) error {
		texts, ok := files[path]
		if !ok {
			data, err := os.ReadFile(filepath.Join(root, path))
			if err != nil {
				return err
			}
			texts = [2]string{string(data), string(data)}
		}
		text, err := edit(texts[1])
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		texts[1] = text
		files[path] = texts
		return nil
	}

	for _, pin := range pins {
		p := table.find(pin.manager, pin.name)
		if p == nil {
			return nil, fmt.Errorf("packages.json lacks %s %s", pin.manager, pin.name)
		}
		paths, err := matches(root, pin.files)
		if err != nil {
			return nil, err
		}
		pinned := 0
		for _, path := range paths {
			err := change(path, func(text string) (string, error) {
				pattern := pin.pattern()
				switch count := len(pattern.FindAllString(text, -1)); {
				case count == 1:
					pinned += 1
					return pattern.ReplaceAllLiteralString(text, strings.ReplaceAll(pin.line, "{version}", p.Pin())), nil
				case count == 0 && strings.Contains(pin.files, "*"):
					// a project without the SDK
					return text, nil
				default:
					return "", fmt.Errorf("the line %q is there %d times", pin.line, count)
				}
			})
			if err != nil {
				return nil, err
			}
		}
		if pinned == 0 {
			return nil, fmt.Errorf("no file of %s has the line %q", pin.files, pin.line)
		}
	}

	for _, path := range npmLocks {
		if err := change(path, func(text string) (string, error) {
			return renderNpmLock(text, table)
		}); err != nil {
			return nil, err
		}
	}

	templates, err := template.New("").Funcs(template.FuncMap{"package": func(manager string, name string) (*sdkPackage, error) {
		if p := table.find(manager, name); p != nil {
			return p, nil
		}
		return nil, fmt.Errorf("packages.json lacks %s %s", manager, name)
	}}).ParseFS(guideFiles, "guides/*.md")
	if err != nil {
		return nil, err
	}
	for _, language := range installationGuides {
		var section strings.Builder
		if err := templates.ExecuteTemplate(&section, language+".md", nil); err != nil {
			return nil, err
		}
		if err := change(language+"/README.md", func(text string) (string, error) {
			start, end := strings.Index(text, guideStart), strings.Index(text, guideEnd)
			if start < 0 || end < start {
				return "", fmt.Errorf("no part from %q to %q", guideStart, guideEnd)
			}
			return text[:start] + strings.TrimSpace(section.String()) + "\n\n" + text[end:], nil
		}); err != nil {
			return nil, err
		}
	}

	linePattern := regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(packageLineStart) + `.*$`)
	for _, guides := range packageLines {
		p := table.find(guides.manager, guides.name)
		if p == nil {
			return nil, fmt.Errorf("packages.json lacks %s %s", guides.manager, guides.name)
		}
		line := packageLine(table, p, guides.installation)
		for _, path := range alternatives(guides.files) {
			if err := change(path, func(text string) (string, error) {
				if count := len(linePattern.FindAllString(text, -1)); count != 1 {
					return "", fmt.Errorf("%d lines begin with %q", count, packageLineStart)
				}
				return linePattern.ReplaceAllLiteralString(text, line), nil
			}); err != nil {
				return nil, err
			}
		}
	}
	return files, nil
}

func writeFiles(root string, table *packageTable) ([]string, error) {
	files, err := renderFiles(root, table)
	if err != nil {
		return nil, err
	}
	var paths []string
	for path, texts := range files {
		if texts[0] == texts[1] {
			continue
		}
		if err := os.WriteFile(filepath.Join(root, path), []byte(texts[1]), 0o644); err != nil {
			return paths, err
		}
		paths = append(paths, path)
	}
	sort.Strings(paths)
	return paths, nil
}

// Checks that the files are as write leaves them and that no file names a
// package or version the table lacks.
func checkFiles(root string, table *packageTable) ([]string, error) {
	files, err := renderFiles(root, table)
	if err != nil {
		return nil, err
	}
	var problems []string
	for path, texts := range files {
		if texts[0] != texts[1] {
			problems = append(problems, path+" differs from packages.json; run `go run . write`")
		}
	}
	sort.Strings(problems)
	mentions, err := checkMentions(root, table)
	return append(problems, mentions...), err
}

func (self pin) pattern() *regexp.Regexp {
	before, after, _ := strings.Cut(self.line, "{version}")
	return regexp.MustCompile(regexp.QuoteMeta(before) + "[^\"<>`\\s]+" + regexp.QuoteMeta(after))
}

// Says in one line where an example's package comes from.
func packageLine(table *packageTable, p *sdkPackage, installation string) string {
	name := "`" + p.Name + "`"
	if p.Manager == "swiftpm" {
		name = "`sdk-swift`"
	}
	local := installation + "#github-and-local-builds"
	if p.Live {
		return fmt.Sprintf("%s the project pins %s %s from [%s](%s). To use your own build, see [local builds](%s).",
			packageLineStart, name, p.Version, p.Registry, p.Page, local)
	}
	if alias := table.npmAlias(p.PinUntilLive); alias != nil {
		return fmt.Sprintf("%s the project pins [`%s`](%s) %s from npm and imports it as %s, its new name, which isn't published yet. To use your own build, see [local builds](%s).",
			packageLineStart, alias.Name, alias.Page, alias.Version, name, local)
	}
	return fmt.Sprintf("%s [build it locally](%s) first; %s isn't published on %s yet.", packageLineStart, local, name, p.Registry)
}

// Renders the package's entry in an npm lock file.
func renderNpmLock(text string, table *packageTable) (string, error) {
	p := table.find("npm", "urnetwork")
	name := ""
	if !p.Live {
		alias := table.npmAlias(p.PinUntilLive)
		if alias == nil {
			return "", fmt.Errorf("packages.json: %s stands for no live package", p.PinUntilLive)
		}
		p = alias
		name = fmt.Sprintf("      \"name\": %q,\n", p.Name)
	}
	file := fmt.Sprintf("%s-%s.tgz", p.Name[strings.LastIndex(p.Name, "/")+1:], p.Version)
	integrity := p.Proof[file]
	if integrity == "" {
		return "", fmt.Errorf("packages.json has no proof for %s", file)
	}
	pattern := regexp.MustCompile(`(?m)^    "node_modules/urnetwork": \{\n(?:      "name": [^\n]*\n)?      "version": [^\n]*\n      "resolved": [^\n]*\n      "integrity": [^\n]*\n`)
	if count := len(pattern.FindAllString(text, -1)); count != 1 {
		return "", fmt.Errorf("urnetwork is locked %d times", count)
	}
	return pattern.ReplaceAllLiteralString(text, fmt.Sprintf(
		"    \"node_modules/urnetwork\": {\n%s      \"version\": %q,\n      \"resolved\": \"https://registry.npmjs.org/%s/-/%s\",\n      \"integrity\": %q,\n",
		name, p.Version, p.Name, file, integrity)), nil
}

// Expands one {a,b} group.
func alternatives(files string) []string {
	before, rest, ok := strings.Cut(files, "{")
	if !ok {
		return []string{files}
	}
	group, after, _ := strings.Cut(rest, "}")
	var paths []string
	for _, alternative := range strings.Split(group, ",") {
		paths = append(paths, before+alternative+after)
	}
	return paths
}

// The files a glob matches, by their paths from the root.
func matches(root string, files string) ([]string, error) {
	found, err := filepath.Glob(filepath.Join(root, files))
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, path := range found {
		path, err := filepath.Rel(root, path)
		if err != nil {
			return nil, err
		}
		paths = append(paths, filepath.ToSlash(path))
	}
	return paths, nil
}
