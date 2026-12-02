package tssetup

import (
	"bytes"
	"strings"
	"testing"

	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
)

func TestPolicyDisclosureShowsItsRootEscapedOnlyWhenItCarriesAControl(t *testing.T) {
	rows := []struct {
		name, root, want string
	}{
		{"a root with an escape and a NEL is quoted", "pkg\x1b[31mX\u0085Y", `(root="pkg\x1b[31mX\u0085Y")`},
		{"a printable root is printed as it is", "apps/web", "(root=apps/web)"},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			readiness := &projectreadiness.Result{Warnings: []projectreadiness.Warning{{Code: projectreadiness.WarnPolicyNotCommitted, Root: row.root}}}
			var out bytes.Buffer
			printPolicyDisclosure(&out, readiness)
			got := out.String()
			if strings.ContainsAny(got, "\x1b\u0085") {
				t.Errorf("a raw escape or NEL reaches the policy disclosure: %q", got)
			}
			if !strings.Contains(got, row.want) {
				t.Errorf("the root is not shown as %q: %q", row.want, got)
			}
		})
	}
}
