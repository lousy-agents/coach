package reviewlabels

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/lousy-agents/coach/eval/internal/evalgrade/findingmatch"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewgrade"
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
	// Records are all records that could be drawn from, which are the ones that the errors are about.
	Records []string `json:"records"`
}

type Drawn struct {
	ID       string `json:"id"`
	Record   string `json:"record"`
	Position int    `json:"position"`
}

// candidate is a finding that could be drawn. order is its place in the draw, which the seed decides.
type candidate struct {
	record   reviewrecords.Record
	position int
	finding  findingmatch.Finding
	order    string
}

// Draw takes up to 50 findings, evenly from the arms, out of the records of tasks that have planted problems. The seed
// decides which, whatever the order of the records.
func Draw(ctx context.Context, records []reviewrecords.Record, tasks []reviewtasks.Task, seed string) (Sample, error) {
	byArm := map[string][]candidate{}
	key := SampleKey{SchemaVersion: "1", Seed: seed, Findings: []Drawn{}, Records: []string{}}
	for _, record := range records {
		arm, single := arms[record.Step]
		if !single {
			continue
		}
		i := slices.IndexFunc(tasks, func(task reviewtasks.Task) bool { return task.ID == record.Task.ID })
		if i < 0 {
			return Sample{}, fmt.Errorf("record %s is of task %s, which is not given", record.Name(), record.Task.ID)
		}
		if tasks[i].HasProblems {
			byArm[arm] = append(byArm[arm], candidatesOf(record, seed)...)
			key.Records = append(key.Records, record.Name())
		}
	}
	drawn := evenly(byArm)
	slices.Sort(key.Records)
	sample := Sample{Items: [][]string{}}
	pages := newPages(tasks)
	defer pages.close()
	for i, chosen := range drawn {
		id := fmt.Sprintf("f%02d", i+1)
		item, err := pages.item(ctx, id, chosen)
		if err != nil {
			return Sample{}, fmt.Errorf("finding %d of %s: %w", chosen.position, chosen.record.Name(), err)
		}
		if i%batchSize == 0 {
			sample.Items = append(sample.Items, nil)
		}
		sample.Items[i/batchSize] = append(sample.Items[i/batchSize], item)
		key.Findings = append(key.Findings, Drawn{ID: id, Record: chosen.record.Name(), Position: chosen.position})
	}
	encoded, err := json.Marshal(key)
	sample.Key = encoded
	return sample, err
}

func candidatesOf(record reviewrecords.Record, seed string) []candidate {
	written, _ := record.Findings.Value()
	candidates := []candidate{}
	for i, finding := range reviewgrade.Reported(findingmatch.Rules{}, record) {
		if repeats(record, i) {
			continue
		}
		if finding.File == "" && i < len(written) {
			finding.Sentence = written[i].Text
		}
		order := fmt.Sprintf("%x", sha256.Sum256(fmt.Appendf(nil, "%s\n%s\n%d", seed, record.Name(), i+1)))
		candidates = append(candidates, candidate{record, i + 1, finding, order})
	}
	return candidates
}

// repeats says whether an earlier finding of the record has the same place and words, as when Coach runs twice. A
// repeated one is neither drawn nor counted, because it is no second chance to name a problem.
func repeats(record reviewrecords.Record, i int) bool {
	findings := reviewgrade.Reported(findingmatch.Rules{}, record)
	return i < len(findings) && findings[i].File != "" && slices.Contains(findings[:i], findings[i])
}

// evenly takes one finding of each arm in turn until the sample is full or none is left. It then mixes them, so that
// the order does not show the arms.
func evenly(byArm map[string][]candidate) []candidate {
	byOrder := func(a, b candidate) int { return cmp.Compare(a.order, b.order) }
	names := []string{}
	for arm, candidates := range byArm {
		names = append(names, arm)
		slices.SortFunc(candidates, byOrder)
	}
	slices.Sort(names)
	drawn := []candidate{}
	for turn, left := 0, true; left; turn++ {
		left = false
		for _, arm := range names {
			if turn < len(byArm[arm]) && len(drawn) < sampleSize {
				drawn = append(drawn, byArm[arm][turn])
				left = true
			}
		}
	}
	slices.SortFunc(drawn, byOrder)
	return drawn
}
