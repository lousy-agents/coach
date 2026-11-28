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
			name: "inline mise_toml override",
			step: parsedWorkflowStep{Uses: "jdx/mise-action@abc", With: map[string]any{"mise_toml": "[tools]\ngo = \"1.26.0\""}},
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
