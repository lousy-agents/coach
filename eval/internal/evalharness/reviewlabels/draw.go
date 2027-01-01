package reviewlabels

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

const (
	sampleSize = 50
	batchSize  = 10
)

// Sample is what the labellers read and, apart from it, where each finding came from.
type Sample struct {
	// Items are batches of findings as a labeller reads them. They hold code of the tasks and their answer keys.
	Items [][]string
	// Key is a SampleKey. It holds no text of a finding, so it can be published.
	Key json.RawMessage
}

// SampleKey says which finding of which record each drawn one is.
type SampleKey struct {
	SchemaVersion string  `json:"schema_version"`
	Seed          string  `json:"seed"`
	Findings      []Drawn `json:"findings"`
}

type Drawn struct {
	ID       string `json:"id"`
	Record   string `json:"record"`
	Position int    `json:"position"`
}

// Draw takes up to 50 findings, evenly from the arms, out of the records of tasks that have planted problems. The seed
// decides which, whatever the order of the records.
func Draw(ctx context.Context, records []reviewrecords.Record, tasks []reviewtasks.Task, seed string) (Sample, error) {
	return Sample{}, errors.New("not implemented")
}
