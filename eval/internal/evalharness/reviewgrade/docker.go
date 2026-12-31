package reviewgrade

import (
	"context"
	"errors"
	"time"
)

// Docker is a sandbox that runs each command in a new container of an image, without a network.
type Docker struct {
	Image string
	// Limit is how long one command may take; zero means DefaultLimit.
	Limit time.Duration
}

// DefaultLimit is how long one test command may take. The hidden tests take seconds, so one that outlasts this hangs.
const DefaultLimit = 5 * time.Minute

func (d Docker) Run(ctx context.Context, dir, command string) (Outcome, error) {
	return Outcome{}, errors.New("not implemented")
}
