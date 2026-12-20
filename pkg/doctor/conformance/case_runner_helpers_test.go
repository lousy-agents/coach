package conformance

import (
	"fmt"
	"io/fs"
	"slices"
	"strings"
)

const (
	stageNameMapFS = "fstest.MapFS"
	stageNameOSFS  = "osfs"
)

// runnerOptions are what the runner takes from its caller rather than finding for itself.
type runnerOptions struct {
	// linksSupported says whether this platform can create symbolic links; without it, stages that need them are
	// skipped and the run is not conformant.
	linksSupported bool
	// tempDir returns a new, empty folder that is removed after the test.
	tempDir func() string
	// stageOpeners replaces how a named stage builds its tree; tests use it to make one stage differ.
	stageOpeners map[string]stageOpener
}

// stageOpener builds a stage's tree for a case and returns how to release it.
type stageOpener func(c loadedCase, options runnerOptions) (fs.FS, func() error, error)

// caseResult is what running one case found. A case passes when failures is empty; a skipped stage is not a
// failure of the case, but it makes the run not conformant (see nonConformance).
type caseResult struct {
	failures      []string
	stagesRun     []string
	stagesSkipped []string
}

// opener returns how this run builds a stage's tree: the stage's own way unless stageOpeners replaces it.
func (o runnerOptions) opener(stage caseStage) stageOpener {
	if open, found := o.stageOpeners[stage.name]; found {
		return open
	}
	return stage.open
}

// runCase checks the library against one case folder.
func runCase(dir string, options runnerOptions) caseResult {
	loaded, err := loadCase(dir)
	if err != nil {
		return caseResult{failures: []string{err.Error()}}
	}
	if !loaded.hasExpected {
		return caseResult{failures: []string{fmt.Sprintf(
			"case %q has no expected.json; propose one with `mise run doctor-conformance-propose` for the maintainer to review",
			loaded.name)}}
	}
	var result caseResult
	for _, stage := range stagesFor(loaded) {
		if stage.needsLinks && !options.linksSupported {
			result.stagesSkipped = append(result.stagesSkipped, stage.name)
			continue
		}
		result.stagesRun = append(result.stagesRun, stage.name)
		result.addFailure(stageFailure(loaded, stage, options))
	}
	return result
}

func (r *caseResult) addFailure(failure string) {
	if failure != "" && !slices.Contains(r.failures, failure) {
		r.failures = append(r.failures, failure)
	}
}

func stageFailure(c loadedCase, stage caseStage, options runnerOptions) string {
	actual, err := stageReport(c, stage, options)
	if err != nil {
		return err.Error()
	}
	differences := reportDifferences(c.expected, actual)
	if len(differences) == 0 {
		return ""
	}
	return fmt.Sprintf("case %q (%s): the report differs from expected.json\n  %s", c.name, stage.name, strings.Join(differences, "\n  "))
}
