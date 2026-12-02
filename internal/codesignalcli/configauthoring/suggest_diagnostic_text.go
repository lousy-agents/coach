package configauthoring

import (
	"fmt"
	"path"

	"github.com/lousy-agents/coach/pkg/projectmodel"
)

// suggestDiagnosticMessage is the text a suggest refusal or envelope carries for diag. The ambiguous and duplicate cases
// are worded for suggest, which analyses nothing and refuses --worktree; the other diagnostics keep the message their scan
// gave them (#1169, #1150).
func suggestDiagnosticMessage(diag projectmodel.Diagnostic) string {
	switch diag.Code {
	case projectmodel.DiagRootAmbiguous:
		return suggestAmbiguousMessage(diag.Path)
	case projectmodel.DiagRootDuplicate:
		return suggestDuplicateMessage(diag.Path)
	}
	if diag.Message != "" {
		return diag.Message
	}
	return diag.Code
}

// suggestRewords reports whether suggest words diagnostics of this code itself, because the scan's message for them advises
// a rerun suggest refuses.
func suggestRewords(code string) bool {
	return code == projectmodel.DiagRootAmbiguous || code == projectmodel.DiagRootDuplicate
}

// suggestAmbiguousMessage is the refusal for a directory that a use entry names and that holds its own go.work. Suggest
// reads the committed HEAD, so the edit must be committed before the rerun.
func suggestAmbiguousMessage(dir string) string {
	subject := suggestSubject(dir)
	nested := path.Join(dir, "go.work")
	return fmt.Sprintf("the packages under %s belong to more than one workspace, because a use entry names %s, which holds its own go.work (%s). --suggest-project-config cannot pick one root for them, so it writes no policy. Remove each use entry that names %s, or %s, and commit the edit before you rerun, because suggest reads HEAD. Or write the roots by hand.", subject, subject, nested, subject, nested)
}

// suggestDuplicateMessage is the refusal for a directory that two use entries list. Suggest reads the committed HEAD, so the
// edit must be committed before the rerun.
func suggestDuplicateMessage(dir string) string {
	return fmt.Sprintf("go.work lists %s more than once, so --suggest-project-config writes no policy. Remove the duplicate use line from go.work, and commit the edit before you rerun, because suggest reads HEAD. Or write the roots by hand.", suggestSubject(dir))
}

func suggestSubject(dir string) string {
	if dir == "." {
		return "the root"
	}
	return dir
}
