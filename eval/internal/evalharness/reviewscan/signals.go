package reviewscan

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/lousy-agents/coach/eval/internal/evalgrade/findingmatch"
	"github.com/lousy-agents/coach/eval/internal/evalmanifest"
)

type signal struct {
	RuleID    string `json:"rule_id"`
	Lifecycle string `json:"lifecycle"`
}

// marks sorts the findings of a report. The signals come beside them, because a finding has only its category.
func (s scanner) marks(key evalmanifest.ReviewKey, located findingmatch.Located, report []byte) ([]findingmatch.Finding, []signal, []findingmatch.Mark, error) {
	present, signals, err := presentSignals(report)
	if err != nil {
		return nil, nil, nil, err
	}
	findings, err := findingmatch.ParseCoachSignals(s.rules, present)
	if err != nil {
		return nil, nil, nil, err
	}
	if len(signals) != len(findings) {
		return nil, nil, nil, fmt.Errorf("%d signals gave %d findings", len(signals), len(findings))
	}
	return findings, signals, findingmatch.Match(s.rules, key, located, findings), nil
}

// presentSignals leaves out the resolved ones. Coach lists them to say that the change removed a finding.
func presentSignals(report []byte) ([]byte, []signal, error) {
	var all struct {
		Signals []json.RawMessage `json:"signals"`
	}
	if err := json.Unmarshal(report, &all); err != nil {
		return nil, nil, err
	}
	if all.Signals == nil {
		return nil, nil, errors.New("coach's report has no signals")
	}
	kept, signals := []json.RawMessage{}, []signal{}
	for _, raw := range all.Signals {
		var one signal
		if err := json.Unmarshal(raw, &one); err != nil {
			return nil, nil, err
		}
		if one.Lifecycle != "resolved" {
			kept, signals = append(kept, raw), append(signals, one)
		}
	}
	all.Signals = kept
	present, err := json.Marshal(all)
	return present, signals, err
}
