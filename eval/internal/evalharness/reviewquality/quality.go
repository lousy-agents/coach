package reviewquality

import (
	"context"
	"strings"
)

// HighCognitive is the cognitive complexity above which a function is counted as complex. Public tools use the same
// limit by default, and so does Coach.
const HighCognitive = 15

// Quality adds up the functions that a change added or edited.
type Quality struct {
	Functions        int `json:"functions"`
	Cognitive        int `json:"cognitive"`
	HighestCognitive int `json:"highest_cognitive"`
	Above15          int `json:"above_15"`
	Cyclomatic       int `json:"cyclomatic"`
	Lines            int `json:"lines"`
}

// Change measures the functions of the end tree that the start tree does not have with the same path, name and text.
// Several functions of a file can share a name, or have none.
func Change(ctx context.Context, language, start, end string, tools TypeScriptTools) (Quality, error) {
	before, err := functions(ctx, language, start, tools)
	if err != nil {
		return Quality{}, err
	}
	after, err := functions(ctx, language, end, tools)
	if err != nil {
		return Quality{}, err
	}
	type version struct{ path, name, text string }
	known := map[version]int{}
	for _, f := range before {
		known[version{f.Path, f.Name, f.Text}]++
	}
	var total Quality
	for _, f := range after {
		if same := (version{f.Path, f.Name, f.Text}); known[same] > 0 {
			known[same]--
			continue
		}
		total.add(f)
	}
	return total, nil
}

func (q *Quality) add(f function) {
	q.Functions++
	q.Cognitive += f.Cognitive
	q.HighestCognitive = max(q.HighestCognitive, f.Cognitive)
	if f.Cognitive > HighCognitive {
		q.Above15++
	}
	q.Cyclomatic += f.Cyclomatic
	q.Lines += strings.Count(f.Text, "\n") + 1
}

func functions(ctx context.Context, language, root string, tools TypeScriptTools) ([]function, error) {
	if language == "go" {
		return goFunctions(root)
	}
	return tools.functions(ctx, root)
}
