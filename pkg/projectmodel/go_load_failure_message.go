package projectmodel

import (
	"regexp"
	"strings"
)

// goToolchainMissingMarker is what go/packages reports when the go command cannot be started; it names go, so a
// missing gcc for cgo does not match.
const goToolchainMissingMarker = `exec: "go": executable file not found`

// goModNeedsNewerGo matches go's own refusal to build a module that requires a newer Go than the one running, with
// the required version and, when go says it, the running one.
var goModNeedsNewerGo = regexp.MustCompile(`go\.mod requires go >= ([0-9][^ )]*)(?: \(running go ([^;)]+))?`)

// loadFailureMessage is the message of a root whose Go sources could not be loaded. A missing go command, or a go.mod
// that needs a newer Go than the one on PATH, says what was found and what to do, as go's own text names no remedy and
// Coach never lets go download a toolchain; any other failure keeps go's own words, which already say what is wrong.
// go's own words stay in every message, and a trailing newline of its stderr does not.
func loadFailureMessage(err error, tempDir string) string {
	message := strings.TrimSpace(stripTempDir(err.Error(), tempDir))
	if strings.Contains(message, goToolchainMissingMarker) {
		return "the Go toolchain was not found on PATH: install Go or add its bin directory to PATH, then re-run (" + message + ")"
	}
	if found := goModNeedsNewerGo.FindStringSubmatch(message); found != nil {
		return "go.mod requires Go " + found[1] + " or later but the Go toolchain on PATH is " + runningGoClause(found[2]) +
			": install Go " + found[1] + " or later or put it first on PATH, then re-run; Coach does not download a toolchain (" + message + ")"
	}
	return message
}

func runningGoClause(version string) string {
	if version == "" {
		return "older"
	}
	return version
}
