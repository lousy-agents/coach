// Command coach is the composition-root CLI for the coach project.
package main

import (
	"os"
	"runtime/debug"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli/hostpath"
)

// unreleased is what a build without a release version reports.
const unreleased = "dev"

// version is set by GoReleaser's default ldflags (-X main.version) for release binaries.
var version = unreleased

// toolVersion names the release this binary was built from, in the form of its tag without the v.
func toolVersion() string {
	if version != unreleased {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && isPublishedModule(info) {
		return strings.TrimPrefix(info.Main.Version, "v")
	}
	return unreleased
}

// isPublishedModule says whether coach was built from a version of its module, and not from source that need not be the
// source of any release: a checkout, which Go can stamp with a version from Git, or a replacement for the module.
//
// The module's checksum can't decide this, because Go leaves it out when it builds from a vendor folder.
func isPublishedModule(info *debug.BuildInfo) bool {
	stampedFromCheckout := slices.ContainsFunc(info.Settings, func(setting debug.BuildSetting) bool {
		return setting.Key == "vcs"
	})
	return !stampedFromCheckout && info.Main.Replace == nil && info.Main.Version != "" && info.Main.Version != "(devel)"
}

func main() {
	args := os.Args[1:]
	// Before anything can start a program.
	dir, err := os.Getwd()
	if err != nil {
		dir = "."
	}
	confinement := hostpath.Confine(dir)
	if len(args) > 0 && args[0] == "codesignal" && !reportRepositoryOnlyTools(confinement, os.Stderr) {
		os.Exit(2)
	}
	os.Exit(run(args, os.Stdout, os.Stderr))
}
