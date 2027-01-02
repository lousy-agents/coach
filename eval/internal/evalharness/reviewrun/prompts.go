package reviewrun

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

// Prompts are the study's published prompts, by file name without the ending. Nothing is added to them but what their
// README says goes into the marked places.
type Prompts map[string]string

const (
	authorPrompt  = "author"
	noRulesPrompt = "author-without-rules"
	listPrompt    = "findings-list"
)

// notForRuns are the files of a prompts directory that no run of a block uses.
var notForRuns = []string{"README", "label-findings"}

// LoadPrompts reads the prompts of a study, such as docs/evaluation/review-study/prompts. A run refuses to start
// without the ones that its arms need.
func LoadPrompts(dir string) (Prompts, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.md"))
	if err == nil && len(files) == 0 {
		err = fmt.Errorf("%s holds no prompts", dir)
	}
	prompts := Prompts{}
	problems := []error{err}
	for _, file := range files {
		name := strings.TrimSuffix(filepath.Base(file), ".md")
		if slices.Contains(notForRuns, name) {
			continue
		}
		data, err := os.ReadFile(file)
		problems = append(problems, err)
		prompts[name] = string(data)
	}
	return prompts, errors.Join(problems...)
}

// promptsOf names the prompts that the arms use.
func promptsOf(arms []string, noRules bool) []string {
	names := map[string]bool{}
	for _, arm := range arms {
		for name := arm; name != ""; name = steps[name].parent {
			for _, process := range steps[name].processes {
				names[promptFor(process.prompt, noRules)] = true
				names[listPrompt] = names[listPrompt] || process.role == "review" || process.role == "review_and_act"
			}
		}
	}
	maps.DeleteFunc(names, func(_ string, used bool) bool { return !used })
	return slices.Sorted(maps.Keys(names))
}

func promptFor(name string, noRules bool) string {
	if name == authorPrompt && noRules {
		return noRulesPrompt
	}
	return name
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
	text := strings.ReplaceAll(p[promptFor(name, task.NoRules)], "{{findings_list}}", strings.TrimSpace(p[listPrompt]))
	var lines []string
	for _, finding := range findings {
		lines = append(lines, finding.Text)
	}
	return strings.NewReplacer(
		"{{request}}", task.Request, "{{visible_test}}", task.VisibleTest,
		"{{steps}}", itoa(steps), "{{findings_path}}", findingsFile, "{{findings}}", strings.Join(lines, "\n"),
	).Replace(text)
}
