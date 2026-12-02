package tstoolchain

import (
	"context"
	"errors"
	"github.com/lousy-agents/coach/internal/codesignalcli/boundedfs"
	"os"
)

func evaluateMiseProjectOrigin(sources CompilerSources, dir string) originEvaluation {
	data, err := boundedfs.ReadFile(dir, "mise.toml", boundedfs.MaxConfigBytes)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return noCandidateEvaluation(OriginMiseProject, ClassUnconfigured)
		}
		return noCandidateEvaluation(OriginMiseProject, ClassUnreadable)
	}

	versions := DedupeStrings(filterExactVersions(ParseMiseToolsTypescriptVersions(string(data))))
	switch len(versions) {
	case 0:
		return noCandidateEvaluation(OriginMiseProject, ClassUnconfigured)
	case 1:
		return originEvaluation{candidate: ClassifyCandidate(sources.Digests, OriginMiseProject, miseCompilerLocator(sources.Locate, versions[0]))}
	default:
		return originEvaluation{conflict: true}
	}
}

func evaluateMiseGlobalOrigin(sources CompilerSources) originEvaluation {
	version, found := DetectGlobalMiseTypescriptVersion(context.Background())
	if !found || !IsExactVersion(version) {
		return noCandidateEvaluation(OriginMiseGlobal, ClassUnconfigured)
	}
	return originEvaluation{candidate: ClassifyCandidate(sources.Digests, OriginMiseGlobal, miseCompilerLocator(sources.Locate, version))}
}

func miseCompilerLocator(locate MiseLocator, version string) func() (string, bool) {
	return func() (string, bool) {
		return locate(context.Background(), version)
	}
}

func filterExactVersions(values []string) []string {
	exact := make([]string, 0, len(values))
	for _, value := range values {
		if IsExactVersion(value) {
			exact = append(exact, value)
		}
	}
	return exact
}
