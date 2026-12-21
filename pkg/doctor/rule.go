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
	// ApplyTo records, in path order, one entry for each agent path whose frontmatter gives applyTo a string or a list
	// of strings, with its values decoded. No rule evaluates them yet. The values are repository data, cut to
	// documented lengths, and the whole list is bounded by Limits.MaxApplyToBytes (docs/doctor/spec.md,
	// "Frontmatter").
	ApplyTo []ApplyToFact `json:"apply_to"`
	// Edges lists the Claude @imports the run followed, in the order it followed them: the import roots, Claude
	// Code's memory files and the AGENTS.md files it reads by default, in path order, then each hop's imported files. It holds at most Limits.MaxEdges entries
	// (docs/doctor/spec.md, "Imports").
	Edges []Edge `json:"edges"`
}

// ApplyToFact is the applyTo value of the agent file at Path. A link that leads to the same file gives it an entry of
// its own.
type ApplyToFact struct {
	Path string `json:"path"`
	// Values holds the strings in order, one for a string value and one per item for a list, each decoded, with each
	// invalid UTF-8 byte replaced with U+FFFD, and cut to 1,024 bytes, which its Truncated marks.
	Values []RepositoryText `json:"values"`
	// ValuesLeftOut counts the values after the 100th, which the report leaves out.
	ValuesLeftOut int `json:"values_left_out"`
	// LeftOut is true when the entry would take apply_to past Limits.MaxApplyToBytes: Values is then empty, and the
	// run is incomplete.
	LeftOut bool `json:"left_out"`
}
