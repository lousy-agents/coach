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
	// AgentFiles lists the admitted files a built-in check applies to, in UTF-8 byte order.
	AgentFiles []string `json:"agent_files"`
	// FileCount is how many files the walk admitted, links to files included.
	FileCount int `json:"file_count"`
	// Files lists every file the walk admitted, in UTF-8 byte order, when Input.ListFiles is set, and is nil
	// otherwise. It is empty, not nil, when the caller asked and the walk admitted none, so its JSON reads [] then and
	// is left out only when it was not asked for.
	Files []string `json:"files,omitzero"`
}
