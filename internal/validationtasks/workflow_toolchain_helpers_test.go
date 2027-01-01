package validationtasks

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"go.yaml.in/yaml/v4"
)

type parsedWorkflow struct {
	On   yaml.Node                    `yaml:"on"`
	Env  map[string]string            `yaml:"env"`
	Jobs map[string]parsedWorkflowJob `yaml:"jobs"`
}

type workflowTriggers struct {
	PullRequest *workflowPullRequestTrigger `yaml:"pull_request"`
}

type workflowPullRequestTrigger struct {
	Paths []string `yaml:"paths"`
}

type workflowCallInput struct {
	Required bool   `yaml:"required"`
	Type     string `yaml:"type"`
}

type workflowCallTrigger struct {
	WorkflowCall *struct {
		Inputs map[string]workflowCallInput `yaml:"inputs"`
	} `yaml:"workflow_call"`
}

type parsedWorkflowJob struct {
	Env             map[string]string    `yaml:"env"`
	Steps           []parsedWorkflowStep `yaml:"steps"`
	Uses            string               `yaml:"uses"`
	Needs           yaml.Node            `yaml:"needs"`
	If              string               `yaml:"if"`
	RunsOn          string               `yaml:"runs-on"`
	TimeoutMinutes  int                  `yaml:"timeout-minutes"`
	Permissions     map[string]string    `yaml:"permissions"`
	Outputs         map[string]string    `yaml:"outputs"`
	Environment     any                  `yaml:"environment"`
	Strategy        parsedWorkflowMatrix `yaml:"strategy"`
	With            map[string]string    `yaml:"with"`
	ContinueOnError any                  `yaml:"continue-on-error"`
}

type parsedWorkflowMatrix struct {
	Matrix struct {
		Include []map[string]string `yaml:"include"`
	} `yaml:"matrix"`
}

type parsedWorkflowStep struct {
	ID               string            `yaml:"id"`
	Name             string            `yaml:"name"`
	Env              map[string]string `yaml:"env"`
	Uses             string            `yaml:"uses"`
	Run              string            `yaml:"run"`
	Shell            string            `yaml:"shell"`
	WorkingDirectory string            `yaml:"working-directory"`
	If               string            `yaml:"if"`
	ContinueOnError  any               `yaml:"continue-on-error"`
	With             map[string]any    `yaml:"with"`
}

type workflowDocument struct {
	name   string
	parsed parsedWorkflow
}

func unmarshalWorkflow(raw []byte) (parsedWorkflow, error) {
	var parsed parsedWorkflow
	if err := yaml.Unmarshal(raw, &parsed); err != nil {
		return parsedWorkflow{}, err
	}
	return parsed, nil
}

func decodeWorkflowTriggers(onNode yaml.Node) (workflowTriggers, error) {
	if onNode.Kind != yaml.MappingNode {
		return workflowTriggers{}, nil
	}
	var triggers workflowTriggers
	if err := onNode.Decode(&triggers); err != nil {
		return workflowTriggers{}, err
	}
	return triggers, nil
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
		parsed, err := unmarshalWorkflow(raw)
		if err != nil {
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
