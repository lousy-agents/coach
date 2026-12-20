package doctor_test

import (
	"fmt"
	"os"

	. "github.com/onsi/ginkgo/v2"
)

// specDigestsBaseEnv names a file holding the base commit's spec-digests.json. The doctor-spec-history mise task
// sets it and selects the check by specHistoryLabel; CI runs that task on every pull request, merge-queue run and
// push to main.
const (
	specDigestsBaseEnv = "COACH_DOCTOR_SPEC_DIGESTS_BASE"
	specHistoryLabel   = "spec-history-base"
)

// requiredBaseRecordPath returns the base record's path. In an ordinary run, which has no base record, the check
// skips; when a label filter selects it, a missing record fails, so the gate never passes having checked nothing.
func requiredBaseRecordPath() string {
	path := os.Getenv(specDigestsBaseEnv)
	if path == "" && specHistorySelected(GinkgoLabelFilter()) {
		Fail(specDigestsBaseEnv + " is not set, but the spec-history check was selected; run `mise run doctor-spec-history`")
	}
	if path == "" {
		Skip(specDigestsBaseEnv + " is not set; `mise run doctor-spec-history` sets it from the base commit")
	}
	return path
}

// specHistorySelected reports whether a label filter selects the spec-history check: the filter matches the check's
// label and would not also match a spec with no labels, so a filter that only excludes other labels selects nothing.
func specHistorySelected(filter string) bool {
	return Label(specHistoryLabel).MatchesLabelFilter(filter) && !Label().MatchesLabelFilter(filter)
}

// checkAppendOnly fails when head changes or drops an entry the base branch already has. An entry on the base was
// released with its digest, so changing it would let a spec change ship without a spec_version bump. An entry only
// the head has is unreleased and may still change.
func checkAppendOnly(base, head specDigests) error {
	if len(head.Versions) < len(base.Versions) {
		return fmt.Errorf("%s drops entries the base branch has; entries are append-only", specDigestsPath)
	}
	for i, entry := range base.Versions {
		if head.Versions[i] != entry {
			return fmt.Errorf("%s entry %d changes %s, which the base branch already records as %s; entries are "+
				"append-only, so bump spec_version and append a new entry instead", specDigestsPath, i,
				head.Versions[i].SpecVersion, entry.SpecVersion)
		}
	}
	return nil
}
