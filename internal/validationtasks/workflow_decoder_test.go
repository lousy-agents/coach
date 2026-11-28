package validationtasks

import "testing"

func TestUnmarshalWorkflowAllowsScalarAndListTriggers(t *testing.T) {
	tests := []struct {
		name string
		raw  string
	}{
		{
			name: "scalar trigger",
			raw:  "name: Scalar\non: push\njobs:\n  lint:\n    steps:\n      - run: echo ok\n",
		},
		{
			name: "list trigger",
			raw:  "name: List\non: [workflow_dispatch, pull_request]\njobs:\n  lint:\n    steps:\n      - run: echo ok\n",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			parsed, err := unmarshalWorkflow([]byte(tc.raw))
			if err != nil {
				t.Fatalf("unmarshalWorkflow failed for %s: %v", tc.name, err)
			}
			triggers, err := decodeWorkflowTriggers(parsed.On)
			if err != nil {
				t.Fatalf("decodeWorkflowTriggers failed for %s: %v", tc.name, err)
			}
			if triggers.PullRequest != nil {
				t.Fatalf("expected nil PullRequest trigger for %s, got %+v", tc.name, triggers.PullRequest)
			}
		})
	}
}

func TestMiseStepProvisionsGoRejectsOverrides(t *testing.T) {
	tests := []struct {
		name string
		step parsedWorkflowStep
		want bool
	}{
		{
			name: "install_args go",
			step: parsedWorkflowStep{Uses: "jdx/mise-action@abc", With: map[string]any{"install_args": "go"}},
			want: true,
		},
		{
			name: "install false",
			step: parsedWorkflowStep{Uses: "jdx/mise-action@abc", With: map[string]any{"install": false, "install_args": "go"}},
			want: false,
		},
		{
			name: "install string false",
			step: parsedWorkflowStep{Uses: "jdx/mise-action@abc", With: map[string]any{"install": "false", "install_args": "go"}},
			want: false,
		},
		{
			name: "inline mise_toml override",
			step: parsedWorkflowStep{Uses: "jdx/mise-action@abc", With: map[string]any{"mise_toml": "[tools]\ngo = \"1.26.0\""}},
			want: false,
		},
		{
			name: "inline tool_versions override",
			step: parsedWorkflowStep{Uses: "jdx/mise-action@abc", With: map[string]any{"tool_versions": "go 1.26.0"}},
			want: false,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := miseStepProvisionsGo(tc.step); got != tc.want {
				t.Fatalf("miseStepProvisionsGo() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestJobProvisionsAndVerifiesGoBeforeGoReleaser(t *testing.T) {
	miseStep := parsedWorkflowStep{
		Uses: "jdx/mise-action@924e7c586e33d7d4bae9c14e26c5d22e2beb6e78",
		With: map[string]any{"version": "2026.11.14", "install_args": "go"},
	}
	verifierStep := parsedWorkflowStep{Run: ".github/scripts/verify-go-version.sh"}
	goreleaserStep := parsedWorkflowStep{Uses: "goreleaser/goreleaser-action@a4f02ab5355a589de60d917a659ce617ed19b3de"}

	tests := []struct {
		name  string
		steps []parsedWorkflowStep
		want  bool
	}{
		{
			name:  "valid tag release job invokes verifier before GoReleaser",
			steps: []parsedWorkflowStep{miseStep, verifierStep, goreleaserStep},
			want:  true,
		},
		{
			name:  "log-only echo command is rejected",
			steps: []parsedWorkflowStep{miseStep, {Run: `echo "go version from mise.toml"`}, goreleaserStep},
			want:  false,
		},
		{
			name:  "echoing verifier path is rejected",
			steps: []parsedWorkflowStep{miseStep, {Run: `echo ".github/scripts/verify-go-version.sh"`}, goreleaserStep},
			want:  false,
		},
		{
			name:  "verifier after GoReleaser is rejected",
			steps: []parsedWorkflowStep{miseStep, goreleaserStep, verifierStep},
			want:  false,
		},
		{
			name:  "missing mise-action is rejected",
			steps: []parsedWorkflowStep{verifierStep, goreleaserStep},
			want:  false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := jobProvisionsAndVerifiesGoBeforeGoReleaser(parsedWorkflowJob{Steps: tc.steps}); got != tc.want {
				t.Fatalf("jobProvisionsAndVerifiesGoBeforeGoReleaser() = %v, want %v", got, tc.want)
			}
		})
	}
}
