package reviewlabels

import "io"

// Exit codes of `coach-eval review-matcher-errors`.
const (
	CommandOK    = 0
	CommandInput = 2
)

// Command is `coach-eval review-matcher-errors`.
func Command(args []string, stdout, stderr io.Writer) int { return -1 }
