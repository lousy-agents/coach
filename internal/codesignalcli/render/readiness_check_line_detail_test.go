package render

import (
	"strings"
	"testing"

	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
)

func TestReadinessCheckLineLaysOutItsMultiLineDetail(t *testing.T) {
	var b strings.Builder
	renderReadinessCheckLine(&b, "compiler", projectreadiness.Check{
		State:  projectreadiness.Fail,
		Code:   "typescript_compiler_missing",
		Detail: "first line\nsecond line",
	})
	want := "  compiler: fail (typescript_compiler_missing)\n" +
		"    detail:\n" +
		"      first line\n" +
		"      second line\n"
	if got := b.String(); got != want {
		t.Errorf("check line with a multi-line detail:\ngot  %q\nwant %q", got, want)
	}
}
