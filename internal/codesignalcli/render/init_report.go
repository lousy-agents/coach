package render

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli/shellword"
	"github.com/lousy-agents/coach/internal/policyproposal"
)

const layerViolationRule = "architecture.layer_violation"

type initJSON struct {
	SchemaVersion string                 `json:"schema_version"`
	Status        string                 `json:"status"`
	Revision      string                 `json:"revision"`
	Language      string                 `json:"language"`
	PolicyPath    string                 `json:"policy_path"`
	Written       *string                `json:"written"`
	Policy        *policyproposal.Policy `json:"policy"`
	Rules         []initRule             `json:"rules"`
	NextAction    initNextAction         `json:"next_action"`
}

type initRule struct {
	ID     string `json:"id"`
	State  string `json:"state"`
	From   string `json:"from,omitempty"`
	To     string `json:"to,omitempty"`
	Reason string `json:"reason,omitempty"`
}

type initNextAction struct {
	Kind           string  `json:"kind"`
	RequiresPerson bool    `json:"requires_person"`
	Command        *string `json:"command"`
}

// InitJSON writes the report of coach codesignal --init as one JSON document.
func InitJSON(w io.Writer, outcome policyproposal.Outcome) error {
	report := initJSON{
		SchemaVersion: "1",
		Status:        outcome.Status,
		Revision:      outcome.Revision,
		Language:      outcome.Language,
		PolicyPath:    outcome.PolicyPath,
		Written:       optional(outcome.Written),
		Policy:        outcome.Policy,
		Rules:         initRules(outcome),
		NextAction: initNextAction{
			Kind:           outcome.NextAction.Kind,
			RequiresPerson: outcome.NextAction.RequiresPerson,
			Command:        optional(shellword.Join(outcome.NextAction.Words)),
		},
	}
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(report)
}

func initRules(outcome policyproposal.Outcome) []initRule {
	rules := []initRule{}
	for _, rule := range outcome.Rules {
		rules = append(rules, initRule{ID: layerViolationRule, State: "proposed", From: rule.From, To: rule.To})
	}
	if outcome.Status == policyproposal.StatusNoRules {
		rules = append(rules, initRule{ID: layerViolationRule, State: "off", Reason: outcome.Reason})
	}
	return rules
}

func optional(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

// InitText writes the report of coach codesignal --init for a person.
func InitText(w io.Writer, outcome policyproposal.Outcome) error {
	var out strings.Builder
	fmt.Fprintf(&out, "coach codesignal --init: status %s (commit %.7s, %s)\n", outcome.Status, outcome.Revision, languageName(outcome.Language))
	switch outcome.Status {
	case policyproposal.StatusProposed:
		writeProposalText(&out, outcome)
	case policyproposal.StatusNoRules:
		fmt.Fprintf(&out, "Nothing was written.\nOff: import rules. Why: %s.\nNext: %s\n", outcome.Reason, shellword.Join(outcome.NextAction.Words))
	default:
		fmt.Fprintf(&out, "Nothing was written. A policy is already at %s.\nNext: %s\n", outcome.PolicyPath, shellword.Join(outcome.NextAction.Words))
	}
	_, err := io.WriteString(w, out.String())
	return err
}

func writeProposalText(out *strings.Builder, outcome policyproposal.Outcome) {
	switch {
	case outcome.Written == "":
		out.WriteString("Nothing was written and nothing is in effect.\n")
	case policyproposal.LoadedByDefaultScan(outcome.Written):
		fmt.Fprintf(out, "Wrote %s. It is in effect now.\n", shellword.Display(outcome.Written))
	default:
		fmt.Fprintf(out, "Wrote %s. A scan reads it only when told to.\n", shellword.Display(outcome.Written))
	}
	fmt.Fprintf(out, "\nProposed: %d import rules. Each records a direction your imports already follow.\n", len(outcome.Rules))
	for _, rule := range outcome.Rules {
		fmt.Fprintf(out, "  %s must not import %s\n", shellword.Display(rule.From), shellword.Display(rule.To))
	}
	out.WriteString("\nNext: a person decides whether to adopt these rules. If you are an agent, show this list and stop.\n")
	writeAdoptionSteps(out, outcome)
}

func writeAdoptionSteps(out *strings.Builder, outcome policyproposal.Outcome) {
	file := outcome.Written
	if file == "" {
		file = outcome.PolicyPath
		fmt.Fprintf(out, "To adopt:\n  coach codesignal --init --output %s\n", shellword.Word(file))
	} else {
		out.WriteString("To adopt:\n")
	}
	fmt.Fprintf(out, "  git add %s && git commit -m \"Add Coach policy\"\n", shellword.Word(file))
	if !policyproposal.LoadedByDefaultScan(file) {
		fmt.Fprintf(out, "Then scan with it:\n  %s\n", shellword.Join(policyproposal.ScanWords(file)))
	}
}

func languageName(language string) string {
	if language == "typescript" {
		return "TypeScript"
	}
	return "Go"
}
