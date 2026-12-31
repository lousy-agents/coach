package reviewgrade

import "io"

// Exit codes of `coach-eval review-check` and `coach-eval review-grade`.
const (
	CommandOK     = 0
	CommandFailed = 1
	CommandInput  = 2
)

// CheckCommand is `coach-eval review-check`.
func CheckCommand(args []string, stdout, stderr io.Writer) int { return -1 }

// GradeCommand is `coach-eval review-grade`.
func GradeCommand(args []string, stdout, stderr io.Writer) int { return -1 }
