package codesignalcli

import (
	"reflect"
	"testing"

	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/semantics"
)

func TestOnlyAHeadFileThatHasASyntaxErrorIsUnparsed(t *testing.T) {
	files := []codesignal.FileChange{
		{Path: "app/page.tsx", Head: &semantics.Result{ParseStatus: "syntax_errors"}},
		{Path: "app/deleted.tsx", Head: nil},
		{Path: "app/layout.tsx", Head: &semantics.Result{ParseStatus: "ok"}},
		{Path: "lib/b.ts", Head: &semantics.Result{ParseStatus: "syntax_errors"}},
	}

	got := unparsedHeadPaths(files)

	want := []string{"app/page.tsx", "lib/b.ts"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("unparsed = %v; want %v", got, want)
	}
}
