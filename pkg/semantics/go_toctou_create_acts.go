package semantics

import (
	"strings"

	"github.com/lousy-agents/coach/pkg/semantics/internal/engine"
)

// goToctouCreateActNames are the os calls that create the path they are given
// first, so a not-exist check on that path races any other creator.
var goToctouCreateActNames = map[string]bool{
	"Create":    true,
	"WriteFile": true,
	"Mkdir":     true,
	"MkdirAll":  true,
	"OpenFile":  true,
}

const (
	goToctouAtomicCreateRecommendation = "Don't create a file after checking that it is missing -- another process can create it between the check and the create (CWE-367/TOCTOU). Create it atomically with os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, perm) and treat fs.ErrExist as another process having got there first. If overwriting is intended, no existence check is needed at all."
	goToctouMkdirRecommendation        = "Don't create a directory after checking that it is missing -- another process can create it between the check and the create (CWE-367/TOCTOU). Call os.Mkdir directly and treat fs.ErrExist as the case where the directory already exists."
	goToctouMkdirAllRecommendation     = "os.MkdirAll already succeeds when the directory exists, so checking first only adds a race (CWE-367/TOCTOU): remove the check. If the check was meant to verify owner, mode, or symlink-ness, verify that after the call."
)

func goToctouCreateRecommendation(actName string) string {
	switch actName {
	case "Mkdir":
		return goToctouMkdirRecommendation
	case "MkdirAll":
		return goToctouMkdirAllRecommendation
	}
	return goToctouAtomicCreateRecommendation
}

// goToctouCreateActMatch reports whether n is a create act on the os
// package whose first argument has source text pathText. An os.OpenFile
// counts only when its flags create the file without O_EXCL; a flags value
// held in a variable is not read, so it is a miss.
func goToctouCreateActMatch(n engine.Node, source []byte, pathText string) bool {
	pkg, name, ok := goSelectorCallInfo(n, source)
	if !ok || pkg != "os" || !goToctouCreateActNames[name] {
		return false
	}
	arg := goCallFirstArgument(n)
	if arg == nil || arg.Utf8Text(source) != pathText {
		return false
	}
	return name != "OpenFile" || goOpenFileCreatesNonExclusively(n, source)
}

func goOpenFileCreatesNonExclusively(call engine.Node, source []byte) bool {
	flags := goCallArgumentAt(call, 1)
	if flags == nil {
		return false
	}
	text := flags.Utf8Text(source)
	return strings.Contains(text, "O_CREATE") && !strings.Contains(text, "O_EXCL")
}
