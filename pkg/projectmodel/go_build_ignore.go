package projectmodel

import (
	"bytes"
	"go/build/constraint"
)

// excludedByBuildIgnore reports whether src opens with a build constraint that is exactly the tag "ignore". No build
// context satisfies that tag, so `go build ./...` never reads the file. Other constraints depend on GOOS, GOARCH and
// build tags, which this analysis does not evaluate, so a file holding one is still judged.
func excludedByBuildIgnore(src []byte) bool {
	for _, line := range bytes.Split(src, []byte("\n")) {
		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		if !constraint.IsGoBuild(string(line)) && !constraint.IsPlusBuild(string(line)) {
			if bytes.HasPrefix(line, []byte("//")) {
				continue
			}
			return false
		}
		expr, err := constraint.Parse(string(line))
		if err != nil {
			continue
		}
		if tag, ok := expr.(*constraint.TagExpr); ok && tag.Tag == "ignore" {
			return true
		}
	}
	return false
}
