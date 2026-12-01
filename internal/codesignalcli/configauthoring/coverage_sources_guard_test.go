package configauthoring

import (
	"errors"
	"strings"
	"testing"
)

func TestReadCoverageSourcesIsUndeterminedWithTheListingErrorWhenTheRepositoryCannotBeListed(t *testing.T) {
	listingErr := errors.New("git ls-files failed: not a repository")
	read := func(string) (SourceReport, error) { return SourceReport{}, listingErr }

	got := readCoverageSources(read, "/repository", []string{"app"})

	if got.undetermined != listingErr.Error() {
		t.Fatalf("a repository that cannot be listed is undetermined with the listing error, got undetermined=%q files=%v", got.undetermined, got.files)
	}
}

func TestCompilerUndeterminedReasonNamesTheVersionTheCompilerFound(t *testing.T) {
	reason := compilerUndeterminedReason(CompilerReadiness{
		Code:              "typescript_version_mismatch",
		FoundVersion:      "5.9.3",
		SupportedVersions: []string{"7.0.2"},
	})

	for _, want := range []string{"reports typescript_version_mismatch", ", found 5.9.3", ", supported 7.0.2"} {
		if !strings.Contains(reason, want) {
			t.Fatalf("the reason names the version the compiler found and the supported versions: want %q in %q", want, reason)
		}
	}
}
