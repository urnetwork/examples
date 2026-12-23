package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const testVersion = "2026.12.22"

// One package on a fake registry: each version's files and their checksums.
type fakeVersions map[string]map[string]string

// Answers as the registry of the package's manager does.
func fakeAnswers(p *sdkPackage, versions fakeVersions, address string) map[string]string {
	encode := func(value any) string {
		data, err := json.Marshal(value)
		if err != nil {
			panic(err)
		}
		return string(data)
	}
	type object = map[string]any
	answers := map[string]string{}
	if len(versions) == 0 {
		return answers
	}
	hex := func(sum string) string { return strings.TrimPrefix(sum, "sha256:") }
	var numbers []string
	for version := range versions {
		numbers = append(numbers, version)
	}
	switch p.Manager {
	case "pypi":
		answers["/simple/"+p.Name+"/"] = encode(object{"versions": numbers})
		for version, sums := range versions {
			var urls []object
			for file, sum := range sums {
				urls = append(urls, object{"filename": file, "digests": object{"sha256": hex(sum)}})
			}
			answers["/pypi/"+p.Name+"/"+version+"/json"] = encode(object{"urls": urls})
		}
	case "rubygems":
		var gems []object
		for version, sums := range versions {
			for file, sum := range sums {
				platform := strings.TrimPrefix(strings.TrimSuffix(strings.TrimPrefix(file, p.Name+"-"+version), ".gem"), "-")
				if platform == "" {
					platform = "ruby"
				}
				gems = append(gems, object{"number": version, "platform": platform, "sha": hex(sum)})
			}
		}
		answers["/api/v1/versions/"+p.Name+".json"] = encode(gems)
	case "crates":
		var releases []object
		for version, sums := range versions {
			releases = append(releases, object{"num": version, "checksum": hex(sums[p.Name+"-"+version+".crate"])})
		}
		answers["/api/v1/crates/"+p.Name] = encode(object{"versions": releases})
	case "npm":
		releases := object{}
		for version, sums := range versions {
			for file, sum := range sums {
				releases[version] = object{"dist": object{"tarball": "https://registry.npmjs.org/x/-/" + file, "integrity": sum}}
			}
		}
		answers["/"+p.Name] = encode(object{"versions": releases})
	case "nuget":
		id := strings.ToLower(p.Name)
		answers["/v3-flatcontainer/"+id+"/index.json"] = encode(object{"versions": numbers})
		for version, sums := range versions {
			answers["/query"] = encode(object{"data": []object{{"id": p.Name, "owners": []string{sums["owner"]}}}})
			answers["/v3/registration5-gz-semver2/"+id+"/"+version+".json"] = encode(object{"catalogEntry": address + "/catalog/" + version})
			answers["/catalog/"+version] = encode(object{
				"packageHash": strings.TrimPrefix(sums[id+"."+version+".nupkg"], "sha512-"), "packageHashAlgorithm": "SHA512"})
		}
	case "maven":
		_, artifact, _ := strings.Cut(p.Name, ":")
		base := "/io/ur/" + artifact
		answers[base+"/maven-metadata.xml"] = "<metadata><versioning><versions><version>" +
			strings.Join(numbers, "</version><version>") + "</version></versions></versioning></metadata>"
		for version, sums := range versions {
			for file, sum := range sums {
				answers[base+"/"+version+"/"+file+".sha256"] = hex(sum) + "\n"
			}
		}
	case "conan":
		for version, sums := range versions {
			answers["/v2/conans/"+p.Name+"/"+version+"/_/_/latest"] = encode(object{"revision": sums["recipe"]})
		}
	case "vcpkg":
		var releases []object
		for version, sums := range versions {
			releases = append(releases, object{"version-semver": version, "git-tree": sums["port"]})
		}
		answers["/urnetwork/vcpkg-registry/HEAD/versions/u-/"+p.Name+".json"] = encode(object{"versions": releases})
	case "swiftpm":
		for version, sums := range versions {
			answers["/urnetwork/sdk-swift/"+version+"/Package.swift"] = sums["text"]
		}
	case "go":
		for version, sums := range versions {
			answers["/lookup/"+p.Name+"@"+version] = fmt.Sprintf("1\n%s %s %s\n%s %s/go.mod h1:mod=\n", p.Name, version, sums["module"], p.Name, version)
		}
	}
	return answers
}

func fakeRegistries(t *testing.T, p *sdkPackage, versions fakeVersions) *registries {
	t.Helper()
	var answers map[string]string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		text, ok := answers[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, text)
	}))
	t.Cleanup(server.Close)
	answers = fakeAnswers(p, versions, server.URL)
	fake := &registries{client: server.Client(), bases: map[string]string{}}
	for name := range publicRegistries().bases {
		fake.bases[name] = server.URL
	}
	return fake
}

// A package of each manager, with the checksums of our files and a stranger's.
func testPackages() []struct {
	p     *sdkPackage
	other map[string]string
	files map[string]string
} {
	type entry = struct {
		p     *sdkPackage
		other map[string]string
		files map[string]string
	}
	one := func(manager string, name string, file string, ours string, other string) entry {
		return entry{
			p:     &sdkPackage{Manager: manager, Registry: manager, Name: name, Version: testVersion, Live: true, Install: "x", Proof: map[string]string{file: ours}},
			files: map[string]string{file: ours},
			other: map[string]string{file: other},
		}
	}
	entries := []entry{
		one("pypi", "urnetwork", "urnetwork-2026.12.22-py3-none-any.whl", "sha256:aa", "sha256:bb"),
		one("rubygems", "urnetwork", "urnetwork-2026.12.22-arm64-darwin.gem", "sha256:aa", "sha256:bb"),
		one("crates", "urnetwork", "urnetwork-2026.12.22.crate", "sha256:aa", "sha256:bb"),
		one("npm", "urnetwork", "urnetwork-2026.12.22.tgz", "sha512-aa==", "sha512-bb=="),
		one("nuget", "URnetwork", "urnetwork.2026.12.22.nupkg", "sha512-aa==", "sha512-bb=="),
		one("maven", "io.ur:urnetwork", "urnetwork-2026.12.22.jar", "sha256:aa", "sha256:bb"),
		one("conan", "urnetwork", "recipe", "aa", "bb"),
		one("vcpkg", "urnetwork", "port", "aa", "bb"),
		one("swiftpm", "https://github.com/urnetwork/sdk-swift", "Package.swift", "", ""),
		one("go", "github.com/urnetwork/sdk/v2026", "module", "h1:aa=", "h1:bb="),
	}
	for _, e := range entries {
		switch e.p.Manager {
		case "nuget":
			e.p.Proof["owner"] = "URnetwork"
			e.files["owner"] = "URnetwork"
			e.other["owner"] = "someone"
		case "swiftpm":
			// the checksum is taken from the manifest's text
			e.p.Proof["Package.swift"] = sumOf("ours")
			e.files["text"] = "ours"
			e.other["text"] = "another"
		}
	}
	return entries
}

func TestLivePackages(t *testing.T) {
	for _, entry := range testPackages() {
		placeholderVersion := "0.0.0-reserved.0"
		if entry.p.Manager == "go" {
			placeholderVersion = "v" + placeholderVersion
		}
		// these managers are asked for one version and don't list the others
		single := entry.p.Manager == "conan" || entry.p.Manager == "swiftpm" || entry.p.Manager == "go"
		placeholderText := "holds only our placeholder"
		if single {
			placeholderText = "doesn't exist"
		}
		for _, test := range []struct {
			name     string
			versions fakeVersions
			want     string
			failed   bool
		}{
			{"ours", fakeVersions{testVersion: entry.files}, "exists and is ours", false},
			{"stranger", fakeVersions{testVersion: entry.other}, "isn't ours", true},
			{"placeholder", fakeVersions{placeholderVersion: entry.files}, placeholderText, true},
			{"missing", nil, "doesn't exist", true},
		} {
			t.Run(entry.p.Manager+" "+test.name, func(t *testing.T) {
				answers := fakeRegistries(t, entry.p, test.versions).check(context.Background(), &packageTable{Packages: []*sdkPackage{entry.p}})
				if len(answers) != 1 || answers[0].failed != test.failed || !strings.Contains(answers[0].text, test.want) {
					t.Fatalf("got %+v, want %q, failed %t", answers, test.want, test.failed)
				}
			})
		}
	}
}

func TestLivePackageNeedsProof(t *testing.T) {
	p := testPackages()[0].p
	files := testPackages()[0].files
	p.Proof = nil
	answers := fakeRegistries(t, p, fakeVersions{testVersion: files}).check(context.Background(), &packageTable{Packages: []*sdkPackage{p}})
	if !answers[0].failed || !strings.Contains(answers[0].text, "no recorded proof") {
		t.Fatal(answers)
	}
}

func TestFileThatIsNotRecorded(t *testing.T) {
	p := testPackages()[0].p
	files := map[string]string{"urnetwork-2026.12.22.tar.gz": "sha256:cc"}
	for file, sum := range p.Proof {
		files[file] = sum
	}
	answers := fakeRegistries(t, p, fakeVersions{testVersion: files}).check(context.Background(), &packageTable{Packages: []*sdkPackage{p}})
	if !answers[0].failed || !strings.Contains(answers[0].text, "urnetwork-2026.12.22.tar.gz (sha256:cc), which isn't recorded") {
		t.Fatal(answers)
	}
}

func TestEarlierVersionIsChecked(t *testing.T) {
	p := testPackages()[9].p
	p.Earlier = []earlierVersion{{Version: "2026.10.30", Proof: map[string]string{"module": "h1:earlier="}}}
	answers := fakeRegistries(t, p, fakeVersions{testVersion: p.Proof, "2026.10.30": {"module": "h1:other="}}).
		check(context.Background(), &packageTable{Packages: []*sdkPackage{p}})
	if len(answers) != 2 || answers[0].failed || !answers[1].failed {
		t.Fatal(answers)
	}
}

func TestPackagesThatAreNotLive(t *testing.T) {
	for _, test := range []struct {
		name     string
		versions fakeVersions
		want     string
		failed   bool
	}{
		{"free", nil, "not published yet", false},
		{"placeholder", fakeVersions{"0.0.0.dev0": {}}, "not published yet", false},
		{"published", fakeVersions{testVersion: {}}, "set live", false},
		{"stranger", fakeVersions{"0.1.3": {}}, "which we didn't publish", true},
	} {
		t.Run(test.name, func(t *testing.T) {
			p := testPackages()[0].p
			p.Live, p.PinUntilLive = false, "0.0.1.dev0"
			answers := fakeRegistries(t, p, test.versions).check(context.Background(), &packageTable{Packages: []*sdkPackage{p}})
			if answers[0].failed != test.failed || !strings.Contains(answers[0].text, test.want) {
				t.Fatal(answers)
			}
		})
	}
}

func TestRegistryWithoutAnAnswer(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "busy", http.StatusServiceUnavailable)
	}))
	defer server.Close()
	p := testPackages()[0].p
	fake := &registries{client: server.Client(), bases: map[string]string{"pypi": server.URL}}
	for _, live := range []bool{true, false} {
		p.Live = live
		answers := fake.check(context.Background(), &packageTable{Packages: []*sdkPackage{p}})
		if answers[0].failed != live || !strings.Contains(answers[0].text, "no answer") {
			t.Fatal(live, answers)
		}
	}
}
