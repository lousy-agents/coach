package tstestutil

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	. "github.com/onsi/gomega"
)

// StageGlobalMiseTypeScript lays out what `mise use -g npm:typescript@<version>` leaves behind, from this repository's own
// compiler instead of the network: the install tree real mise resolves with `mise where`, and the global config that pins
// it. It returns the pinned version. A mise run with MISE_DATA_DIR=data and MISE_CONFIG_DIR=config sees a global pin.
func StageGlobalMiseTypeScript(data, config string) (version string) {
	version = TypeScriptVersion()
	StageGlobalMiseTypeScriptVersion(data, config, version)
	return version
}

// StageGlobalMiseTypeScriptVersion is StageGlobalMiseTypeScript for one named version.
func StageGlobalMiseTypeScriptVersion(data, config, version string) {
	source := compilerModules(version)
	tool := filepath.Join(data, "installs", "npm-typescript")
	modules := filepath.Join(tool, version, "node_modules")
	Expect(os.MkdirAll(filepath.Join(modules, "@typescript"), 0o755)).To(Succeed())
	copyFileTree(filepath.Join(source, "typescript"), filepath.Join(modules, "typescript"))
	copyFileTree(nativeTypescriptDirIn(source), filepath.Join(modules, "@typescript", fmt.Sprintf("typescript-%s-%s", runtime.GOOS, NPMArch())))
	Expect(os.WriteFile(filepath.Join(tool, ".mise.backend.toml"), []byte("short = \"npm:typescript\"\nfull = \"npm:typescript\"\nexplicit_backend = true"), 0o644)).To(Succeed())
	Expect(os.MkdirAll(config, 0o755)).To(Succeed())
	Expect(os.WriteFile(filepath.Join(config, "config.toml"), []byte(fmt.Sprintf("[tools]\n\"npm:typescript\" = %q\n", version)), 0o644)).To(Succeed())
}
