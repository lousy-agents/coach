package configauthoring

import (
	"path"
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"
	"github.com/lousy-agents/coach/internal/codesignalcli/policyref"
	"github.com/lousy-agents/coach/internal/codesignalcli/projectcheck"
	"github.com/lousy-agents/coach/internal/codesignalcli/projectconfig"
	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
)

// coverageSources is what the coverage preview matches each layer's prefixes against: the tracked TypeScript sources at
// HEAD, or the reason they cannot be determined.
type coverageSources struct {
	files        []string
	undetermined string
}

// readCoverageSources lists the tracked TypeScript sources at HEAD in dir. The sources a scan analyses depend on the
// TypeScript compiler, so they are reported as undetermined, with the reason, when the compiler is not usable or the
// repository cannot be listed.
func readCoverageSources(dir string) coverageSources {
	if dir == "" {
		return coverageSources{undetermined: "no repository was given"}
	}
	files, _, err := gitrepo.DiscoverTrackedFiles(dir, "HEAD")
	if err != nil {
		return coverageSources{undetermined: err.Error()}
	}
	readiness, err := projectcheck.Run(dir, "HEAD", policyref.Ref{})
	if err != nil {
		return coverageSources{undetermined: err.Error()}
	}
	if reason := compilerUndeterminedReason(readiness.Checks.Compiler); reason != "" {
		return coverageSources{undetermined: reason}
	}
	var sources []string
	for _, file := range files {
		if isTypeScriptSource(file.Path) {
			sources = append(sources, file.Path)
		}
	}
	return coverageSources{files: sources}
}

func compilerUndeterminedReason(check projectreadiness.Check) string {
	if check.State == projectreadiness.Pass {
		return ""
	}
	if check.Code == "" {
		return "the TypeScript compiler check did not pass"
	}
	reason := "the TypeScript compiler check reports " + check.Code
	if check.FoundVersion != "" {
		reason += ", found " + check.FoundVersion
	}
	if len(check.SupportedVersions) > 0 {
		reason += ", supported " + strings.Join(check.SupportedVersions, ", ")
	}
	return reason
}

func isTypeScriptSource(path string) bool {
	for _, suffix := range []string{".ts", ".tsx", ".mts", ".cts"} {
		if strings.HasSuffix(path, suffix) {
			return true
		}
	}
	return false
}

// matchingSourceFiles returns the files under one of layer's prefixes, in the order given. A prefix that cleans to "."
// is the repository root, so it holds every file.
func matchingSourceFiles(layer projectconfig.Layer, files []string) []string {
	var matched []string
	for _, file := range files {
		for _, prefix := range layer.Prefixes {
			dir := path.Clean(prefix)
			if dir == "." || file == dir || strings.HasPrefix(file, dir+"/") {
				matched = append(matched, file)
				break
			}
		}
	}
	return matched
}
