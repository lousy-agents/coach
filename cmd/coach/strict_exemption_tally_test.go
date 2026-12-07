package main

import (
	"fmt"
	"sync"

	. "github.com/onsi/ginkgo/v2"
)

type strictExemptionTally struct {
	mu                       sync.Mutex
	checked, exemptAtZero    int
	exemptCauseBesideOther   int
	exampleBesideOther       string
	exampleExemptAtZeroFirst string
}

var strictExemptionRuns strictExemptionTally

func (t *strictExemptionTally) record(exempt, besideOther bool, example string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.checked++
	if exempt {
		t.exemptAtZero++
		if t.exampleExemptAtZeroFirst == "" {
			t.exampleExemptAtZeroFirst = example
		}
	}
	if besideOther {
		t.exemptCauseBesideOther++
		if t.exampleBesideOther == "" {
			t.exampleBesideOther = example
		}
	}
}

var _ = ReportAfterSuite("strict exemption oracle tally", func(Report) {
	strictExemptionRuns.mu.Lock()
	defer strictExemptionRuns.mu.Unlock()
	fmt.Printf("strict exemption oracle: %d strict-flag runs checked; %d exit 0 on an incomplete report (all exempt-only); %d exit 3 with the exempt cause beside another cause on a complete model; example: %s\n",
		strictExemptionRuns.checked, strictExemptionRuns.exemptAtZero, strictExemptionRuns.exemptCauseBesideOther, strictExemptionRuns.exampleBesideOther)
})
