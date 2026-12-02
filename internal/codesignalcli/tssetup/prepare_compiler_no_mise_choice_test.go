package tssetup

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/lousy-agents/coach/internal/codesignalcli/policyref"
	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
	"github.com/lousy-agents/coach/internal/codesignalcli/tstoolchain"
)

func TestPrepareCompilerReportsNoChoicesWhenItsExecutableActionHasNoMiseOrigin(t *testing.T) {
	const wording = "Coach analyses with TypeScript 7.0.2. This project declares 7.0.2 (installed 5.9.3). To scan it without changing the project, make 7.0.2 available through mise, with this command:\n" +
		"  mise use -g npm:typescript@7.0.2"
	readiness := &projectreadiness.Result{
		Warnings: []projectreadiness.Warning{{Code: projectreadiness.WarnPolicyNotCommitted, Root: "."}},
		Checks: projectreadiness.Checks{
			Policy: projectreadiness.Check{State: projectreadiness.Pass},
			Compiler: projectreadiness.Check{
				State:           projectreadiness.Fail,
				Code:            projectreadiness.GapTypescriptVersionMismatch,
				DeclaredVersion: tstoolchain.SupportedTypescriptVersions[0],
				Detail:          wording,
			},
		},
		NextActions: []projectreadiness.NextAction{{
			Kind:       projectreadiness.NextActionPrepareCompiler,
			Executable: true,
			Choices:    []string{"project_package"},
		}},
	}
	action, ok := prepareCompilerNextAction(readiness)
	if !ok || !action.Executable {
		t.Fatalf("fixture must carry an executable prepare_compiler action, got ok=%v action=%+v", ok, action)
	}

	var out bytes.Buffer
	var policy policyref.Ref
	result := RunPrepareCompilerMiseSetup(publishedSources(), context.Background(), t.TempDir(), "", policy, readiness, strings.NewReader(""), &out)

	if !result.NoChoicesOffered {
		t.Fatalf("NoChoicesOffered = false when the executable action names no mise origin, want true: %+v", result)
	}
	if result.Cancelled || result.Choice != "" {
		t.Fatalf("no mise choice exists to select or cancel, got %+v", result)
	}
	if out.Len() != 0 {
		t.Fatalf("no disclosure or prompt is written before NoChoicesOffered, wrote %q", out.String())
	}
	if result.CompilerGuidance != wording {
		t.Fatalf("CompilerGuidance = %q, want the unsupported-TypeScript wording %q", result.CompilerGuidance, wording)
	}
}
