package studyreport

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewanalysis"
)

//go:embed page.html
var pageTemplate []byte

// text is what a person wrote for the page. The numbers come from the other two files.
type text struct {
	Headline string   `json:"headline"`
	Answer   []string `json:"answer"`
	Scope    []string `json:"scope"`
	Scan     []string `json:"scan"`
	Method   []string `json:"method"`
	Limits   []string `json:"limits"`
	Rerun    []string `json:"rerun"`
	Commands []string `json:"commands"`
	// Misses says why coach missed a problem that one of its rules is for. The names are like "go-06 p2".
	Misses map[string]string `json:"misses,omitempty"`
}

type pageContent struct {
	Analysis *json.RawMessage          `json:"analysis"`
	Scan     *json.RawMessage          `json:"scan"`
	Text     *text                     `json:"text"`
	BugKinds map[string]map[string]int `json:"bug_kinds"`
	Needs    *needs                    `json:"needs"`
}

// RunPage prints the study's report as one HTML page. Without an analysis it shows only what coach finds by itself.
func RunPage(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("review-report", flag.ContinueOnError)
	flags.SetOutput(stderr)
	analysisPath := flags.String("analysis", "", "output of review-analysis")
	scanPath := flags.String("scan", "", "output of review-scan")
	textPath := flags.String("text", "", "JSON with the page's words")
	needsPath := flags.String("needs", "", "finding-needs.json, what it takes to find each problem")
	if flags.Parse(args) != nil {
		return inputInvalid
	}
	page, err := renderPage(*analysisPath, *scanPath, *textPath, *needsPath)
	if err == nil {
		_, err = stdout.Write(page)
	}
	if err != nil {
		fmt.Fprintf(stderr, "coach-eval review-report: %v\n", err)
		return inputInvalid
	}
	return 0
}

func renderPage(analysisPath, scanPath, textPath, needsPath string) ([]byte, error) {
	if textPath == "" {
		return nil, errors.New("--text is required")
	}
	if analysisPath == "" && scanPath == "" {
		return nil, errors.New("--analysis or --scan is required")
	}
	analysis, analysisErr := readAnalysis(analysisPath)
	scan, scanErr := optional[json.RawMessage](scanPath)
	words, wordsErr := optional[text](textPath)
	if err := errors.Join(analysisErr, scanErr, wordsErr); err != nil {
		return nil, err
	}
	if err := words.check(scan != nil); err != nil {
		return nil, fmt.Errorf("%s: %w", textPath, err)
	}
	if scan != nil {
		if err := checkScan(*scan); err != nil {
			return nil, fmt.Errorf("%s: %w", scanPath, err)
		}
	}
	labels, err := readNeeds(needsPath, scan)
	if err != nil {
		return nil, err
	}
	// Marshal escapes < and >, so nothing in the data can close the page's script element.
	data, err := json.Marshal(pageContent{Analysis: analysis, Scan: scan, Text: words, BugKinds: reviewanalysis.BugKinds, Needs: labels})
	if err != nil {
		return nil, err
	}
	page := pageTemplate
	if analysis == nil {
		page = bytes.Replace(page, []byte("<title>Coach and a blind AI review</title>"), []byte("<title>What Coach finds by itself</title>"), 1)
	}
	return bytes.Replace(page, []byte("/*DATA*/"), data, 1), nil
}

// checkScan refuses what the page could only show as an empty table.
func checkScan(data json.RawMessage) error {
	var scan struct {
		Languages map[string]struct {
			Tasks []struct {
				Task     string `json:"task"`
				Problems []any  `json:"problems"`
				Clean    struct {
					Flags []any `json:"flags"`
				} `json:"clean"`
			} `json:"tasks"`
		} `json:"languages"`
	}
	if err := json.Unmarshal(data, &scan); err != nil {
		return err
	}
	if len(scan.Languages) == 0 {
		return errors.New("this scan has no languages")
	}
	for name, language := range scan.Languages {
		if len(language.Tasks) == 0 {
			return fmt.Errorf("this scan has no tasks for %s", name)
		}
		for _, task := range language.Tasks {
			if task.Problems == nil || task.Clean.Flags == nil {
				return fmt.Errorf("this scan did not finish %s", task.Task)
			}
		}
	}
	return nil
}

// readAnalysis gives nil without a path, and refuses a pilot: its tasks only try the study out.
func readAnalysis(path string) (*json.RawMessage, error) {
	analysis, err := optional[json.RawMessage](path)
	if err != nil || analysis == nil {
		return nil, err
	}
	var shape struct {
		Phase string `json:"phase"`
	}
	if err := json.Unmarshal(*analysis, &shape); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if shape.Phase != "confirmatory" {
		return nil, fmt.Errorf("%s: this is a %s analysis, and a pilot has no results to show", path, shape.Phase)
	}
	return analysis, nil
}

func (t text) check(hasScan bool) error {
	var missing []error
	needed := map[string][]string{
		"answer": t.Answer, "scope": t.Scope, "method": t.Method, "limits": t.Limits, "rerun": t.Rerun, "commands": t.Commands,
	}
	if hasScan {
		needed["scan"] = t.Scan
	}
	for name, lines := range needed {
		if len(lines) == 0 {
			missing = append(missing, fmt.Errorf("%s is empty", name))
		}
	}
	if t.Headline == "" {
		missing = append(missing, errors.New("headline is empty"))
	}
	return errors.Join(missing...)
}
