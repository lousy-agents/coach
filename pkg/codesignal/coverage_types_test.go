package codesignal

import "testing"

// A Coverage is passed by value between the baseline steps, so a count that is changed through its pointer would change
// every copy. The helpers replace the count: the coverage they were called on keeps its own.
func TestCoverageChangesLeaveTheCoverageTheyWereCalledOnAlone(t *testing.T) {
	original := MeasuredCoverage()
	changes := map[string]func(Coverage) Coverage{
		"tracked":      func(c Coverage) Coverage { return c.WithTrackedChange(3) },
		"analysed":     func(c Coverage) Coverage { return c.WithAnalyzedChange(3) },
		"unanalysable": func(c Coverage) Coverage { return c.WithUnanalyzableChange(3) },
	}
	for name, change := range changes {
		t.Run(name, func(t *testing.T) { expectOriginalUntouched(t, original, change(original)) })
	}
}

func expectOriginalUntouched(t *testing.T, original, changed Coverage) {
	t.Helper()
	if Count(original.TrackedFilesDiscovered) != 0 || Count(original.FilesAnalyzed) != 0 || Count(original.FilesUnanalyzable) != 0 {
		t.Errorf("the coverage the change was called on is now %d/%d/%d, want 0/0/0",
			Count(original.TrackedFilesDiscovered), Count(original.FilesAnalyzed), Count(original.FilesUnanalyzable))
	}
	if Count(changed.TrackedFilesDiscovered)+Count(changed.FilesAnalyzed)+Count(changed.FilesUnanalyzable) != 3 {
		t.Errorf("the changed coverage is %d/%d/%d, want exactly one count moved by 3",
			Count(changed.TrackedFilesDiscovered), Count(changed.FilesAnalyzed), Count(changed.FilesUnanalyzable))
	}
}

func TestAMeasuredCoveragePrintsItsThreeCountsAtZeroAndAnUnmeasuredOneDoesNot(t *testing.T) {
	measured := MeasuredCoverage()
	if measured.TrackedFilesDiscovered == nil || measured.FilesAnalyzed == nil || measured.FilesUnanalyzable == nil {
		t.Errorf("a measured coverage has a nil count: %+v", measured)
	}
	var unmeasured Coverage
	if unmeasured.TrackedFilesDiscovered != nil || unmeasured.FilesAnalyzed != nil || unmeasured.FilesUnanalyzable != nil {
		t.Errorf("an unmeasured coverage has a count: %+v", unmeasured)
	}
}
