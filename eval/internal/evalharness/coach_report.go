package evalharness

import (
	"encoding/json"
	"fmt"
)

// coachReport is the part of a coach report the table reads.
type coachReport struct {
	Signals     *[]observedFinding `json:"signals"`
	Diagnostics []struct {
		Kind string `json:"kind"`
	} `json:"diagnostics"`
	Provenance struct {
		Runtime struct {
			CompilerOrigin string `json:"compiler_origin"`
		} `json:"runtime"`
	} `json:"project_provenance"`
}

// globalCompilerOrigin is what coach reports when it resolved the TypeScript compiler from the machine's mise and not from
// the project, which the run refuses: the pinned compiler is copied into the tree, so a scan that did not use it
// depends on the machine (design section 8, isolation step 1).
const globalCompilerOrigin = "mise_global"

// globalCompilerRefusal is the message of the refusal for a scan labelled label, or "" when its compiler did not come from the
// machine's mise.
func (r coachReport) globalCompilerRefusal(label string) string {
	if r.Provenance.Runtime.CompilerOrigin != globalCompilerOrigin {
		return ""
	}
	return fmt.Sprintf("%s: coach resolved the TypeScript compiler from the machine's mise (compiler_origin %s), not the pinned compiler installed in the tree, so the scan depends on the machine", label, globalCompilerOrigin)
}

func (r coachReport) kinds() []string {
	kinds := []string{}
	for _, diagnostic := range r.Diagnostics {
		kinds = append(kinds, diagnostic.Kind)
	}
	return kinds
}

func readReport(report string) (coachReport, error) {
	var parsed coachReport
	if err := json.Unmarshal([]byte(report), &parsed); err != nil {
		return coachReport{}, fmt.Errorf("the coach report is not JSON: %v", err)
	}
	if parsed.Signals == nil {
		return coachReport{}, fmt.Errorf("the coach report has no signals key")
	}
	return parsed, nil
}
