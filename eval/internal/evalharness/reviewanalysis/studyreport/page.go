package studyreport

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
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
}

type pageContent struct {
	Analysis *json.RawMessage `json:"analysis"`
	Scan     *json.RawMessage `json:"scan"`
	Text     *text            `json:"text"`
}

// RunPage prints the study's report as one HTML page. Without an analysis it shows only what coach finds by itself.
func RunPage(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("review-report", flag.ContinueOnError)
	flags.SetOutput(stderr)
	analysisPath := flags.String("analysis", "", "output of review-analysis")
	scanPath := flags.String("scan", "", "output of review-scan")
	textPath := flags.String("text", "", "JSON with the page's words")
	if flags.Parse(args) != nil {
		return inputInvalid
	}
	page, err := renderPage(*analysisPath, *scanPath, *textPath)
	if err == nil {
		_, err = stdout.Write(page)
	}
	if err != nil {
		fmt.Fprintf(stderr, "coach-eval review-report: %v\n", err)
		return inputInvalid
	}
	return 0
}

func renderPage(analysisPath, scanPath, textPath string) ([]byte, error) {
	if textPath == "" {
		return nil, errors.New("--text is required")
	}
	if analysisPath == "" && scanPath == "" {
		return nil, errors.New("--analysis or --scan is required")
	}
	analysis, analysisErr := optional[json.RawMessage](analysisPath)
	scan, scanErr := optional[json.RawMessage](scanPath)
	words, wordsErr := optional[text](textPath)
	if err := errors.Join(analysisErr, scanErr, wordsErr); err != nil {
		return nil, err
	}
	if err := words.check(); err != nil {
		return nil, fmt.Errorf("%s: %w", textPath, err)
	}
	// Marshal escapes < and >, so nothing in the data can close the page's script element.
	data, err := json.Marshal(pageContent{Analysis: analysis, Scan: scan, Text: words})
	if err != nil {
		return nil, err
	}
	return bytes.Replace(pageTemplate, []byte("/*DATA*/"), data, 1), nil
}

func (t text) check() error {
	var missing []error
	for name, lines := range map[string][]string{
		"answer": t.Answer, "scope": t.Scope, "method": t.Method, "limits": t.Limits, "rerun": t.Rerun, "commands": t.Commands,
	} {
		if len(lines) == 0 {
			missing = append(missing, fmt.Errorf("%s is empty", name))
		}
	}
	if t.Headline == "" {
		missing = append(missing, errors.New("headline is empty"))
	}
	return errors.Join(missing...)
}
