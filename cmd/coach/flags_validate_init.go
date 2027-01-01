package main

import (
	"flag"
	"fmt"
	"os"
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

// parseCommandFlags reads --init with its own rules, and every other invocation as before.
func parseCommandFlags(args []string, stdout, stderr *os.File) (codesignalFlags, int, bool) {
	if initRequested(args) {
		return parseInitFlags(args, stdout, stderr)
	}
	return parseCodesignalFlags(args, stdout, stderr)
}

// parseInitFlags registers every scan flag too, so that one given with --init is named in its refusal.
func parseInitFlags(args []string, stdout, stderr *os.File) (codesignalFlags, int, bool) {
	flags := flag.NewFlagSet("codesignal", flag.ContinueOnError)
	flags.SetOutput(stderr)
	holders := registerCodesignalFlags(flags)
	asked := flags.Bool("init", false, "propose a policy from the repository's Go imports")
	if handled, code := handleCodesignalHelp(args, flags, false, stdout, stderr); handled {
		return codesignalFlags{}, code, false
	}
	if err := flags.Parse(args); err != nil {
		return codesignalFlags{}, 2, false
	}
	setFlags := map[string]bool{}
	flags.Visit(func(f *flag.Flag) { setFlags[f.Name] = true })
	parsed := codesignalFlagsFromHolders(holders, setFlags)
	parsed.init, parsed.args = true, args
	message := validateInitFlags(parsed, setFlags, flags.Args(), holders.output.count)
	if !*asked {
		message = "--init=false does not run a scan. Leave --init out to scan"
	}
	if message != "" {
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
