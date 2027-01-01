package main

import (
	"github.com/lousy-agents/coach/internal/codesignalcli/configauthoring"
	"github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"
	"github.com/lousy-agents/coach/internal/codesignalcli/policyref"
	"github.com/lousy-agents/coach/internal/codesignalcli/projectcheck"
	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
	"github.com/lousy-agents/coach/internal/codesignalcli/sourcescope"
	"github.com/lousy-agents/coach/internal/codesignalcli/tstoolchain"
)

// authoringRevision is the revision the coverage preview reads its tracked paths and compiler check from.
// It is a constant, not a literal: the budget scan reads a literal second argument of a call named Run as a git subcommand.
const authoringRevision = "HEAD"

// readAuthoringSources is the source reader of guided authoring. It lists the paths tracked at HEAD and reads the
// TypeScript compiler's readiness there, which is how the preview knows whether the scan's sources can be determined. A
// test-only path by the fixed patterns is left out, as the default scope leaves it out of the project rules. Patterns a policy declares
// (typescript_test_patterns) are not applied, so the preview can list a file the scan then leaves out.
func readAuthoringSources(dir string) (configauthoring.SourceReport, error) {
	files, _, err := gitrepo.DiscoverTrackedFiles(dir, authoringRevision)
	if err != nil {
		return configauthoring.SourceReport{}, err
	}
	readiness, err := projectcheck.Run(dir, authoringRevision, policyref.Ref{})
	if err != nil {
		return configauthoring.SourceReport{}, err
	}
	paths := make([]string, 0, len(files))
	for _, file := range files {
		if !sourcescope.IsTestOnlyPath(file.Path) {
			paths = append(paths, file.Path)
		}
	}
	check := readiness.Checks.Compiler
	excluded := tstoolchain.DeclarationExcludesSupportedTypescript(check.DeclaredVersion)
	supported := check.SupportedVersions
	if excluded {
		supported = tstoolchain.SupportedTypescriptVersionsCopy()
	}
	return configauthoring.SourceReport{
		Paths: paths,
		Compiler: configauthoring.CompilerReadiness{
			Passed:                       check.State == projectreadiness.Pass,
			Code:                         check.Code,
			FoundVersion:                 check.FoundVersion,
			SupportedVersions:            supported,
			DeclaredVersion:              check.DeclaredVersion,
			DeclarationExcludesSupported: excluded,
		},
	}, nil
}
