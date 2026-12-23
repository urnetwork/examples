package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"slices"
	"sort"
	"strings"
	"time"
)

// The public registries, read without credentials. Each base URL can point to
// another server in a test.
type registries struct {
	client *http.Client
	bases  map[string]string
}

func publicRegistries() *registries {
	return &registries{
		client: &http.Client{Timeout: 30 * time.Second},
		bases: map[string]string{
			"pypi":         "https://pypi.org",
			"rubygems":     "https://rubygems.org",
			"crates":       "https://crates.io",
			"npm":          "https://registry.npmjs.org",
			"nuget":        "https://api.nuget.org",
			"nuget-search": "https://azuresearch-usnc.nuget.org",
			"maven":        "https://repo1.maven.org/maven2",
			"conan":        "https://urnetwork.jfrog.io/artifactory/api/conan/conan-local",
			"github-raw":   "https://raw.githubusercontent.com",
			"go":           "https://sum.golang.org",
		},
	}
}

// What a registry says about a package.
type published struct {
	versions []string
	// The checksum of each file of the version asked for.
	sums map[string]string
}

// The registry has no package or version of that name.
var errMissing = errors.New("not found")

// What the check learned about one version of a package.
type answer struct {
	name   string
	text   string
	failed bool
}

func (self answer) String() string {
	return self.name + ": " + self.text
}

// Asks the registries about every package in the table. A live version must
// exist and have exactly the recorded files. A name that isn't live must still
// be free or hold only our placeholder.
func (self *registries) check(ctx context.Context, table *packageTable) []answer {
	var answers []answer
	for _, p := range table.Packages {
		versions := []string{p.Version}
		for _, earlier := range p.Earlier {
			versions = append(versions, earlier.Version)
		}
		for _, version := range versions {
			found, err := self.ask(ctx, p, version)
			text, failed := judge(p, version, found, err)
			answers = append(answers, answer{p.Manager + " " + p.Name + " " + version, text, failed})
		}
	}
	return answers
}

func judge(p *sdkPackage, version string, found *published, err error) (string, bool) {
	if err != nil && !errors.Is(err, errMissing) {
		return "no answer: " + err.Error(), p.Live
	}
	var versions []string
	if err == nil {
		versions = found.versions
	}
	releases := slices.DeleteFunc(slices.Clone(versions), placeholder)
	if !p.Live {
		switch {
		case slices.Contains(releases, version):
			return "published; record its proof and set live", false
		case 0 < len(releases):
			return fmt.Sprintf("holds %s, which we didn't publish", strings.Join(releases, ", ")), true
		}
		return "not published yet", false
	}
	if !slices.Contains(releases, version) {
		if 0 < len(versions) && len(releases) == 0 {
			return "holds only our placeholder", true
		}
		return "doesn't exist", true
	}
	proof := p.proofOf(version)
	if len(proof) == 0 {
		return "has no recorded proof that it is ours", true
	}
	for _, file := range sortedKeys(proof) {
		if sum, ok := found.sums[file]; !ok {
			return fmt.Sprintf("isn't ours: it has no %s", file), true
		} else if sum != proof[file] {
			return fmt.Sprintf("isn't ours: %s is %s and not %s", file, sum, proof[file]), true
		}
	}
	for _, file := range sortedKeys(found.sums) {
		if _, ok := proof[file]; !ok {
			return fmt.Sprintf("has %s (%s), which isn't recorded", file, found.sums[file]), true
		}
	}
	return "exists and is ours", false
}

func (self *registries) ask(ctx context.Context, p *sdkPackage, version string) (*published, error) {
	switch p.Manager {
	case "pypi":
		return self.askPypi(ctx, p.Name, version)
	case "rubygems":
		return self.askRubygems(ctx, p.Name, version)
	case "crates":
		return self.askCrates(ctx, p.Name, version)
	case "npm":
		return self.askNpm(ctx, p.Name, version)
	case "nuget":
		return self.askNuget(ctx, p.Name, version)
	case "maven":
		return self.askMaven(ctx, p, version)
	case "conan":
		return self.askConan(ctx, p.Name, version)
	case "vcpkg":
		return self.askVcpkg(ctx, p.Name, version)
	case "swiftpm":
		return self.askSwift(ctx, p.Name, version)
	case "go":
		return self.askGo(ctx, p.Name, version)
	}
	return nil, fmt.Errorf("unknown manager %q", p.Manager)
}

func (self *registries) askPypi(ctx context.Context, name string, version string) (*published, error) {
	var project struct {
		Versions []string `json:"versions"`
	}
	if err := self.getJson(ctx, self.bases["pypi"]+"/simple/"+name+"/", "application/vnd.pypi.simple.v1+json", &project); err != nil {
		return nil, err
	}
	found := &published{versions: project.Versions, sums: map[string]string{}}
	if !slices.Contains(found.versions, version) {
		return found, nil
	}
	var release struct {
		Urls []struct {
			Filename string            `json:"filename"`
			Digests  map[string]string `json:"digests"`
		} `json:"urls"`
	}
	if err := self.getJson(ctx, self.bases["pypi"]+"/pypi/"+name+"/"+version+"/json", "", &release); err != nil {
		return nil, err
	}
	for _, file := range release.Urls {
		found.sums[file.Filename] = "sha256:" + file.Digests["sha256"]
	}
	return found, nil
}

func (self *registries) askRubygems(ctx context.Context, name string, version string) (*published, error) {
	var gems []struct {
		Number   string `json:"number"`
		Platform string `json:"platform"`
		Sha      string `json:"sha"`
	}
	if err := self.getJson(ctx, self.bases["rubygems"]+"/api/v1/versions/"+name+".json", "", &gems); err != nil {
		return nil, err
	}
	found := &published{sums: map[string]string{}}
	for _, gem := range gems {
		found.versions = append(found.versions, gem.Number)
		if gem.Number != version {
			continue
		}
		file := name + "-" + version
		if gem.Platform != "ruby" {
			file += "-" + gem.Platform
		}
		found.sums[file+".gem"] = "sha256:" + gem.Sha
	}
	return found, nil
}

func (self *registries) askCrates(ctx context.Context, name string, version string) (*published, error) {
	var crate struct {
		Versions []struct {
			Num      string `json:"num"`
			Checksum string `json:"checksum"`
			Yanked   bool   `json:"yanked"`
		} `json:"versions"`
	}
	if err := self.getJson(ctx, self.bases["crates"]+"/api/v1/crates/"+name, "", &crate); err != nil {
		return nil, err
	}
	found := &published{sums: map[string]string{}}
	for _, release := range crate.Versions {
		if release.Yanked {
			continue
		}
		found.versions = append(found.versions, release.Num)
		if release.Num == version {
			found.sums[name+"-"+version+".crate"] = "sha256:" + release.Checksum
		}
	}
	return found, nil
}

func (self *registries) askNpm(ctx context.Context, name string, version string) (*published, error) {
	var project struct {
		Versions map[string]struct {
			Dist struct {
				Tarball   string `json:"tarball"`
				Integrity string `json:"integrity"`
			} `json:"dist"`
		} `json:"versions"`
	}
	if err := self.getJson(ctx, self.bases["npm"]+"/"+url.PathEscape(name), "", &project); err != nil {
		return nil, err
	}
	found := &published{sums: map[string]string{}}
	for number, release := range project.Versions {
		found.versions = append(found.versions, number)
		if number == version {
			found.sums[path.Base(release.Dist.Tarball)] = release.Dist.Integrity
		}
	}
	return found, nil
}

// NuGet signs a package again when it is published, so its checksum is known
// only afterwards. The owner is a second proof that is known before.
func (self *registries) askNuget(ctx context.Context, name string, version string) (*published, error) {
	id := strings.ToLower(name)
	found := &published{sums: map[string]string{}}
	var index struct {
		Versions []string `json:"versions"`
	}
	if err := self.getJson(ctx, self.bases["nuget"]+"/v3-flatcontainer/"+id+"/index.json", "", &index); err != nil {
		return nil, err
	}
	found.versions = index.Versions
	if !slices.Contains(found.versions, version) {
		return found, nil
	}
	var search struct {
		Data []struct {
			Id     string   `json:"id"`
			Owners []string `json:"owners"`
		} `json:"data"`
	}
	query := "/query?prerelease=true&semVerLevel=2.0.0&q=" + url.QueryEscape("packageid:"+name)
	if err := self.getJson(ctx, self.bases["nuget-search"]+query, "", &search); err != nil {
		return nil, err
	}
	for _, result := range search.Data {
		if result.Id == name {
			found.sums["owner"] = strings.Join(result.Owners, ", ")
		}
	}
	var release struct {
		CatalogEntry string `json:"catalogEntry"`
	}
	if err := self.getJson(ctx, self.bases["nuget"]+"/v3/registration5-gz-semver2/"+id+"/"+version+".json", "", &release); err != nil {
		return nil, err
	}
	var entry struct {
		PackageHash          string `json:"packageHash"`
		PackageHashAlgorithm string `json:"packageHashAlgorithm"`
	}
	if err := self.getJson(ctx, release.CatalogEntry, "", &entry); err != nil {
		return nil, err
	}
	found.sums[id+"."+version+".nupkg"] = strings.ToLower(entry.PackageHashAlgorithm) + "-" + entry.PackageHash
	return found, nil
}

// Maven Central lists no checksums, so this reads the one beside each recorded
// file, or beside the POM when none is recorded.
func (self *registries) askMaven(ctx context.Context, p *sdkPackage, version string) (*published, error) {
	group, artifact, _ := strings.Cut(p.Name, ":")
	base := self.bases["maven"] + "/" + strings.ReplaceAll(group, ".", "/") + "/" + artifact
	data, err := self.get(ctx, base+"/maven-metadata.xml", "")
	if err != nil {
		return nil, err
	}
	var metadata struct {
		Versions []string `xml:"versioning>versions>version"`
	}
	if err := xml.Unmarshal(data, &metadata); err != nil {
		return nil, err
	}
	found := &published{versions: metadata.Versions, sums: map[string]string{}}
	if !slices.Contains(found.versions, version) {
		return found, nil
	}
	files := sortedKeys(p.proofOf(version))
	if len(files) == 0 {
		files = []string{artifact + "-" + version + ".pom"}
	}
	for _, file := range files {
		sum, err := self.get(ctx, base+"/"+version+"/"+file+".sha256", "")
		if errors.Is(err, errMissing) {
			continue
		}
		if err != nil {
			return nil, err
		}
		found.sums[file] = "sha256:" + strings.TrimSpace(string(sum))
	}
	return found, nil
}

// The revision is Conan's checksum of the recipe and its sources.
func (self *registries) askConan(ctx context.Context, name string, version string) (*published, error) {
	var recipe struct {
		Revision string `json:"revision"`
	}
	if err := self.getJson(ctx, self.bases["conan"]+"/v2/conans/"+name+"/"+version+"/_/_/latest", "", &recipe); err != nil {
		return nil, err
	}
	return &published{versions: []string{version}, sums: map[string]string{"recipe": recipe.Revision}}, nil
}

// The registry records the git tree of each version's port.
func (self *registries) askVcpkg(ctx context.Context, name string, version string) (*published, error) {
	var port struct {
		Versions []struct {
			Version       string `json:"version"`
			VersionSemver string `json:"version-semver"`
			GitTree       string `json:"git-tree"`
		} `json:"versions"`
	}
	address := self.bases["github-raw"] + "/urnetwork/vcpkg-registry/HEAD/versions/" + name[:1] + "-/" + name + ".json"
	if err := self.getJson(ctx, address, "", &port); err != nil {
		return nil, err
	}
	found := &published{sums: map[string]string{}}
	for _, release := range port.Versions {
		number := release.VersionSemver + release.Version
		found.versions = append(found.versions, number)
		if number == version && found.sums["port"] == "" {
			found.sums["port"] = release.GitTree
		}
	}
	return found, nil
}

// The manifest at the version's tag holds the checksum of the XCFramework.
func (self *registries) askSwift(ctx context.Context, name string, version string) (*published, error) {
	repository := strings.TrimPrefix(name, "https://github.com")
	manifest, err := self.get(ctx, self.bases["github-raw"]+repository+"/"+version+"/Package.swift", "")
	if err != nil {
		return nil, err
	}
	return &published{versions: []string{version}, sums: map[string]string{
		"Package.swift": fmt.Sprintf("sha256:%x", sha256.Sum256(manifest)),
	}}, nil
}

func (self *registries) askGo(ctx context.Context, name string, version string) (*published, error) {
	data, err := self.get(ctx, self.bases["go"]+"/lookup/"+name+"@"+version, "")
	if err != nil {
		return nil, err
	}
	found := &published{versions: []string{version}, sums: map[string]string{}}
	for _, line := range strings.Split(string(data), "\n") {
		if fields := strings.Fields(line); len(fields) == 3 && fields[0] == name && fields[1] == version {
			found.sums["module"] = fields[2]
		}
	}
	return found, nil
}

func (self *registries) getJson(ctx context.Context, address string, accept string, result any) error {
	data, err := self.get(ctx, address, accept)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, result); err != nil {
		return fmt.Errorf("%s: %w", address, err)
	}
	return nil
}

func (self *registries) get(ctx context.Context, address string, accept string) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	// crates.io refuses a request without a user agent of its own
	request.Header.Set("User-Agent", "urnetwork-examples (https://github.com/urnetwork/examples)")
	if accept != "" {
		request.Header.Set("Accept", accept)
	}
	response, err := self.client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusNotFound || response.StatusCode == http.StatusGone {
		return nil, fmt.Errorf("%s: %w", address, errMissing)
	}
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", address, response.Status)
	}
	return io.ReadAll(io.LimitReader(response.Body, 64<<20))
}

func sortedKeys(values map[string]string) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
