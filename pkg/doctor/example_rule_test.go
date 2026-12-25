package doctor_test

import (
	"context"
	"fmt"
	"log"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
)

// noTODO finds lines that hold TODO in the files that set up an agent, which reads such a line as an instruction.
type noTODO struct{}

func (noTODO) ID() string { return "acme/no-todo" }

func (noTODO) Check(_ context.Context, in doctor.RuleInput) ([]doctor.Finding, error) {
	var findings []doctor.Finding
	for _, path := range in.Facts.AgentFiles {
		content, err := in.Reader.ReadFile(path)
		if err != nil {
			return nil, err // The report then says that this rule could not decide.
		}
		findings = append(findings, todosIn(path, string(content))...)
	}
	return findings, nil
}

func todosIn(path, content string) []doctor.Finding {
	var findings []doctor.Finding
	for i, line := range strings.Split(content, "\n") {
		if !strings.Contains(line, "TODO") {
			continue
		}
		findings = append(findings, doctor.Finding{
			RuleVersion: 1,
			Severity:    doctor.SeverityLow,
			Confidence:  doctor.ConfidenceMedium,
			Basis:       doctor.BasisHeuristic,
			Path:        path,
			Range:       &doctor.Range{StartLine: i + 1, EndLine: i + 1},
			Subject:     doctor.RepositoryText{Text: "TODO"},
			Evidence:    doctor.RepositoryText{Text: line},
			Problem:     "An agent reads this unfinished note as an instruction.",
			Remediation: "Finish the note or remove the line.",
		})
	}
	return findings
}

// Add a check of your own. Run fills in the finding's RuleID, ID and Fingerprint, and puts it in the report's order
// among the built-in findings.
func ExampleRule() {
	repository := fstest.MapFS{
		"CLAUDE.md": {Data: []byte("# Web shop\n\nTODO: describe the release steps.\n")},
	}
	report, err := doctor.Run(context.Background(), doctor.Input{
		FS:    repository,
		Rules: []doctor.Rule{noTODO{}},
	})
	if err != nil {
		log.Fatal(err)
	}

	for _, finding := range report.Findings {
		fmt.Println(finding.ID)
		fmt.Println(finding.Remediation)
	}
	// Output:
	// acme/no-todo:CLAUDE.md:3:0
	// Finish the note or remove the line.
}
