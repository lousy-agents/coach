package projectreadiness

import "testing"

func TestARefusalNamesItsCauseInWords(t *testing.T) {
	tests := map[string]struct {
		cause string
		want  string
	}{
		"a link out of the repository": {RefusalCauseLeavesRepository, "node_modules leads outside the repository, so Coach did not run it"},
		"a cause that has no wording":  {"unknown", "node_modules was refused, so Coach did not run it"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := RefusalSentence("node_modules", tc.cause); got != tc.want {
				t.Fatalf("RefusalSentence = %q, want %q", got, tc.want)
			}
		})
	}
}
