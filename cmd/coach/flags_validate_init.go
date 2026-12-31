package main

import (
	"flag"
	"fmt"
	"io"
	"slices"
	"strings"
)

// initRequested is whether args ask for --init. The flag is registered only then, which keeps it out of --help while
// it proposes policies for Go only.
func initRequested(args []string) bool {
	return slices.ContainsFunc(args, func(arg string) bool {
		name, _, _ := strings.Cut(strings.TrimPrefix(strings.TrimPrefix(arg, "-"), "-"), "=")
		return strings.HasPrefix(arg, "-") && name == "init"
	})
}

func registerInitFlag(flags *flag.FlagSet, h *codesignalFlagHolders, args []string) {
	if initRequested(args) {
		h.init = flags.Bool("init", false, "propose a policy from the repository's Go imports")
	}
}

func finishInitFlagParse(parsed codesignalFlags, setFlags map[string]bool, positional []string, outputCount int, stderr io.Writer) (codesignalFlags, int, bool) {
	if message := validateInitFlags(parsed, setFlags, positional, outputCount); message != "" {
		fmt.Fprintln(stderr, initDiagnosticPrefix+message)
		return codesignalFlags{}, 2, false
	}
	return parsed, 0, true
}

const initUnattendedCommand = "coach codesignal --init --no-interactive --format json"

var flagsAllowedWithInit = map[string]bool{"init": true, "format": true, "no-interactive": true, "project-language": true, "output": true}

// validateInitFlags is why the invocation cannot run, or "".
func validateInitFlags(f codesignalFlags, setFlags map[string]bool, positional []string, outputCount int) string {
	if name, disallowed := firstDisallowedFlag(setFlags, flagsAllowedWithInit); disallowed {
		return "--" + name + " cannot be used with --init. Run: " + initUnattendedCommand
	}
	switch {
	case len(positional) > 0:
		return "--init does not accept positional arguments"
	case f.format != "text" && f.format != "json":
		return "--init takes --format text or json"
	case f.projectLanguage != "go" && f.projectLanguage != "typescript":
		return "--init takes --project-language go or typescript"
	case outputCount > 1:
		return "--init takes --output once"
	case setFlags["output"] && f.output == "":
		return "--init takes a file name after --output"
	}
	return ""
}
