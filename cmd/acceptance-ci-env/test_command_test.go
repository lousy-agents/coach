package main

import (
	"slices"
	"testing"
)

func TestTestCommandRunsTheGinkgoCLIForALeadingGinkgoAndGoTestOtherwise(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want []string
	}{
		{"a leading ginkgo", []string{"ginkgo", "-p", "--timeout=25m", "./cmd/coach", "--", "-test.run=TestCoachAcceptance"}, []string{"go", "tool", "ginkgo", "-p", "--timeout=25m", "./cmd/coach", "--", "-test.run=TestCoachAcceptance"}},
		{"go test arguments", []string{"-timeout", "25m", "./cmd/coach"}, []string{"go", "test", "-timeout", "25m", "./cmd/coach"}},
		{"ginkgo named as a package, not first", []string{"./pkg/...", "ginkgo"}, []string{"go", "test", "./pkg/...", "ginkgo"}},
		{"no arguments", nil, []string{"go", "test", "./..."}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := testCommand(tc.args); !slices.Equal(got, tc.want) {
				t.Errorf("testCommand(%q) = %q, want %q", tc.args, got, tc.want)
			}
		})
	}
}
