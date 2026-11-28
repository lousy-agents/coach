package validationtasks

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type workflowDocument struct {
	name string
	body string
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
		docs = append(docs, workflowDocument{name: entry.Name(), body: string(raw)})
	}
	sort.Slice(docs, func(i, j int) bool { return docs[i].name < docs[j].name })
	return docs, nil
}

func forbiddenSetupActionSteps(doc workflowDocument) []string {
	var hits []string
	for _, line := range strings.Split(doc.body, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			continue
		}
		if strings.Contains(trimmed, "actions/setup-go") || strings.Contains(trimmed, "actions/setup-node") {
			hits = append(hits, doc.name+": "+trimmed)
		}
	}
	return hits
}
