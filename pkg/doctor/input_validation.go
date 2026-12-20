package doctor

import "fmt"

// validateInput refuses an Input the run cannot honor, because a report that silently left out a custom rule,
// ignored Paths or skipped the caller's ignore settings would read as a clean result for work that never ran.
func validateInput(in Input) error {
	switch {
	case in.FS == nil:
		return fmt.Errorf("%w: FS is nil", ErrInvalidInput)
	case len(in.Rules) > 0:
		return fmt.Errorf("%w: custom rules are not supported yet", ErrInvalidInput)
	case len(in.Paths) > 0:
		return fmt.Errorf("%w: scoped runs (Paths) are not supported yet", ErrInvalidInput)
	case ignoreRequested(in.Ignore):
		return fmt.Errorf("%w: ignore settings are not supported yet", ErrInvalidInput)
	}
	return validateLimits(in.Limits)
}

func ignoreRequested(ignore IgnoreInput) bool {
	return ignore.Disable || ignore.Matcher != nil || len(ignore.InfoExclude) > 0 || len(ignore.GlobalExcludes) > 0
}
