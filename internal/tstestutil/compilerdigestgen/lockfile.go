package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strings"
)

const lockfile = "js/semantics/package-lock.json"

type lockPackage struct {
	Version   string `json:"version"`
	Resolved  string `json:"resolved"`
	Integrity string `json:"integrity"`
}

// publishedPackages are the compiler packages the lockfile pins, keyed "<name>@<version>".
func publishedPackages() (map[string]lockPackage, error) {
	data, err := os.ReadFile(lockfile)
	if err != nil {
		return nil, err
	}
	var lock struct {
		Packages map[string]lockPackage `json:"packages"`
	}
	if err := json.Unmarshal(data, &lock); err != nil {
		return nil, err
	}
	found := map[string]lockPackage{}
	for path, pkg := range lock.Packages {
		name, isCompiler := strings.CutPrefix(path, "node_modules/")
		if !isCompiler || (name != "typescript" && !strings.HasPrefix(name, "@typescript/typescript-")) {
			continue
		}
		found[name+"@"+pkg.Version] = pkg
	}
	if len(found) == 0 {
		return nil, fmt.Errorf("%s pins no compiler package", lockfile)
	}
	return found, nil
}

func thisPlatformOnly(packages map[string]lockPackage) map[string]lockPackage {
	native := "@typescript/typescript-" + runtime.GOOS + "-" + npmArch() + "@"
	kept := map[string]lockPackage{}
	for key, pkg := range packages {
		if strings.HasPrefix(key, "typescript@") || strings.HasPrefix(key, native) {
			kept[key] = pkg
		}
	}
	return kept
}

func npmArch() string {
	switch runtime.GOARCH {
	case "amd64":
		return "x64"
	case "386":
		return "ia32"
	}
	return runtime.GOARCH
}
