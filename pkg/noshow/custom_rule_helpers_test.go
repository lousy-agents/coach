package noshow_test

import (
	"context"

	"github.com/lousy-agents/coach/pkg/noshow"
)

// fakeRule is a custom rule whose answers a spec sets: check, when set, decides them; otherwise it returns findings and
// err as they are.
type fakeRule struct {
	id       string
	findings []noshow.Finding
	err      error
	check    func(ctx context.Context, in noshow.RuleInput) ([]noshow.Finding, error)
}

func (r fakeRule) ID() string { return r.id }

func (r fakeRule) Check(ctx context.Context, in noshow.RuleInput) ([]noshow.Finding, error) {
	if r.check != nil {
		return r.check(ctx, in)
	}
	return r.findings, r.err
}

// fileLocalRule is a fakeRule that says whether it is file-local.
type fileLocalRule struct {
	fakeRule
	local bool
}

func (r fileLocalRule) FileLocal() bool { return r.local }

// panickingFileLocalRule panics when asked whether it is file-local.
type panickingFileLocalRule struct{ fakeRule }

func (panickingFileLocalRule) FileLocal() bool { panic("file-local " + canary) }

// panickingIDRule panics when asked its id.
type panickingIDRule struct{ fakeRule }

func (panickingIDRule) ID() string { panic("id " + canary) }

// customFinding is a finding that meets the custom-rule contract, at path, on line 1.
func customFinding(path string) noshow.Finding {
	return noshow.Finding{
		RuleVersion: 1, Severity: noshow.SeverityMedium, Confidence: noshow.ConfidenceHigh,
		Basis: noshow.BasisDeterministic, Path: path,
		Range:       &noshow.Range{StartLine: 1, EndLine: 1, StartColumn: 1, EndColumn: 3},
		Subject:     noshow.RepositoryText{Text: "subject"},
		Evidence:    noshow.RepositoryText{Text: "evidence"},
		Problem:     "The team's rule is broken here.",
		Remediation: "Fix it the team's way.",
	}
}

// customCheckFailed is the check-failed notice a custom rule's failure gives.
func customCheckFailed(rule string, reason noshow.NoticeReason, count int) noshow.Notice {
	return noshow.Notice{
		Code: noshow.NoticeCheckFailed, Path: ".", Incomplete: true,
		Detail: noshow.NoticeDetail{Reason: reason, RuleID: rule, Count: count},
	}
}

// readingRule reads name with the reader it is given and returns what it read in sink.
func readingRule(id, name string, sink *readResult) fakeRule {
	return fakeRule{id: id, check: func(_ context.Context, in noshow.RuleInput) ([]noshow.Finding, error) {
		sink.content, sink.err = in.Reader.ReadFile(name)
		return nil, nil
	}}
}

// readResult is what one read through a rule's reader returned.
type readResult struct {
	content []byte
	err     error
}

// factsRecorder is a custom rule that keeps a copy of the facts it was given.
func factsRecorder(id string, sink *noshow.Facts) fakeRule {
	return fakeRule{id: id, check: func(_ context.Context, in noshow.RuleInput) ([]noshow.Finding, error) {
		*sink = in.Facts
		return nil, nil
	}}
}
