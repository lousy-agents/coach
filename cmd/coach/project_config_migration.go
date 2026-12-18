package main

import (
	"fmt"
	"os"

	"github.com/lousy-agents/coach/internal/codesignalcli"
	"github.com/lousy-agents/coach/internal/codesignalcli/projectconfig"
	"github.com/lousy-agents/coach/internal/codesignalcli/sourcescope"
	"github.com/lousy-agents/coach/internal/codesignalcli/terminal"
	"github.com/lousy-agents/coach/pkg/codesignal"
)

const (
	projectConfigMigrationPrompt         = "Copy project.json to .lousy-agents/coach.json? Coach will not delete project.json. [y/N] "
	projectConfigMigrationCopied         = "Copied project.json to .lousy-agents/coach.json. Commit that file so the next scan reads it. project.json was left in place.\n"
	projectConfigMigrationSkippedMessage = "project.json can be moved to .lousy-agents/coach.json. Next: top=\"$(git rev-parse --show-toplevel)\" && mkdir -p \"$top\"/.lousy-agents && git -C \"$top\" mv -- project.json .lousy-agents/coach.json"
)

func prepareScanProjectAnalysis(dir, revision string, f codesignalFlags, status *scanStatus, view *codesignalcli.WorktreeView, stdin, stderr *os.File, ports scanPorts) (*codesignalcli.ProjectAnalysis, []string, []codesignal.Diagnostic, error) {
	if err := refusedOnDiskBeforeMigration(dir, revision, f, ports); err != nil {
		return nil, nil, nil, err
	}
	migrationDiags := offerDeprecatedProjectConfigMigration(dir, revision, f, status, stdin, stderr, ports)
	prepared, err := prepareProjectAnalysis(dir, revision, f.namedPolicy, f.languageFlag(), ports)
	if err != nil {
		return nil, nil, nil, err
	}
	if f.languageUsed != nil {
		*f.languageUsed = prepared.language
	}
	project := prepared.analysis
	if view != nil && project == nil {
		project = &codesignalcli.ProjectAnalysis{}
	}
	if project != nil {
		absent, _ := codesignal.DiagnosticOfKind(prepared.diagnostics, codesignal.DiagKindProjectPolicyAbsentOnDisk)
		project.AbsentPolicyPath = absent.Path
		project.Worktree = view
		project.Status = status.get()
		project.TestOnly = sourcescope.NewTestOnlyPath(prepared.typeScriptTestPatterns)
		project.IncludesTests = f.scope == "all"
	}
	return project, prepared.typeScriptTestPatterns, append(prepared.diagnostics, migrationDiags...), nil
}

func offerDeprecatedProjectConfigMigration(dir, revision string, f codesignalFlags, status *scanStatus, stdin, stderr *os.File, ports scanPorts) []codesignal.Diagnostic {
	if !deprecatedProjectConfigCanMigrate(dir, revision, f, ports) {
		return nil
	}
	if !terminal.HasControllingTerminal(stdin) || nonInteractiveRequested(f) {
		return []codesignal.Diagnostic{projectConfigMigrationSkipped()}
	}
	fmt.Fprint(stderr, projectConfigMigrationPrompt)
	if !answeredYes(stdin) {
		return nil
	}
	return acceptProjectConfigMigrationCopy(dir, stderr, status)
}

// acceptProjectConfigMigrationCopy copies project.json, which leaves a new file that is untracked until it is
// committed. The status is read before the copy, so that file is never counted as the customer's own dirt.
func acceptProjectConfigMigrationCopy(dir string, stderr *os.File, status *scanStatus) []codesignal.Diagnostic {
	status.get()
	if err := copyWorktreeProjectConfig(dir); err != nil {
		return []codesignal.Diagnostic{projectConfigMigrationFailed(err)}
	}
	fmt.Fprint(stderr, projectConfigMigrationCopied)
	return nil
}

func deprecatedProjectConfigCanMigrate(dir, revision string, f codesignalFlags, ports scanPorts) bool {
	if f.namedPolicy.Explicit {
		return false
	}
	selection, err := ports.discover(dir, revision)
	if err != nil || selection.Fatal != nil || !selection.Deprecated || selection.CanonicalPathTaken() {
		return false
	}
	disk, err := ports.selectOnDisk(dir, "")
	return err == nil && disk.Path == projectconfig.DefaultPath
}

func projectConfigMigrationSkipped() codesignal.Diagnostic {
	return codesignal.Diagnostic{
		Kind:    "project_config_migration_skipped",
		Path:    projectconfig.DefaultPath,
		Message: projectConfigMigrationSkippedMessage,
	}
}

func projectConfigMigrationFailed(err error) codesignal.Diagnostic {
	return codesignal.Diagnostic{
		Kind:    "project_config_migration_failed",
		Path:    projectconfig.CanonicalPath,
		Message: fmt.Sprintf("Could not copy project.json to .lousy-agents/coach.json (%s). Left both files unchanged.", err),
	}
}
