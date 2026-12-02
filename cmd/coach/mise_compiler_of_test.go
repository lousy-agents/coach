package main

import (
	"fmt"
	"path/filepath"
	"runtime"
)

// miseCompilerOf is the directories of the compiler and of its native package in the toolchain's staged mise install, which a
// spec edits to give a scan a compiler that is not the published package.
func miseCompilerOf(toolchain tsToolchain) (compilerDir, nativeDir string) {
	modules := filepath.Join(toolchain.home, "mise-data", "installs", "npm-typescript", realTypescriptVersion(), "node_modules")
	return filepath.Join(modules, "typescript"), filepath.Join(modules, "@typescript", fmt.Sprintf("typescript-%s-%s", runtime.GOOS, npmArchName()))
}
