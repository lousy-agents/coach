package projectreadiness

import "testing"

func TestARefusalForALinkOutOfTheRepositoryNamesItInWords(t *testing.T) {
	want := "node_modules leads outside the repository, so Coach did not run it"

	if got := RefusalSentence("node_modules", RefusalCauseLeavesRepository); got != want {
		t.Fatalf("RefusalSentence = %q, want %q", got, want)
	}
}

func TestARefusalWhoseCauseHasNoWordingIsStillSaid(t *testing.T) {
	want := "node_modules was refused, so Coach did not run it"

	if got := RefusalSentence("node_modules", "unknown"); got != want {
		t.Fatalf("RefusalSentence = %q, want %q", got, want)
	}
}
