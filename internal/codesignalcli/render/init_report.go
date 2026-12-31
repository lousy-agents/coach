package render

import (
	"encoding/json"
	"io"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli/shellword"
	"github.com/lousy-agents/coach/internal/policyproposal"
)

const (
	layerViolationRule = "architecture.layer_violation"
	layerBypassRule    = "architecture.layer_bypass"
)

type initJSON struct {
	SchemaVersion  string                 `json:"schema_version"`
	Status         string                 `json:"status"`
	Revision       string                 `json:"revision"`
	Language       string                 `json:"language"`
	OtherLanguages []struct{}             `json:"other_languages"`
	PolicyPath     string                 `json:"policy_path"`
	Written        *string                `json:"written"`
	Policy         *policyproposal.Policy `json:"policy"`
	FileRules      []string               `json:"file_rules"`
	Rules          []initRule             `json:"rules"`
	Unproposed     initUnproposed         `json:"unproposed"`
	Findings       []initFinding          `json:"findings"`
	Verification   *initVerification      `json:"verification"`
	NextAction     initNextAction         `json:"next_action"`
}

type initRule struct {
	ID               string   `json:"id"`
	State            string   `json:"state"`
	From             string   `json:"from,omitempty"`
	To               string   `json:"to,omitempty"`
	Chain            []string `json:"chain,omitempty"`
	Weak             *bool    `json:"weak,omitempty"`
	CompilerEnforced *bool    `json:"compiler_enforced,omitempty"`
	Reason           string   `json:"reason,omitempty"`
	TurnOn           string   `json:"turn_on,omitempty"`
}

type initUnproposed struct {
	Cycle     initPairs `json:"cycle"`
	Unrelated initPairs `json:"unrelated"`
}

type initPairs struct {
	Count  int         `json:"count"`
	Sample [][2]string `json:"sample"`
}

type initFinding struct {
	RuleID string `json:"rule_id"`
	Path   string `json:"path"`
	Line   int    `json:"line"`
	From   string `json:"from"`
	To     string `json:"to"`
}

type initVerification struct {
	Complete bool     `json:"complete"`
	Causes   []string `json:"causes"`
}

type initNextAction struct {
	Kind           string  `json:"kind"`
	RequiresPerson bool    `json:"requires_person"`
	Command        *string `json:"command"`
}

// InitJSON writes the report of coach codesignal --init as one JSON document, with every field always present.
func InitJSON(w io.Writer, outcome policyproposal.Outcome) error {
	report := initJSON{
		SchemaVersion:  "1",
		Status:         outcome.Status,
		Revision:       outcome.Revision,
		Language:       outcome.Language,
		OtherLanguages: []struct{}{},
		PolicyPath:     outcome.PolicyPath,
		Written:        optional(outcome.Written),
		Policy:         outcome.Policy,
		FileRules:      outcome.FileRules,
		Rules:          initRules(outcome),
		Unproposed:     initUnproposed{Cycle: initPairsOf(outcome.Cycles), Unrelated: initPairsOf(outcome.Unrelated)},
		Findings:       initFindings(outcome.Verification),
		Verification:   initVerificationOf(outcome.Verification),
		NextAction: initNextAction{
			Kind:           outcome.NextAction.Kind,
			RequiresPerson: outcome.NextAction.RequiresPerson,
			Command:        optional(shellword.Join(outcome.NextAction.Words)),
		},
	}
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	encoder.SetEscapeHTML(false)
	return encoder.Encode(report)
}

func initRules(outcome policyproposal.Outcome) []initRule {
	rules := []initRule{}
	for _, rule := range outcome.Rules {
		rules = append(rules, initRule{ID: layerViolationRule, State: "proposed", From: rule.From, To: rule.To,
			Chain: rule.Chain, Weak: &rule.Weak, CompilerEnforced: &rule.CompilerEnforced})
	}
	switch outcome.Status {
	case policyproposal.StatusProposed:
		rules = append(rules, initRule{ID: layerBypassRule, State: "off", Reason: requiredLayerReason, TurnOn: requiredLayerTurnOn(outcome)})
	case policyproposal.StatusNoRules:
		rules = append(rules,
			initRule{ID: layerViolationRule, State: "off", Reason: outcome.Reason, TurnOn: "write layers and forbidden_imports in " + outcome.PolicyPath},
			initRule{ID: layerBypassRule, State: "off", Reason: "it needs the names of the layers first", TurnOn: "write layers and required_layer in " + outcome.PolicyPath})
	}
	return rules
}

const requiredLayerReason = "imports do not show which layer every handler must pass through"

func requiredLayerTurnOn(outcome policyproposal.Outcome) string {
	names := make([]string, len(outcome.Policy.Layers))
	for i, layer := range outcome.Policy.Layers {
		names[i] = shellword.Display(layer.Name)
	}
	return `add "required_layer": "<name>" to the policy file. Names: ` + strings.Join(names, ", ") + "."
}

func initPairsOf(pairs policyproposal.Pairs) initPairs {
	return initPairs{Count: pairs.Count, Sample: append([][2]string{}, pairs.Sample...)}
}

func initFindings(verification *policyproposal.Verification) []initFinding {
	findings := []initFinding{}
	if verification == nil {
		return findings
	}
	for _, finding := range verification.Findings {
		findings = append(findings, initFinding(finding))
	}
	return findings
}

func initVerificationOf(verification *policyproposal.Verification) *initVerification {
	if verification == nil {
		return nil
	}
	return &initVerification{Complete: verification.Complete, Causes: append([]string{}, slices.Clone(verification.Causes)...)}
}

func optional(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
