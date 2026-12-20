package doctor

import "fmt"

func validateLimits(limits Limits) error {
	if limits.MaxDepth < 0 || limits.MaxEntries < 0 || limits.MaxFileBytes < 0 || limits.MaxEdges < 0 {
		return fmt.Errorf("%w: a limit is negative", ErrInvalidInput)
	}
	return nil
}

// appliedLimits replaces each zero field with its default, so a report states the same limits whether the caller
// left a field zero or spelled the default out (DR-3).
func appliedLimits(limits, defaults Limits) Limits {
	return Limits{
		MaxDepth:     orDefault(limits.MaxDepth, defaults.MaxDepth),
		MaxEntries:   orDefault(limits.MaxEntries, defaults.MaxEntries),
		MaxFileBytes: orDefault(limits.MaxFileBytes, defaults.MaxFileBytes),
		MaxEdges:     orDefault(limits.MaxEdges, defaults.MaxEdges),
	}
}

func orDefault[T int | int64](value, fallback T) T {
	if value == 0 {
		return fallback
	}
	return value
}
