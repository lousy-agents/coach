package validationtasks

import (
	"slices"
	"strconv"
	"strings"
)

// ginkgoCommand splits a single `go tool ginkgo` command line into the ginkgo
// CLI's own arguments and the arguments it passes to every test binary after
// `--`. acceptance-ci-env runs `go tool ginkgo` with the words after a leading
// `ginkgo`, so `./cmd/acceptance-ci-env ginkgo` is read the same way. A command
// that carries a shell metacharacter is not one command line, so it is not
// read as one.
func ginkgoCommand(command string) (cli, passthrough []string, ok bool) {
	if strings.ContainsAny(command, shellMeta) {
		return nil, nil, false
	}
	words := strings.Fields(command)
	for i := 0; i+1 < len(words); i++ {
		var rest []string
		switch {
		case i+2 < len(words) && words[i] == "go" && words[i+1] == "tool" && words[i+2] == "ginkgo":
			rest = words[i+3:]
		case words[i] == distroCommandWord && words[i+1] == "ginkgo":
			rest = words[i+2:]
		default:
			continue
		}
		if end := slices.Index(rest, "--"); end >= 0 {
			return rest[:end], rest[end+1:], true
		}
		return rest, nil, true
	}
	return nil, nil, false
}

// ginkgoTimeoutMinutes returns the minutes of the suite timeout a `go tool
// ginkgo` command sets. The ginkgo CLI starts every test binary with
// --test.timeout=0 (ginkgo/internal/run.go), so go test's -timeout does not
// bound the run, and only the CLI's --timeout does. A flag after `--` reaches
// the binary after that default and can replace either limit, so a command
// that passes -ginkgo.timeout names no timeout. A -test.timeout passed once,
// with the CLI's own value, bounds what runs outside the suite, the plain Test
// functions, as go test did; any other -test.timeout names none. So does a
// command that spells the CLI flag more than once.
func ginkgoTimeoutMinutes(command string) (int, bool) {
	cli, passthrough, ok := ginkgoCommand(command)
	if !ok {
		return 0, false
	}
	var testTimeouts []string
	for i, arg := range passthrough {
		name, value, hasValue := strings.Cut(strings.TrimLeft(arg, "-"), "=")
		switch name {
		case "ginkgo.timeout":
			return 0, false
		case "test.timeout":
			if !hasValue && i+1 < len(passthrough) {
				value = passthrough[i+1]
			}
			testTimeouts = append(testTimeouts, value)
		}
	}
	var values []string
	for i, arg := range cli {
		name, value, hasValue := strings.Cut(strings.TrimLeft(arg, "-"), "=")
		if !strings.HasPrefix(arg, "-") || name != "timeout" {
			continue
		}
		if !hasValue && i+1 < len(cli) {
			value = cli[i+1]
		}
		values = append(values, value)
	}
	if len(values) != 1 || len(testTimeouts) > 1 || (len(testTimeouts) == 1 && testTimeouts[0] != values[0]) {
		return 0, false
	}
	match := minutesWord.FindStringSubmatch(values[0])
	if match == nil {
		return 0, false
	}
	minutes, err := strconv.Atoi(match[1])
	return minutes, err == nil
}

// ginkgoFlagValues returns the values of every --name=value the ginkgo CLI
// itself receives.
func ginkgoFlagValues(command, name string) []string {
	cli, _, _ := ginkgoCommand(command)
	var values []string
	for _, arg := range cli {
		if value, found := strings.CutPrefix(arg, "--"+name+"="); found {
			values = append(values, value)
		}
	}
	return values
}
