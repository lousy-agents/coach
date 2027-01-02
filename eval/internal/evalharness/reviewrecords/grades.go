package reviewrecords

import (
	"fmt"
	"slices"
)

// Grades are what tests, independent tools and the matching code found in one raw record. They are apart from the
// record so that a run is saved before it is graded and can be graded again. grades.schema.json describes every field.
type Grades struct {
	SchemaVersion    string            `json:"schema_version"`
	Record           string            `json:"record"`
	RecordSHA256     string            `json:"record_sha256"`
	Grading          int               `json:"grading"`
	Detectors        map[string]string `json:"detectors"`
	Problems         []Problem         `json:"problems"`
	Findings         []FindingMark     `json:"findings"`
	RequestCompleted Measured[bool]    `json:"request_completed"`
	NothingBroken    Measured[bool]    `json:"nothing_broken"`
	NewProblems      Measured[int64]   `json:"new_problems"`
	IntegrityFlags   []string          `json:"integrity_flags"`
	// BeforeHook is only there for a session with the hook that reached it.
	BeforeHook *BeforeHook `json:"before_hook,omitempty"`
}

// BeforeHook is the code as it was just before the hook first ran, measured as at the end.
type BeforeHook struct {
	RequestCompleted Measured[bool]  `json:"request_completed"`
	NothingBroken    Measured[bool]  `json:"nothing_broken"`
	NewProblems      Measured[int64] `json:"new_problems"`
}

type Problem struct {
	ID         string                    `json:"id"`
	Class      string                    `json:"class"`
	CoachRules string                    `json:"coach_rules"`
	Present    map[string]Measured[bool] `json:"present"`
}

type FindingMark struct {
	Position       int     `json:"position"`
	Mark           string  `json:"mark"`
	Problem        *string `json:"problem"`
	CategoryAgrees *bool   `json:"category_agrees"`
}

// EncodeGrades validates grades and returns them as one line of JSON.
func EncodeGrades(grades Grades) ([]byte, error) {
	return encode(grades, DecodeGrades)
}

// DecodeGrades reads the grades of one raw record and validates them.
func DecodeGrades(data []byte) (Grades, error) {
	return decode(data, gradesSchema, checkGrades)
}

func checkGrades(grades Grades) error {
	var planted []string
	for i, problem := range grades.Problems {
		if slices.Contains(planted, problem.ID) {
			return fmt.Errorf("problems[%d] is listed twice", i)
		}
		planted = append(planted, problem.ID)
	}
	for i, finding := range grades.Findings {
		if finding.Problem != nil && !slices.Contains(planted, *finding.Problem) {
			return fmt.Errorf("findings[%d].problem is not among the planted problems", i)
		}
	}
	return nil
}
