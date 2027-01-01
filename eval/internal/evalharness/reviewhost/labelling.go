package reviewhost

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"time"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

const (
	labellers  = 2
	labelCalls = 10
	labelTime  = 30 * time.Minute
	// labelTokens is the most that one call may use. It gets ten findings and has no tools.
	labelTokens = 500_000
)

// Sample are the findings that the labelling agents see, in batches, each as one of them reads it. Key says which
// record each came from, and no agent gets it.
type Sample struct {
	Items [][]string      `json:"items"`
	Key   json.RawMessage `json:"key"`
}

// labelAnswer is one agent's answer to one batch, as it was given.
type labelAnswer struct {
	SchemaVersion string             `json:"schema_version"`
	RunID         string             `json:"run_id"`
	Labeller      int                `json:"labeller"`
	Batch         int                `json:"batch"`
	Attempt       int                `json:"attempt"`
	StartedAt     time.Time          `json:"started_at"`
	EndedAt       time.Time          `json:"ended_at"`
	PromptSHA256  string             `json:"prompt_sha256"`
	ItemsSHA256   string             `json:"items_sha256"`
	Exit          reviewrecords.Exit `json:"exit"`
	Answer        string             `json:"answer"`
}

// labelling measures the matching program's error (design, section 9): it asks two new agents about each batch. The
// raw records are pushed by then, and nothing here changes them.
func (s *session) labelling(ctx context.Context, protocol Protocol, tasks []reviewtasks.Task) error {
	sample, err := s.sample(ctx, protocol, tasks)
	if err != nil {
		return err
	}
	work := blocks{phase: phaseLabelling, runs: 1, tokens: labelTokens, parallel: protocol.ParallelRuns}
	work.lastStart, work.stopOpen = protocol.Clock.StopOpenRuns.Add(labelTime), protocol.Clock.StopOpenRuns.Add(2*labelTime)
	settings := s.settings(phaseConfirmatory, protocol)
	settings.Caps.Tokens = min(settings.Caps.Tokens, labelTokens)
	batches := map[string][2]int{}
	for labeller := 1; labeller <= labellers; labeller++ {
		for batch := 1; batch <= len(sample.Items); batch++ {
			name := fmt.Sprintf("%d.%d", labeller, batch)
			work.order = append(work.order, name)
			batches[name] = [2]int{labeller, batch}
		}
	}
	work.run = func(ctx context.Context, block string, attempt int) (spent, error) {
		labeller, batch := batches[block][0], batches[block][1]
		items := strings.Join(sample.Items[batch-1], "\n\n")
		answer, err := s.Label(ctx, settings, strings.ReplaceAll(s.LabelPrompt, "{{items}}", items), s.heard)
		if err != nil {
			return spent{trials: 1, tokens: answer.Tokens}, err
		}
		data, err := encodeJSON(labelAnswer{
			SchemaVersion: "1", RunID: s.state.RunID, Labeller: labeller, Batch: batch, Attempt: attempt,
			StartedAt: answer.StartedAt, EndedAt: answer.EndedAt, Exit: answer.Exit, Answer: answer.Text,
			PromptSHA256: reviewrecords.SHA256([]byte(s.LabelPrompt)), ItemsSHA256: reviewrecords.SHA256([]byte(items)),
		})
		if err == nil {
			_, err = s.store(phaseLabelling).WriteDocument(block, data)
		}
		if errors.Is(err, fs.ErrExist) {
			err = nil // An answer was written just before a crash, and the first one counts.
		}
		return spent{trials: 1, tokens: answer.Tokens}, err
	}
	if err := s.phase(ctx, work); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if finished, _ := s.state.count(phaseLabelling, work.order); finished < len(work.order) {
		return fmt.Errorf("%d of %d answers are missing", len(work.order)-finished, len(work.order))
	}
	return nil
}

// sample draws once. After a crash the same drawing goes on, because some agents have answered it.
func (s *session) sample(ctx context.Context, protocol Protocol, tasks []reviewtasks.Task) (Sample, error) {
	var sample Sample
	path := s.Home.path("state", "sample.json")
	data, err := os.ReadFile(path)
	if err == nil {
		return sample, json.Unmarshal(data, &sample)
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return sample, err
	}
	records, err := s.finishedRecords()
	if err != nil {
		return sample, err
	}
	if sample, err = s.Draw(ctx, records, tasks, protocol.Seeds.Order); err != nil {
		return sample, fmt.Errorf("drawing the findings: %w", err)
	}
	if len(sample.Items) == 0 || len(sample.Items)*labellers > labelCalls {
		return sample, fmt.Errorf("the drawing gave %d batches", len(sample.Items))
	}
	if _, err := s.store(phaseLabelling).WriteDocument("sample", sample.Key); err != nil && !errors.Is(err, fs.ErrExist) {
		return sample, err
	}
	if data, err = encodeJSON(sample); err != nil {
		return sample, err
	}
	return sample, replaceFile(path, data)
}

// finishedRecords reads the confirmatory records of each finished block's finished try.
func (s *session) finishedRecords() ([]Record, error) {
	dir := s.Home.path("records", phaseConfirmatory)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var records []Record
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".json") || strings.HasSuffix(entry.Name(), ".held.json") {
			continue
		}
		data, err := os.ReadFile(s.Home.path("records", phaseConfirmatory, entry.Name()))
		if err != nil {
			return nil, err
		}
		record, err := reviewrecords.Decode(data)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", entry.Name(), err)
		}
		attempts := s.state.attempts(phaseConfirmatory, record.BlockID)
		if record.Attempt <= len(attempts) && attempts[record.Attempt-1].Outcome == outcomeFinished {
			records = append(records, record)
		}
	}
	return records, nil
}
