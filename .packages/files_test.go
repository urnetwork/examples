package main

import (
	"crypto/sha256"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func sumOf(text string) string {
	return fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(text)))
}

func repositoryTable(t *testing.T) *packageTable {
	t.Helper()
	table, err := readTable(filepath.Join("..", "packages.json"))
	if err != nil {
		t.Fatal(err)
	}
	return table
}

// The table before any package of the new names was published, whatever is live
// in the repository.
func unpublishedTable(t *testing.T) *packageTable {
	t.Helper()
	table := repositoryTable(t)
	for _, p := range table.Packages {
		if p.PinUntilLive != "" {
			p.Live, p.Proof = false, map[string]string{}
		}
	}
	return table
}

func TestRepositoryFollowsTheTable(t *testing.T) {
	problems, err := checkFiles("..", repositoryTable(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, problem := range problems {
		t.Error(problem)
	}
}

// Sets one package live without its real checksums.
func setLive(p *sdkPackage) {
	p.Live = true
	if len(p.Proof) == 0 {
		p.Proof = map[string]string{fmt.Sprintf("%s-%s.tgz", p.Name, p.Version): "sha512-test=="}
	}
}

// Turning a package on changes its guides and pins and leaves no text that
// says it isn't published.
func TestTurnOnEachPackage(t *testing.T) {
	for i, p := range unpublishedTable(t).Packages {
		if p.Live {
			continue
		}
		t.Run(p.Manager+" "+p.Name, func(t *testing.T) {
			before, err := renderFiles("..", unpublishedTable(t))
			if err != nil {
				t.Fatal(err)
			}
			table := unpublishedTable(t)
			setLive(table.Packages[i])
			after, err := renderFiles("..", table)
			if err != nil {
				t.Fatal(err)
			}
			changed, shown := 0, false
			for path, texts := range after {
				if texts[1] == before[path][1] {
					continue
				}
				changed += 1
				shown = shown || strings.Contains(texts[1], table.Packages[i].InstallCommand())
				for _, problem := range checkText(path, texts[1], table) {
					t.Error(problem)
				}
				if strings.Contains(texts[1], "`"+p.Name+"` isn't published on "+p.Registry) {
					t.Errorf("%s still says that %s isn't published on %s", path, p.Name, p.Registry)
				}
			}
			if changed == 0 || !shown {
				t.Fatalf("%d files changed, install command shown: %t", changed, shown)
			}
		})
	}
}

func TestTurnOnEveryPackage(t *testing.T) {
	table := repositoryTable(t)
	for _, p := range table.Packages {
		if !p.Live {
			setLive(p)
		}
	}
	files, err := renderFiles("..", table)
	if err != nil {
		t.Fatal(err)
	}
	for path, texts := range files {
		if strings.HasSuffix(path, ".md") && strings.Contains(texts[1], "published yet") {
			t.Errorf("%s still says that a package isn't published", path)
		}
		for _, problem := range checkText(path, texts[1], table) {
			t.Error(problem)
		}
	}
}

func TestPackagesNamedInText(t *testing.T) {
	table := unpublishedTable(t)
	for _, test := range []struct {
		path string
		text string
		want []string
	}{
		{"a.md", "gem install urnetwork-tools", []string{"a.md:1: rubygems urnetwork-tools isn't in packages.json"}},
		{"a.md", "one\n`npm install @urnetwork/react`", []string{
			"a.md:2: npm @urnetwork/react isn't in packages.json"}},
		{"a.md", "pip install urnetwork-sdk", []string{"a.md:1: pypi urnetwork-sdk isn't ours"}},
		{"a.md", "**Don't install `urnetwork-sdk` from PyPI.**", nil},
		{"a.md", "The `urnetwork-sdk` crate", []string{"a.md:1: urnetwork-sdk isn't in packages.json"}},
		{"a.md", "pod 'URnetworkSdk', '1.0'", []string{"a.md:1: cocoapods URnetworkSdk isn't in packages.json"}},
		{"a.md", "pip install urnetwork", []string{"a.md:1: shows how to install urnetwork from PyPI, where it isn't published"}},
		{"a.md", "dotnet add package URnetwork --version 2026.12.22", []string{"a.md:1: shows how to install URnetwork from NuGet, where it isn't published"}},
		{"a.md", "npm install urnetwork@npm:@urnetwork/sdk@2026.12.22-1131888770", nil},
		{"a.md", "npm install @urnetwork/sdk@2026.1.1-1", []string{"a.md:1: @urnetwork/sdk 2026.1.1-1 isn't in packages.json"}},
		{"a.md", "go get github.com/urnetwork/sdk/v2026@v2026.9.14-1046068620", []string{
			"a.md:1: github.com/urnetwork/sdk/v2026 v2026.9.14-1046068620 isn't in packages.json",
			"a.md:1: github.com/urnetwork/sdk/v2026 v2026.9.14-1046068620 isn't in packages.json"}},
		{"a.md", "go get github.com/urnetwork/sdk/v2026@latest", nil},
		{"a.md", "implementation(\"io.ur:urnetwork:2026.12.22\")", []string{"a.md:1: io.ur:urnetwork 2026.12.22 isn't published"}},
		{"a.md", "implementation(\"io.ur:urnetwork-sdk:0.0.1-dev.0\")", []string{"a.md:1: maven io.ur:urnetwork-sdk isn't in packages.json"}},
		{"pom.xml", "<groupId>io.ur</groupId><artifactId>urnetwork-sdk</artifactId>", []string{"pom.xml:1: maven io.ur:urnetwork-sdk isn't in packages.json"}},
		{"Cargo.toml", "urnetwork-sdk = \"0.0.1-dev.0\"", []string{"Cargo.toml:1: crates urnetwork-sdk isn't in packages.json"}},
		{"Cargo.toml", "urnetwork-embed-example = { path = \"../embed\" }", nil},
		{"a.csproj", "<PackageReference Include=\"URnetwork.SDK\" />", []string{"a.csproj:1: nuget URnetwork.SDK isn't in packages.json"}},
		{"CMakeLists.txt", "find_package(urnetwork-sdk CONFIG REQUIRED)", []string{"CMakeLists.txt:1: cmake urnetwork-sdk isn't in packages.json"}},
		{"main.mjs", "import {URNetwork} from \"@urnetwork/client\";", []string{"main.mjs:1: npm @urnetwork/client isn't in packages.json"}},
		{"main.mjs", "import url from \"urnetwork/wasm/sdk.wasm?url\";", nil},
		{"a.md", "pip install 'urnetwork @ git+https://github.com/urnetwork/sdk.git@<commit>#subdirectory=python'", nil},
		{"a.md", "gem install sdk/ruby/dist/artifacts/*.gem", nil},
		{"a.md", "npm install axios undici", nil},
	} {
		if problems := checkText(test.path, test.text, table); !slices.Equal(problems, test.want) {
			t.Errorf("%s: %q\n got %q\nwant %q", test.path, test.text, problems, test.want)
		}
	}
}

func TestTableThatContradictsItself(t *testing.T) {
	for _, test := range []struct {
		edit func(*packageTable)
		want string
	}{
		{func(table *packageTable) { table.Packages[0].Live = true }, "live without a proof"},
		{func(table *packageTable) { table.Packages[0].Version = "0.0.0.dev0" }, "placeholder"},
		{func(table *packageTable) { table.Packages[0].PinUntilLive = "" }, "no pin_until_live"},
		{func(table *packageTable) { table.Packages = append(table.Packages, table.Packages[0]) }, "listed twice"},
		{func(table *packageTable) {
			table.Strangers = append(table.Strangers, stranger{"pypi", "urnetwork"})
		}, "both ours and a stranger's"},
	} {
		table := unpublishedTable(t)
		test.edit(table)
		if err := table.validate(); err == nil || !strings.Contains(err.Error(), test.want) {
			t.Errorf("got %v, want %q", err, test.want)
		}
	}
}
