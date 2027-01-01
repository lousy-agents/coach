package projectreadiness

import "testing"

func TestEachCauseOfARefusalHasItsOwnSentence(t *testing.T) {
	causes := map[string]string{
		RefusalCauseLeavesRepository:      "p leads outside the repository, so Coach did not run it",
		RefusalCauseTooManyFiles:          "p holds more files than Coach checks, so Coach did not run it",
		RefusalCauseUnreadable:            "p could not be read, so Coach did not run it",
		RefusalCauseExportsOutsidePackage: "p names a file outside its package, so Coach did not run it",
	}
	seen := map[string]bool{}
	for cause, want := range causes {
		got := RefusalSentence("p", cause)
		if got != want {
			t.Errorf("RefusalSentence(%q) = %q, want %q", cause, got, want)
		}
		if seen[got] {
			t.Errorf("two causes share the sentence %q", got)
		}
		seen[got] = true
	}
}
