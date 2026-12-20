package evalfreshclone

import (
	"context"
	"path/filepath"
)

var checkArgs = map[Check][]string{
	Baseline:     {"codesignal", "--baseline", "--format", "json", "--no-interactive"},
	CheckProject: {"codesignal", "--baseline", "--check-project", "--project-language", "typescript", "--format", "json"},
}

// checksFor lists the checks a repository of language is run through.
func checksFor(language Language) []Check {
	if language == TypeScript {
		return []Check{Baseline, CheckProject}
	}
	return []Check{Baseline}
}

// Measure clones each repo under workRoot and runs its checks, recording the
// verdict and the captured output of every run. A repository that cannot be
// cloned counts as one failed run, so the ratio never silently shrinks.
func Measure(ctx context.Context, cloner Cloner, runner Runner, workRoot string, repos []Repo) Report {
	var report Report
	for _, repo := range repos {
		dir := filepath.Join(workRoot, repo.Name)
		if err := cloner.Clone(ctx, repo, dir); err != nil {
			report.Runs = append(report.Runs, Run{
				Repo: repo.Name, Check: CheckClone,
				Verdict:  failure("clone failed"),
				Captured: err.Error(),
			})
			continue
		}
		for _, check := range checksFor(repo.Language) {
			result := runner.Run(ctx, dir, checkArgs[check])
			report.Runs = append(report.Runs, Run{
				Repo: repo.Name, Check: check,
				Verdict:  Classify(check, result),
				Captured: capture(result),
			})
		}
	}
	return report
}

func capture(result Result) string {
	captured := "stdout:\n" + result.Stdout + "\nstderr:\n" + result.Stderr
	if result.StartErr != nil {
		captured += "\nstart error: " + result.StartErr.Error()
	}
	return captured
}
