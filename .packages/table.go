package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// The contents of packages.json.
type packageTable struct {
	Packages []*sdkPackage `json:"packages"`
	// Packages of other people with a name like ours. Guides may only warn
	// about them.
	Strangers []stranger `json:"strangers"`
}

// One SDK package of one package manager.
type sdkPackage struct {
	Manager string `json:"manager"`
	// The registry's name in a sentence.
	Registry string `json:"registry"`
	Name     string `json:"name"`
	Version  string `json:"version"`
	// Whether the version is published, so that guides may show the install
	// command and projects may pin it.
	Live bool   `json:"live"`
	Page string `json:"page"`
	// The install command or dependency line. "{version}" stands for the version.
	Install string `json:"install"`
	// The version that projects pin until the package is live: a local build's,
	// or on npm an alias of a live package.
	PinUntilLive string `json:"pin_until_live,omitempty"`
	// The checksum of each published file.
	Proof map[string]string `json:"proof"`
	// Older versions that an example still pins.
	Earlier []earlierVersion `json:"earlier,omitempty"`
}

type earlierVersion struct {
	Version string            `json:"version"`
	Proof   map[string]string `json:"proof"`
}

type stranger struct {
	Manager string `json:"manager"`
	Name    string `json:"name"`
}

func readTable(path string) (*packageTable, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	table := &packageTable{}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(table); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return table, table.validate()
}

func (self *packageTable) validate() error {
	names := map[string]bool{}
	for _, p := range self.Packages {
		key := p.Manager + " " + p.Name
		switch {
		case p.Manager == "" || p.Registry == "" || p.Name == "" || p.Version == "" || p.Install == "":
			return fmt.Errorf("packages.json: %s misses a field", key)
		case names[key]:
			return fmt.Errorf("packages.json: %s is listed twice", key)
		case placeholder(p.Version):
			return fmt.Errorf("packages.json: %s %s is a placeholder, not a release", key, p.Version)
		case p.Live && len(p.Proof) == 0:
			return fmt.Errorf("packages.json: %s is live without a proof", key)
		case !p.Live && p.PinUntilLive == "":
			return fmt.Errorf("packages.json: %s isn't live and has no pin_until_live", key)
		}
		names[key] = true
	}
	for _, s := range self.Strangers {
		if names[s.Manager+" "+s.Name] {
			return fmt.Errorf("packages.json: %s %s is both ours and a stranger's", s.Manager, s.Name)
		}
	}
	return nil
}

func (self *packageTable) find(manager string, name string) *sdkPackage {
	for _, p := range self.Packages {
		if p.Manager == manager && p.Name == name {
			return p
		}
	}
	return nil
}

func (self *packageTable) isStranger(manager string, name string) bool {
	for _, s := range self.Strangers {
		if s.Manager == manager && s.Name == name {
			return true
		}
	}
	return false
}

// The live npm package behind a pin such as "npm:@urnetwork/sdk@1.2.3".
func (self *packageTable) npmAlias(pin string) *sdkPackage {
	target, ok := strings.CutPrefix(pin, "npm:")
	if !ok {
		return nil
	}
	i := strings.LastIndex(target, "@")
	if i <= 0 {
		return nil
	}
	p := self.find("npm", target[:i])
	if p == nil || !p.Live || p.Version != target[i+1:] {
		return nil
	}
	return p
}

// The version that the project files ask for.
func (self *sdkPackage) Pin() string {
	if self.Live {
		return self.Version
	}
	return self.PinUntilLive
}

func (self *sdkPackage) InstallCommand() string {
	return strings.ReplaceAll(self.Install, "{version}", self.Version)
}

// The checksums recorded for a version, or nil for a version the table lacks.
func (self *sdkPackage) proofOf(version string) map[string]string {
	if version == self.Version {
		return self.Proof
	}
	for _, earlier := range self.Earlier {
		if version == earlier.Version {
			return earlier.Proof
		}
	}
	return nil
}

// Our names were reserved with empty packages before the first release. Their
// versions all begin with 0.0.0.
func placeholder(version string) bool {
	return strings.HasPrefix(strings.TrimPrefix(version, "v"), "0.0.0")
}
