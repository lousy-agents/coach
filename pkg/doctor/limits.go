package doctor

import "fmt"

// defaultLimits are the TypeScript doctor's defaults (zpratt/lousy-agents packages/core: repository-walk.ts,
// file-limits.ts, instruction-import-expand.ts).
var defaultLimits = Limits{MaxDepth: 10, MaxEntries: 200_000, MaxFileBytes: 1_048_576, MaxEdges: 256}

func validateLimits(limits Limits) error {
	if limits.MaxDepth < 0 || limits.MaxEntries < 0 || limits.MaxFileBytes < 0 || limits.MaxEdges < 0 {
		return fmt.Errorf("%w: a limit is negative", ErrInvalidInput)
	}
	return nil
}

// appliedLimits replaces each zero field with its default, so a report states the same limits whether the caller
// left a field zero or spelled the default out (DR-3).
func appliedLimits(limits Limits) Limits {
	return Limits{
		MaxDepth:     orDefault(limits.MaxDepth, defaultLimits.MaxDepth),
		MaxEntries:   orDefault(limits.MaxEntries, defaultLimits.MaxEntries),
		MaxFileBytes: orDefault(limits.MaxFileBytes, defaultLimits.MaxFileBytes),
		MaxEdges:     orDefault(limits.MaxEdges, defaultLimits.MaxEdges),
	}
}

func orDefault[T int | int64](value, fallback T) T {
	if value == 0 {
		return fallback
	}
	return value
}
