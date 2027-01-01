// Package deadline ends the wait for work when its context does.
package deadline

import "context"

// Within returns what work returns, or ctx's error and no result once ctx ends. Work that is still running then is
// left behind, so call it only in a process that exits soon after.
func Within[T any](ctx context.Context, work func() (T, error)) (T, error) {
	type outcome struct {
		value T
		err   error
	}
	var none T
	if err := ctx.Err(); err != nil {
		return none, err
	}
	done := make(chan outcome, 1)
	go func() {
		value, err := work()
		done <- outcome{value, err}
	}()
	select {
	case <-ctx.Done():
		return none, ctx.Err()
	case got := <-done:
		if err := ctx.Err(); err != nil {
			return none, err
		}
		return got.value, got.err
	}
}
