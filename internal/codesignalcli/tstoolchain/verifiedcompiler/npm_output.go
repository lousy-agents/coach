package verifiedcompiler

import (
	"bytes"
	"regexp"
)

const keptOutputBytes = 16 << 10

// boundedOutput keeps the start of what npm prints.
type boundedOutput struct{ buffer bytes.Buffer }

func (o *boundedOutput) Write(p []byte) (int, error) {
	if room := keptOutputBytes - o.buffer.Len(); room > 0 {
		o.buffer.Write(p[:min(room, len(p))])
	}
	return len(p), nil
}

func (o *boundedOutput) String() string { return o.buffer.String() }

var npmErrorCode = regexp.MustCompile(`code (E[A-Z0-9_]+)`)

// code is npm's error code alone: the rest of its output can hold registry
// URLs with credentials in them.
func (o *boundedOutput) code(runErr error) string {
	if match := npmErrorCode.FindStringSubmatch(o.String()); match != nil {
		return match[1]
	}
	return runErr.Error()
}
