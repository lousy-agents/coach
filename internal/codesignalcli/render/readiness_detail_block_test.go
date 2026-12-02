package render

import (
	"strings"
	"testing"

	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
)

const a0Wording = "Coach analyses with TypeScript 7.0.2. This project declares ^5.4.0 (no TypeScript installed). To scan it without changing the project, make 7.0.2 available through mise, with this command:\n  mise use -g npm:typescript@7.0.2\nThat is a global mise pin: a bare tsc in any directory without its own mise pin, including this project, becomes 7.0.2."

func renderAction(detail string) string {
	var b strings.Builder
	renderReadinessNextActionLine(&b, projectreadiness.NextAction{Kind: "prepare_compiler", Detail: detail})
	return b.String()
}

func TestReadinessDetailShowsTheCommandAloneOnItsOwnLine(t *testing.T) {
	got := renderAction(a0Wording)
	want := "  prepare_compiler (executable=false)\n" +
		"    detail:\n" +
		"      Coach analyses with TypeScript 7.0.2. This project declares ^5.4.0 (no TypeScript installed). To scan it without changing the project, make 7.0.2 available through mise, with this command:\n" +
		"        mise use -g npm:typescript@7.0.2\n" +
		"      That is a global mise pin: a bare tsc in any directory without its own mise pin, including this project, becomes 7.0.2.\n"
	if got != want {
		t.Errorf("action with a multi-line detail:\ngot:\n%s\nwant:\n%s", got, want)
	}
	if strings.Contains(got, `\n`) {
		t.Errorf("a newline must lay out, not print as a backslash-n: %q", got)
	}
}

func TestReadinessDetailKeepsEscapesOnEveryLine(t *testing.T) {
	got := renderAction("first line\n  \x1b[2Jsecond line\nthird")
	if strings.Contains(got, "\x1b") {
		t.Errorf("a raw escape must not reach the terminal: %q", got)
	}
	if !strings.Contains(got, `\x1b[2J`) {
		t.Errorf("the escape on its line must stay escaped: %q", got)
	}
	if !strings.Contains(got, "\n      first line\n") || !strings.Contains(got, "\n      third\n") {
		t.Errorf("the other lines lay out as they are: %q", got)
	}
}

func TestSingleLineDetailIsUnchanged(t *testing.T) {
	var b strings.Builder
	renderReadinessCheckLine(&b, "compiler", projectreadiness.Check{
		State:           projectreadiness.Fail,
		Code:            "typescript_compiler_missing",
		DeclaredVersion: "^5.4.0",
		Detail:          "a plain detail",
	})
	want := "  compiler: fail (typescript_compiler_missing) declared_version=^5.4.0 detail=a plain detail\n"
	if got := b.String(); got != want {
		t.Errorf("single-line check detail:\ngot  %q\nwant %q", got, want)
	}
	if got := renderAction("a plain detail"); got != "  prepare_compiler (executable=false) detail=a plain detail\n" {
		t.Errorf("single-line action detail changed: %q", got)
	}
	if got := renderAction("a\x1bb"); got != "  prepare_compiler (executable=false) detail=\"a\\x1bb\"\n" {
		t.Errorf("single-line detail with an escape changed: %q", got)
	}
}
