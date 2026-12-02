package tstestutil

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// The variants of the published compiler below are what a real compiler looks like once a package manager prunes it, or a
// file of it is damaged: each is one change to the published tree, so its digest is fixed, and the build that runs the specs
// accepts it (see above). The functions are shared with the generator that records the digests.
const (
	// VariantExportSubpath is the export the compiler variants change.
	VariantExportSubpath = "./unstable/fs"
	// VariantBrokenExportTarget is the file that VariantExportSubpath names in the variant with a broken export.
	VariantBrokenExportTarget = "./lib/does-not-exist.js"
)

// RemoveNativeExecutable deletes the native package's executable: the variant of the platform package that is present, at the
// right version, and cannot be loaded.
func RemoveNativeExecutable(nativeDir string) error {
	return os.Remove(filepath.Join(nativeDir, "lib", "tsc"))
}

// RemoveCompilerExport deletes the export of subpath from the compiler's package.json.
func RemoveCompilerExport(compilerDir, subpath string) error {
	return editCompilerExports(compilerDir, func(exports map[string]any) error {
		if _, has := exports[subpath]; !has {
			return fmt.Errorf("%s is not an export", subpath)
		}
		delete(exports, subpath)
		return nil
	})
}

// RepointCompilerExport makes the export of subpath name target.
func RepointCompilerExport(compilerDir, subpath, target string) error {
	return editCompilerExports(compilerDir, func(exports map[string]any) error {
		if _, has := exports[subpath]; !has {
			return fmt.Errorf("%s is not an export", subpath)
		}
		exports[subpath] = target
		return nil
	})
}

func editCompilerExports(compilerDir string, edit func(map[string]any) error) error {
	manifest := filepath.Join(compilerDir, "package.json")
	data, err := os.ReadFile(manifest)
	if err != nil {
		return err
	}
	var pkg map[string]any
	if err := json.Unmarshal(data, &pkg); err != nil {
		return err
	}
	exports, ok := pkg["exports"].(map[string]any)
	if !ok {
		return fmt.Errorf("%s has no exports map", manifest)
	}
	if err := edit(exports); err != nil {
		return err
	}
	out, err := json.MarshalIndent(pkg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(manifest, out, 0o644)
}
