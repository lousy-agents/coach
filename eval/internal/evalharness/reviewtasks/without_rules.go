package reviewtasks

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

const (
	rulesFile = "docs/engineering-rules.md"
	// rulesPointer is the sentence of every task's CLAUDE.md that sends the agent to the rules.
	rulesPointer = "Read [" + rulesFile + "](" + rulesFile + ") before you change code. "
)

// WithoutRules is the same task in a project that has not written its rules down. Coach's own settings stay, because
// its hook needs them.
func (t Task) WithoutRules() Task {
	t.NoRules = true
	return t
}

func dropRules(dir string) error {
	if err := os.Remove(filepath.Join(dir, filepath.FromSlash(rulesFile))); err != nil {
		return err
	}
	path := filepath.Join(dir, "CLAUDE.md")
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	text := strings.Replace(string(data), rulesPointer, "", 1)
	if strings.Contains(text, filepath.Base(rulesFile)) || len(text) == len(data) {
		return errors.New("CLAUDE.md does not point to the rules in the usual sentence")
	}
	return os.WriteFile(path, []byte(text), 0o644)
}
