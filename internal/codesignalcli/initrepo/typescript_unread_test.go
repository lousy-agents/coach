package initrepo

import (
	"testing"

	"github.com/lousy-agents/coach/pkg/projectmodel"
)

func TestUnreadTypeScriptSaysWhetherAnEditCanSupplyWhatIsMissing(t *testing.T) {
	for _, row := range []struct {
		name        string
		diagnostic  projectmodel.Diagnostic
		gap         string
		unsupported bool
	}{
		{"an analyzer that did not run", projectmodel.Diagnostic{Code: projectmodel.DiagBackendUnavailable, Message: "it stopped"}, "it stopped.", true},
		{"a configuration from a package", projectmodel.Diagnostic{Code: "ts_config_diagnostic", Path: "tsconfig.json", Message: "Reading it is not yet supported."}, "tsconfig.json: Reading it is not yet supported.", true},
		{"a cause an edit removes", projectmodel.Diagnostic{Code: "project_file_syntax_error", Path: "src/a.ts"}, "src/a.ts: project_file_syntax_error.", false},
	} {
		t.Run(row.name, func(t *testing.T) {
			gaps, unsupported := unreadTypeScript(projectmodel.Coverage{Diagnostics: []projectmodel.Diagnostic{row.diagnostic}})

			if len(gaps) != 1 || gaps[0] != row.gap || unsupported != row.unsupported {
				t.Errorf("unreadTypeScript = %q, %v; want %q, %v", gaps, unsupported, row.gap, row.unsupported)
			}
		})
	}
}
