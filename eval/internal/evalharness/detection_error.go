package evalharness

import "fmt"

// Exit codes of `coach-eval detection` (design section 10).
const (
	DetectionOK       = 0
	DetectionMismatch = 1
	DetectionUnusable = 2
	DetectionCoach    = 3
)

// detectionError is a failure that ends the run with the exit code it carries.
type detectionError struct {
	code    int
	message string
}

func (e detectionError) Error() string { return e.message }

func unusable(format string, args ...any) error {
	return detectionError{DetectionUnusable, fmt.Sprintf(format, args...)}
}

func coachFailed(format string, args ...any) error {
	return detectionError{DetectionCoach, fmt.Sprintf(format, args...)}
}

// detectionExitCode is the exit code an error ends the run with: 2 for one that is not a detectionError, since the input could not be used.
func detectionExitCode(err error) int {
	if failure, ok := err.(detectionError); ok {
		return failure.code
	}
	return DetectionUnusable
}
