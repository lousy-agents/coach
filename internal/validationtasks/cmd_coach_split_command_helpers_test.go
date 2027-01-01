package validationtasks

import (
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const coachPackage = "github.com/lousy-agents/coach/cmd/coach"

// flagValues returns the value of every `-name=value` argument of command. Of a ginkgo command it returns the values
// of the CLI's own flag, which drops go test's `ginkgo.` prefix and takes one dash or two.
func flagValues(command, name string) []string {
	var values []string
	if cli, _, ok := ginkgoCommand(command); ok {
		cliName := strings.TrimPrefix(name, "ginkgo.")
		for _, arg := range cli {
			flagName, value, hasValue := strings.Cut(strings.TrimLeft(arg, "-"), "=")
			if strings.HasPrefix(arg, "-") && hasValue && flagName == cliName {
				values = append(values, value)
			}
		}
		return values
	}
	for _, word := range strings.Fields(command) {
		if value, found := strings.CutPrefix(word, "-"+name+"="); found {
			values = append(values, value)
		}
	}
	return values
}

// runPatterns returns every test name pattern command hands the test binary: go test's -run, in any spelling, or of
// a ginkgo command the -test.run it passes after `--`, which is where the CLI lets a run name one.
func runPatterns(command string) []string {
	words := strings.Fields(command)
	if _, passthrough, ok := ginkgoCommand(command); ok {
		words = passthrough
	}
	var patterns []string
	for i, word := range words {
		name, value, hasValue := strings.Cut(strings.TrimLeft(word, "-"), "=")
		if !strings.HasPrefix(word, "-") || strings.TrimPrefix(name, "test.") != "run" {
			continue
		}
		if !hasValue && i+1 < len(words) {
			value = words[i+1]
		}
		patterns = append(patterns, value)
	}
	return patterns
}

// failsOnEmpty reports whether command fails when it selects no spec: go test's -ginkgo.fail-on-empty, or the
// ginkgo CLI's own flag.
func failsOnEmpty(command string) bool {
	if cli, _, ok := ginkgoCommand(command); ok {
		return slices.ContainsFunc(cli, func(arg string) bool {
			return strings.HasPrefix(arg, "-") && strings.TrimLeft(arg, "-") == "fail-on-empty"
		})
	}
	return slices.Contains(strings.Fields(command), "-ginkgo.fail-on-empty")
}

// packageArguments returns the arguments of command that name packages, as go test reads them: those that start
// with ./.
func packageArguments(command string) []string {
	var packages []string
	for _, word := range strings.Fields(command) {
		if strings.HasPrefix(word, "./") {
			packages = append(packages, word)
		}
	}
	return packages
}

// goList returns the import paths the go tool names for the arguments, from the repository root.
func goList(arguments ...string) []string {
	GinkgoHelper()
	command := exec.Command("go", append([]string{"list"}, arguments...)...)
	command.Dir = filepath.Join("..", "..")
	output, err := command.Output()
	Expect(err).NotTo(HaveOccurred(), "go list %v", arguments)
	return strings.Fields(string(output))
}

func policyCommand(miseToml string) string {
	GinkgoHelper()
	commands := taskRunCommands(miseToml, "test-policy")
	Expect(commands).To(HaveLen(1), "test-policy is one go test command")
	return commands[0]
}

// restHalves are the tasks test-rest depends on, in the order restCommands returns their commands: every package
// but cmd/coach, then cmd/coach's specs outside the policy files.
var restHalves = []string{"test-rest-packages", "test-rest-coach"}

func restCommands(miseToml string) []string {
	GinkgoHelper()
	var commands []string
	for _, half := range restHalves {
		run := taskRunCommands(miseToml, half)
		Expect(run).To(HaveLen(1), "%s is one go test command", half)
		commands = append(commands, run[0])
	}
	return commands
}
