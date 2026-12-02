package configauthoring

import (
	"fmt"
	"path"

	"github.com/lousy-agents/coach/pkg/projectmodel"
)

// suggestPrimaryRootDiagnostic maps result's root-discovery diagnostics to
// the single primary suggestion diagnostic per issue #220's fixed priority:
// unavailable > (outside_snapshot|invalid|duplicate|ambiguous) > incomplete
// > no-modules. ok is true only when result represents a usable, complete,
// non-empty root set.
func suggestPrimaryRootDiagnostic(result projectmodel.RootDiscoveryResult) (code, path, message string, ok bool) {
	for _, diag := range result.Coverage.Diagnostics {
		if diag.Code == projectmodel.DiagRootUnavailable {
			return SuggestDiagSnapshotUnavailable, diag.Path, suggestDiagnosticMessage(diag), false
		}
	}
	for _, diag := range result.Coverage.Diagnostics {
		switch diag.Code {
		case projectmodel.DiagRootOutsideSnapshot, projectmodel.DiagRootInvalid, projectmodel.DiagRootDuplicate, projectmodel.DiagRootAmbiguous:
			return SuggestDiagAmbiguousRoots, diag.Path, suggestDiagnosticMessage(diag), false
		}
	}
	if !result.Complete {
		if code, path, message, found := incompleteRootDiagnostic(result.Coverage.Diagnostics); found {
			return code, path, message, false
		}
		return SuggestDiagIncomplete, "", "coach codesignal --suggest-project-config: Go root discovery did not complete within its resource budget", false
	}
	if len(result.Roots) == 0 {
		return SuggestDiagNoGoModules, "", "coach codesignal --suggest-project-config: no Go module or workspace root was found at HEAD", false
	}
	return "", "", "", true
}

func incompleteRootDiagnostic(diags []projectmodel.Diagnostic) (code, path, message string, found bool) {
	for _, diag := range diags {
		if diag.Code == projectmodel.DiagRootIncomplete {
			return SuggestDiagIncomplete, diag.Path, suggestDiagnosticMessage(diag), true
		}
	}
	return "", "", "", false
}

func suggestDiagnosticMessage(diag projectmodel.Diagnostic) string {
	if diag.Code == projectmodel.DiagRootAmbiguous {
		return suggestAmbiguousMessage(diag.Path)
	}
	if diag.Message != "" {
		return diag.Message
	}
	return diag.Code
}

func suggestAmbiguousMessage(dir string) string {
	subject := dir
	if dir == "." {
		subject = "the root"
	}
	nested := path.Join(dir, "go.work")
	return fmt.Sprintf("the packages under %s belong to two workspaces, because a use entry names %s, which holds its own go.work (%s). --suggest-project-config cannot pick one root for them, so it writes no policy. Write the roots by hand, or first remove that use entry or %s.", subject, subject, nested, nested)
}
