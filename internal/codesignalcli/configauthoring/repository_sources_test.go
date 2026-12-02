package configauthoring

import (
	"github.com/lousy-agents/coach/internal/codesignalcli/compilerstubs"
	"github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"
	"github.com/lousy-agents/coach/internal/codesignalcli/policyref"
	"github.com/lousy-agents/coach/internal/codesignalcli/projectcheck"
	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
	"github.com/lousy-agents/coach/internal/codesignalcli/tstoolchain"
)

// readRepositorySources is the source reader the command supplies, for this package's tests: the real tracked paths and
// the real compiler check, so the coverage preview these tests see is the one a user sees.
func readRepositorySources(dir string) (SourceReport, error) {
	files, _, err := gitrepo.DiscoverTrackedFiles(dir, testRevision)
	if err != nil {
		return SourceReport{}, err
	}
	readiness, err := projectcheck.RunWith(tstoolchain.CompilerSources{Locate: tstoolchain.LocateMiseTypescriptInstall, Digests: compilerstubs.Digests}, dir, testRevision, policyref.Ref{})
	if err != nil {
		return SourceReport{}, err
	}
	paths := make([]string, 0, len(files))
	for _, file := range files {
		paths = append(paths, file.Path)
	}
	check := readiness.Checks.Compiler
	return SourceReport{
		Paths: paths,
		Compiler: CompilerReadiness{
			Passed:            check.State == projectreadiness.Pass,
			Code:              check.Code,
			FoundVersion:      check.FoundVersion,
			SupportedVersions: check.SupportedVersions,
		},
	}, nil
}

const testRevision = "HEAD"
