package doctor

import "fmt"

// requirement is one condition a spec value must meet, with the error that says so when it does not. Listing them
// keeps each validator a flat table rather than a ladder of branches.
type requirement struct {
	holds bool
	err   error
}

func require(holds bool, format string, args ...any) requirement {
	if holds {
		return requirement{holds: true}
	}
	return requirement{err: fmt.Errorf(format, args...)}
}

// firstUnmet returns the error of the first requirement that does not hold, or nil.
func firstUnmet(requirements ...requirement) error {
	for _, r := range requirements {
		if !r.holds {
			return r.err
		}
	}
	return nil
}

// eachUnmet checks every value with check and returns the first error, prefixed with the value's position.
func eachUnmet[T any](field string, values []T, check func(T) error) error {
	for i, value := range values {
		if err := check(value); err != nil {
			return fmt.Errorf("%s[%d]: %w", field, i, err)
		}
	}
	return nil
}

// duplicateIn returns the first value that appears twice in values.
func duplicateIn[T comparable](values []T) (T, bool) {
	seen := make(map[T]bool, len(values))
	for _, value := range values {
		if seen[value] {
			return value, true
		}
		seen[value] = true
	}
	var zero T
	return zero, false
}

// requireUnique fails, naming the value, when what names two entries the same.
func requireUnique[T any](what string, entries []T, key func(T) string) error {
	keys := make([]string, len(entries))
	for i, entry := range entries {
		keys[i] = key(entry)
	}
	if duplicate, found := duplicateIn(keys); found {
		return fmt.Errorf("duplicate %s %q", what, duplicate)
	}
	return nil
}

// firstError runs each step in order and returns the first error.
func firstError(steps ...func() error) error {
	for _, step := range steps {
		if err := step(); err != nil {
			return err
		}
	}
	return nil
}
