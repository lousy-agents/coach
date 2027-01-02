package main

import (
	"flag"

	"github.com/lousy-agents/coach/internal/codesignalcli/policyref"
)

var codesignalUsage = "usage: coach codesignal (--base <ref> | --baseline) [--format text|json] [--scope production|all] [--min-severity " + severityFloorsUsage() + "] [--top N] [--build-target <package>] [--project-config <path>] [--project-language go|typescript] [--no-interactive] [--fail-on-incomplete-coverage] [--worktree]\n   or: coach codesignal --worktree [--format text|json] [--scope production|all] [--min-severity " + severityFloorsUsage() + "] [--top N] [--build-target <package>] [--project-config <path>] [--project-language go|typescript] [--no-interactive] [--fail-on-incomplete-coverage]\n   or: coach codesignal --init [--format text|json] [--no-interactive] [--project-language go|typescript] [--output <path>]\n   or: coach codesignal --baseline --suggest-project-config [--output <path>]\n   or: coach codesignal --baseline --suggest-project-config --project-language typescript [--output <path>]\n   or: coach codesignal --baseline --check-project --project-language typescript [--project-config <path>] [--format text|json]\n   or: coach codesignal --baseline --prepare-compiler --project-language typescript [--project-config <path>]"

type codesignalFlags struct {
	base                     string
	baseline                 bool
	format                   string
	scope                    string
	buildTarget              string
	namedPolicy              policyref.Ref
	projectLanguage          string
	projectLanguageSet       bool
	languageUsed             *string
	minSeverity              string
	minSeveritySet           bool
	top                      string
	topSet                   bool
	suggestProjectConfig     bool
	output                   string
	outputSet                bool
	checkProject             bool
	prepareCompiler          bool
	noInteractive            bool
	failOnIncompleteCoverage bool
	worktree                 bool
	init                     bool

	args []string
}

type codesignalFlagHolders struct {
	base                     *string
	baseline                 *bool
	format                   *string
	scope                    *string
	buildTarget              *string
	projectConfig            *string
	projectLanguage          *string
	minSeverity              *string
	top                      *string
	suggestProjectConfig     *countingBoolFlag
	output                   *countingStringFlag
	checkProject             *countingBoolFlag
	prepareCompiler          *countingBoolFlag
	noInteractive            *bool
	failOnIncompleteCoverage *bool
	worktree                 *bool
	init                     *bool
}

func registerCodesignalFlags(flags *flag.FlagSet) codesignalFlagHolders {
	h := codesignalFlagHolders{
		base:                     flags.String("base", "", "git ref to diff against (mutually exclusive with --baseline)"),
		baseline:                 flags.Bool("baseline", false, "scan every tracked file at HEAD instead of diffing against --base"),
		format:                   flags.String("format", "text", "output format: text or json"),
		scope:                    flags.String("scope", "production", "source scope: production or all"),
		buildTarget:              flags.String("build-target", "", "Go package pattern used to determine production reachability"),
		projectConfig:            flags.String("project-config", "", "repository-relative path to a project-analysis config; the file must exist on disk and its content is read from disk; scope.policy says whether it matches HEAD's copy; enables opt-in cross-module project facts"),
		projectLanguage:          flags.String("project-language", "go", "project-analysis language: go or typescript"),
		minSeverity:              flags.String("min-severity", "", "render only signals at or above this severity ("+severityFloorsHelp()+") and report how many were withheld; summary and coverage still describe the full analysis, and the exit status is unchanged"),
		top:                      flags.String("top", "", "render only the first N signals in report order (a positive integer, applied after --min-severity; the order puts lifecycle group first, then severity) and report how many were withheld; summary and coverage still describe the full analysis, and the exit status is unchanged"),
		suggestProjectConfig:     &countingBoolFlag{},
		output:                   &countingStringFlag{},
		checkProject:             &countingBoolFlag{},
		prepareCompiler:          &countingBoolFlag{},
		noInteractive:            flags.Bool("no-interactive", false, "treat this invocation as non-interactive even if a controlling terminal is attached: a scan's interactive compiler-setup and guided-policy-authoring offers are skipped in favor of the plain message-only remediation a piped invocation gets, and --suggest-project-config (Go or TypeScript) and --prepare-compiler refuse with exit 2, writing no policy and opening no prompt (also honored via a non-empty CI environment variable)"),
		failOnIncompleteCoverage: flags.Bool("fail-on-incomplete-coverage", false, "exit 3 when required project coverage (model or bypass) is incomplete on the side being judged (the head of a --base diff, the working tree under --worktree, the revision under --baseline), or when no project policy was read because the policy HEAD selects is absent on disk; the report is still written to stdout; under --worktree it is also incomplete when part of the working tree could not be read; an incomplete base is reported and does not change the exit status"),
		worktree:                 flags.Bool("worktree", false, "analyze uncommitted supported files from the working tree on top of the analyzed revision; with no --base or --baseline it compares the working tree with HEAD"),
		init:                     flags.Bool("init", false, "propose an architecture policy from the repository's Go or TypeScript imports and print it; writes nothing without --output"),
	}
	flags.Var(h.suggestProjectConfig, "suggest-project-config", "generate a project config from Go module/workspace discovery at HEAD (requires --baseline and a person at a terminal: refused with exit 2, writing nothing, when stdin is not a terminal, under --no-interactive, or with CI set). Go: writes a roots-only config to .lousy-agents/coach.json, which later scans read, and prints it on stdout; refuses if the file exists; does not prompt. With --project-language typescript: runs an interactive guided-authoring session and writes only after you type approve")
	flags.Var(h.output, "output", "write the --suggest-project-config candidate or the --init proposal to this repository-relative path (create-only). Without it, --suggest-project-config writes .lousy-agents/coach.json and --init writes nothing; with it, the Go suggestion omits the stdout candidate")
	flags.Var(h.checkProject, "check-project", "report a read-only TypeScript project-readiness result for the selected revision (requires --baseline and --project-language typescript)")
	flags.Var(h.prepareCompiler, "prepare-compiler", "run the interactive, consented mise TypeScript compiler-setup session for the selected revision, prompting before any installation (requires --baseline and --project-language typescript)")
	return h
}

func codesignalFlagsFromHolders(h codesignalFlagHolders, setFlags map[string]bool) codesignalFlags {
	return codesignalFlags{
		base:                     *h.base,
		baseline:                 *h.baseline,
		format:                   *h.format,
		scope:                    *h.scope,
		buildTarget:              *h.buildTarget,
		namedPolicy:              namedPolicyFlag(*h.projectConfig, setFlags["project-config"]),
		projectLanguage:          *h.projectLanguage,
		projectLanguageSet:       setFlags["project-language"],
		minSeverity:              *h.minSeverity,
		minSeveritySet:           setFlags["min-severity"],
		top:                      *h.top,
		topSet:                   setFlags["top"],
		suggestProjectConfig:     h.suggestProjectConfig.value,
		output:                   h.output.value,
		outputSet:                setFlags["output"],
		checkProject:             h.checkProject.value,
		prepareCompiler:          h.prepareCompiler.value,
		noInteractive:            *h.noInteractive,
		failOnIncompleteCoverage: *h.failOnIncompleteCoverage,
		worktree:                 *h.worktree,
	}
}

// namedPolicyFlag is the policy --project-config names, and the zero policy
// when the flag was not passed. It is the one place a policy becomes a named
// one: a flag passed with an empty value still names a policy, an empty one.
func namedPolicyFlag(value string, set bool) policyref.Ref {
	if !set {
		return policyref.Ref{}
	}
	return policyref.Named(value)
}

func (f codesignalFlags) languageFlag() projectLanguageFlag {
	return projectLanguageFlag{value: f.projectLanguage, given: f.projectLanguageSet}
}

// withLanguageUsed is the flags with the language the scan ran in, where it ran a project analysis: advice that depends
// on the language must describe that language, which the policy may have chosen, not the flag's default.
func (f codesignalFlags) withLanguageUsed() codesignalFlags {
	if f.languageUsed != nil && *f.languageUsed != "" {
		f.projectLanguage = *f.languageUsed
	}
	return f
}
