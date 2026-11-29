package projectmodel

import "strings"

// goToolchainMissingMarker is what go/packages reports when the go command cannot be started; it names go, so a
// missing gcc for cgo does not match.
const goToolchainMissingMarker = `exec: "go": executable file not found`

// loadFailureMessage is the message of a root whose Go sources could not be loaded. A missing go command says so and
// names the remedy, as the raw exec error names neither the toolchain nor what to do; any other failure keeps go's own
// words, which already say what is wrong.
func loadFailureMessage(err error, tempDir string) string {
	message := stripTempDir(err.Error(), tempDir)
	if strings.Contains(message, goToolchainMissingMarker) {
		return "the Go toolchain was not found on PATH: install Go or add its bin directory to PATH, then re-run (" + message + ")"
	}
	return message
}
