package domain

// Severity says how bad a problem is.
type Severity string

const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
)

// Problem is something wrong with one invoice file. Line is 0 if the problem
// belongs to the file as a whole.
type Problem struct {
	Severity Severity
	File     string
	Line     int
	Rule     string
	Message  string
}

// Skipped is a file in the folder that was not checked.
type Skipped struct {
	File   string
	Reason string
}

// Findings are the results of checking one folder.
type Findings struct {
	Invoices int
	Problems []Problem
	Skipped  []Skipped
}

// Count returns the number of problems with the given severity.
func (f Findings) Count(severity Severity) int {
	count := 0
	for _, problem := range f.Problems {
		if problem.Severity == severity {
			count++
		}
	}
	return count
}
