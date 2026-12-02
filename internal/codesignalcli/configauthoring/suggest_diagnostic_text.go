package configauthoring

import (
	"fmt"
	"path"

	"github.com/lousy-agents/coach/pkg/projectmodel"
)

// suggestDiagnosticMessage is the text a suggest refusal or envelope carries for diag. The ambiguous case is worded for
// suggest, which analyses nothing, and the other diagnostics keep the message their scan gave them (#1169).
func suggestDiagnosticMessage(diag projectmodel.Diagnostic) string {
	if diag.Code == projectmodel.DiagRootAmbiguous {
		return suggestAmbiguousMessage(diag.Path)
	}
	if diag.Message != "" {
		return diag.Message
	}
	return diag.Code
}

// suggestAmbiguousMessage is the refusal for a directory that a use entry names and that holds its own go.work. Suggest
// reads the committed HEAD, so the edit must be committed before the rerun.
func suggestAmbiguousMessage(dir string) string {
	subject := dir
	if dir == "." {
		subject = "the root"
	}
	nested := path.Join(dir, "go.work")
	return fmt.Sprintf("the packages under %s belong to more than one workspace, because a use entry names %s, which holds its own go.work (%s). --suggest-project-config cannot pick one root for them, so it writes no policy. Remove each use entry that names %s, or %s, and commit the edit before you rerun, because suggest reads HEAD. Or write the roots by hand.", subject, subject, nested, subject, nested)
}
