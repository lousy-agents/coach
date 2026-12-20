package doctor

import "context"

// Rule is a check a caller adds to a run.
type Rule interface {
	// ID returns "<namespace>/<name>". The "doctor/" namespace belongs to the built-in rules.
	ID() string
	Check(ctx context.Context, facts Facts) ([]Finding, error)
}

// Facts is what a run learned about the tree, which rules check.
type Facts struct {
	// Files lists the repo-relative paths the walk admitted.
	Files []string `json:"files"`
}
