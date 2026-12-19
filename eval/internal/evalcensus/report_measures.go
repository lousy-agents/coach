package evalcensus

import (
	"encoding/json"
	"strings"
)

// ReportMeasures counts every signal in a Coach report, not only the corpus
// rules', and shares two of the counts over all findings. A share is nil when
// there are no findings, so an empty report never reads as an all-clear.
type ReportMeasures struct {
	Findings           int      `json:"findings"`
	OutsideVendor      int      `json:"outside_vendor"`
	NamingSubject      int      `json:"naming_subject"`
	OutsideVendorShare *float64 `json:"outside_vendor_share,omitempty"`
	NamingSubjectShare *float64 `json:"naming_subject_share,omitempty"`
}

// MeasuresFromReport measures Coach's JSON report, or returns nil when the
// report cannot be read as one with signals.
func MeasuresFromReport(report []byte) *ReportMeasures {
	var decoded struct {
		Signals *[]reportSignal `json:"signals"`
	}
	if err := json.Unmarshal(report, &decoded); err != nil || decoded.Signals == nil {
		return nil
	}
	measures := &ReportMeasures{Findings: len(*decoded.Signals)}
	for _, signal := range *decoded.Signals {
		if !inVendoredTree(signal.Path) {
			measures.OutsideVendor++
		}
		if signal.Subject != "" {
			measures.NamingSubject++
		}
	}
	measures.OutsideVendorShare = share(measures.OutsideVendor, measures.Findings)
	measures.NamingSubjectShare = share(measures.NamingSubject, measures.Findings)
	return measures
}

func inVendoredTree(path string) bool {
	for _, segment := range strings.Split(path, "/") {
		if segment == "vendor" || segment == "node_modules" {
			return true
		}
	}
	return false
}

func share(part, whole int) *float64 {
	if whole == 0 {
		return nil
	}
	value := float64(part) / float64(whole)
	return &value
}
