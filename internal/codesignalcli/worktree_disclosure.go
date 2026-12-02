package codesignalcli

import (
	"fmt"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"
	"github.com/lousy-agents/coach/internal/codesignalcli/pkgmanager"
	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/semantics"
)

// worktreeDisclosureSampleLimit is how many paths one disclosure names.
// The count in the message is the full set, not the length of that sample.
const worktreeDisclosureSampleLimit = 5

// WorkingTreeDisclosureDiagnostics reports uncommitted paths the committed
// snapshot scan does not read. A status-check failure is one diagnostic and
// does not fail the scan. A clean tree returns nil.
func WorkingTreeDisclosureDiagnostics(status WorktreeStatus) []codesignal.Diagnostic {
	if status.Err != nil {
		return []codesignal.Diagnostic{worktreeStatusFailureDiagnostic(status.Err)}
	}
	return disclosureDiagnostics(status.Entries)
}

func worktreeStatusFailureDiagnostic(err error) codesignal.Diagnostic {
	return worktreeDisclosureDiagnostic(
		codesignal.DiagKindWorktreeStatusCheckFailed,
		fmt.Sprintf("working tree status check failed: %s", err),
	)
}

func disclosureDiagnostics(entries []gitrepo.WorktreeEntry) []codesignal.Diagnostic {
	return collectWorktreePaths(entries).diagnostics()
}

func unsupportedOnlyDiagnostic(unsupported []string) []codesignal.Diagnostic {
	if len(unsupported) == 0 {
		return nil
	}
	sort.Strings(unsupported)
	return []codesignal.Diagnostic{worktreeDisclosureDiagnostic(
		codesignal.DiagKindWorktreeNotClean,
		worktreeNotCleanMessage(unsupported),
	)}
}

func appendCategory(diagnostics []codesignal.Diagnostic, classification string, paths []string) []codesignal.Diagnostic {
	if len(paths) == 0 {
		return diagnostics
	}
	return append(diagnostics, worktreeDisclosureDiagnostic(
		codesignal.DiagKindWorktreeChangesNotAnalyzed,
		supportedWorktreeMessage(classification, paths),
	))
}

// worktreeDisclosureDiagnostic leaves Path empty. A path would increment
// files_unanalyzed, and the text verdict would then say "paths were not
// analyzed", which unsupported-language dirty trees must not contain.
func worktreeDisclosureDiagnostic(kind, message string) codesignal.Diagnostic {
	return codesignal.Diagnostic{Kind: kind, Message: message}
}

func supportedWorktreePath(path string) bool {
	_, ok := semantics.LanguageForExtension(filepath.Ext(path))
	return ok
}

func supportedWorktreeMessage(classification string, paths []string) string {
	noun, verb := "files", "were"
	if len(paths) == 1 {
		noun, verb = "file", "was"
	}
	sample, truncated := worktreePathSample(paths)
	message := fmt.Sprintf("%d %s %s %s not analyzed: %s", len(paths), classification, noun, verb, sample)
	if truncated {
		message += ", …"
	}
	return message
}

func worktreeNotCleanMessage(paths []string) string {
	shown := lockfilesFirst(paths)
	sample, truncated := worktreePathSample(shown)
	message := "working tree is not clean: " + sample
	if truncated {
		message += ", …"
	}
	if slices.ContainsFunc(shown[:min(len(shown), worktreeDisclosureSampleLimit)], isInstallLockfile) {
		message += " (a lockfile an install writes: commit it)"
	}
	return message
}

// lockfilesFirst puts the lockfiles ahead of the other paths, each group in its own order, so a lockfile is never the path that
// the cut at the sample limit hides: it changes which package manager a scan finds.
func lockfilesFirst(paths []string) []string {
	ordered := slices.Clone(paths)
	slices.SortStableFunc(ordered, func(a, b string) int { return boolRank(isInstallLockfile(b)) - boolRank(isInstallLockfile(a)) })
	return ordered
}

func boolRank(b bool) int {
	if b {
		return 1
	}
	return 0
}

func isInstallLockfile(name string) bool {
	_, ok := pkgmanager.LockfileBasenames[path.Base(name)]
	return ok
}

func worktreePathSample(paths []string) (string, bool) {
	if len(paths) <= worktreeDisclosureSampleLimit {
		return strings.Join(paths, ", "), false
	}
	return strings.Join(paths[:worktreeDisclosureSampleLimit], ", "), true
}
