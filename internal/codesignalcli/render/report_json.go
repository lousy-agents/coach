package render

import (
	"encoding/json"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

// ReportJSON renders report as its canonical JSON representation followed
// by exactly one trailing newline, with no CLI-only wrapper fields added. A scan that is incomplete carries the causes the
// text report names (IncompleteCauses), so a consumer that reads only the JSON can say why.
func ReportJSON(report *codesignal.Report) ([]byte, error) {
	withCauses := *report
	withCauses.IncompleteCauses = IncompleteCauses(report)
	withCauses.Summary.FilesNotInScope = codesignal.NotInScopePathCount(report)
	encoded, err := json.Marshal(withCauses)
	if err != nil {
		return nil, err
	}
	return append(encoded, '\n'), nil
}
