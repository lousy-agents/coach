package reviewrun

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

// Prompts are the study's published prompts, by file name without the ending. Nothing is added to them but what their
// README says goes into the marked places.
type Prompts map[string]string

var promptNames = []string{"author", "blind-review", "act", "coach-tool", "findings-list"}

// LoadPrompts reads docs/evaluation/review-study/prompts.
func LoadPrompts(dir string) (Prompts, error) {
	prompts := Prompts{}
	var problems []error
	for _, name := range promptNames {
		data, err := os.ReadFile(filepath.Join(dir, name+".md"))
		if err != nil {
			problems = append(problems, err)
		}
		prompts[name] = string(data)
	}
	return prompts, errors.Join(problems...)
}

// Hashes is the SHA-256 of each prompt file.
func (p Prompts) Hashes() map[string]string {
	hashes := map[string]string{}
	for name, text := range p {
		hashes[name] = reviewrecords.SHA256([]byte(text))
	}
	return hashes
}

// fill goes over the text once for the list and once for the rest, so that nothing inside a request or a finding is
// taken for a marked place.
func (p Prompts) fill(name string, steps int, task reviewtasks.Task, findings []reviewrecords.Finding) string {
	text := strings.ReplaceAll(p[name], "{{findings_list}}", strings.TrimSpace(p["findings-list"]))
	var lines []string
	for _, finding := range findings {
		lines = append(lines, finding.Text)
	}
	return strings.NewReplacer(
		"{{request}}", task.Request, "{{visible_test}}", task.VisibleTest,
		"{{steps}}", itoa(steps), "{{findings_path}}", findingsFile, "{{findings}}", strings.Join(lines, "\n"),
	).Replace(text)
}
