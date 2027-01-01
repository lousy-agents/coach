package main

import (
	"encoding/json"
	"fmt"

	. "github.com/onsi/ginkgo/v2"
	"github.com/onsi/ginkgo/v2/types"
)

// strictExemptionEntry names the report entry each strict-flag run adds to its spec. Under `ginkgo -p` every process
// has its own memory and only process 1 runs ReportAfterSuite, so the tally is carried in the specs' reports, which
// Ginkgo sends to process 1, and summed there.
const strictExemptionEntry = "strict exemption oracle run"

type strictExemptionRun struct {
	ExemptAtZero bool   `json:"exempt_at_zero"`
	BesideOther  bool   `json:"beside_other"`
	Example      string `json:"example"`
}

type strictExemptionTally struct {
	checked, exemptAtZero    int
	exemptCauseBesideOther   int
	exampleBesideOther       string
	exampleExemptAtZeroFirst string
}

type strictExemptionRecorder struct{}

var strictExemptionRuns strictExemptionRecorder

func (strictExemptionRecorder) record(exempt, besideOther bool, example string) {
	AddReportEntry(strictExemptionEntry, strictExemptionRun{ExemptAtZero: exempt, BesideOther: besideOther, Example: example}, ReportEntryVisibilityNever)
}

// strictExemptionRunOf reads one entry's run: in the process that added it the raw value is there, and from another
// process only its JSON is.
func strictExemptionRunOf(entry types.ReportEntry) (strictExemptionRun, bool) {
	if run, ok := entry.Value.GetRawValue().(strictExemptionRun); ok {
		return run, true
	}
	var run strictExemptionRun
	return run, json.Unmarshal([]byte(entry.Value.AsJSON), &run) == nil
}

func tallyStrictExemptionRuns(report Report) strictExemptionTally {
	var tally strictExemptionTally
	for _, spec := range report.SpecReports {
		for _, entry := range spec.ReportEntries {
			if entry.Name != strictExemptionEntry {
				continue
			}
			run, ok := strictExemptionRunOf(entry)
			if !ok {
				Fail("a strict exemption oracle entry did not decode: " + entry.Value.AsJSON)
			}
			tally.checked++
			if run.ExemptAtZero {
				tally.exemptAtZero++
				if tally.exampleExemptAtZeroFirst == "" {
					tally.exampleExemptAtZeroFirst = run.Example
				}
			}
			if run.BesideOther {
				tally.exemptCauseBesideOther++
				if tally.exampleBesideOther == "" {
					tally.exampleBesideOther = run.Example
				}
			}
		}
	}
	return tally
}

var _ = ReportAfterSuite("strict exemption oracle tally", func(report Report) {
	tally := tallyStrictExemptionRuns(report)
	fmt.Printf("strict exemption oracle: %d strict-flag runs checked; %d exit 0 on an incomplete report (all exempt-only); %d exit 3 with the exempt cause beside another cause on a complete model; example: %s\n",
		tally.checked, tally.exemptAtZero, tally.exemptCauseBesideOther, tally.exampleBesideOther)
})
