package validationtasks

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"go.yaml.in/yaml/v4"
)

type parsedWorkflow struct {
	On   workflowTriggers             `yaml:"on"`
	Jobs map[string]parsedWorkflowJob `yaml:"jobs"`
}

type workflowTriggers struct {
	PullRequest *workflowPullRequestTrigger `yaml:"pull_request"`
}

type workflowPullRequestTrigger struct {
	Paths []string `yaml:"paths"`
}

type parsedWorkflowJob struct {
	Steps []parsedWorkflowStep `yaml:"steps"`
}

type parsedWorkflowStep struct {
	Uses string         `yaml:"uses"`
	With map[string]any `yaml:"with"`
}

type workflowDocument struct {
	name   string
	parsed parsedWorkflow
}

func readWorkflowDocuments(workflowsDir string) ([]workflowDocument, error) {
	entries, err := os.ReadDir(workflowsDir)
	if err != nil {
		return nil, err
	}
	var docs []workflowDocument
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		ext := filepath.Ext(entry.Name())
		if ext != ".yml" && ext != ".yaml" {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(workflowsDir, entry.Name()))
		if err != nil {
			return nil, err
		}
		var parsed parsedWorkflow
		if err := yaml.Unmarshal(raw, &parsed); err != nil {
			return nil, err
		}
		docs = append(docs, workflowDocument{name: entry.Name(), parsed: parsed})
	}
	sort.Slice(docs, func(i, j int) bool { return docs[i].name < docs[j].name })
	return docs, nil
}

func forbiddenSetupActions(doc workflowDocument) []string {
	var hits []string
	for jobName, job := range doc.parsed.Jobs {
		for _, step := range job.Steps {
			if strings.Contains(step.Uses, "actions/setup-go") || strings.Contains(step.Uses, "actions/setup-node") {
				hits = append(hits, doc.name+" ("+jobName+"): "+step.Uses)
			}
		}
	}
	return hits
}

func findWorkflow(docs []workflowDocument, name string) (workflowDocument, bool) {
	for _, doc := range docs {
		if doc.name == name {
			return doc, true
		}
	}
	return workflowDocument{}, false
}
