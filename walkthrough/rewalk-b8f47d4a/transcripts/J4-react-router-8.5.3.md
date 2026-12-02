### Cell J4-react-router-8.5.3

- scaffold: `create-react-router-8.5.3-default` (committed as generated into a fresh git repo; the scaffold's own .gitignore applies)
- starting state: mise on PATH with the global pin `npm:typescript@7.0.2` already set, no `npm install`, no project policy; no terminal (`--no-interactive`, as in CI)
- PATH: `git, node, npm, npx, coach, mise` only; fresh empty HOME

**$ mise use -g npm:typescript@7.0.2**

```
[stderr] mise by @jdx – installing 1 tool
[stderr] mise ░░░░░░░░░░░░░░░░ 0/1 · 3.0s
[stderr]   npm:typescript@7.0.2  checking package  3.0s
[stderr] mise ✓ npm:typescript@7.0.2  5.0s
[stderr] mise ████████████████ 1/1 · installed 1 tool in 5.0s
mise ~/.config/mise/config.toml tools: npm:typescript@7.0.2
```
(exit status 0)

**$ coach codesignal --baseline --no-interactive**

```
Repository Baseline for revision 7f795ff40421e951602a557cfb2c6729513b802f (not a diff comparison)
tracked files discovered: 21, analyzed: 6, unsupported: 15, excluded: 0, unanalyzable: 0, active signals: 0, diagnostics: 0
No active CodeSignal findings.

Coverage:
  unsupported: 1 (no extension) files
  unsupported: 1 .css files
  unsupported: 1 .dockerignore files
  unsupported: 1 .gitignore files
  unsupported: 1 .ico files
  unsupported: 2 .json files
  unsupported: 6 .md files
  unsupported: 2 .svg files
[stderr] coach codesignal: this scan checked files one by one. It did not analyze the TypeScript project because no project policy was found. Next, in a terminal: coach codesignal --baseline --project-language typescript --suggest-project-config (it asks you to review and approve a policy), then commit .lousy-agents/coach.json
```
(exit status 0)

_Note: the user asks the tool for help if the output names no next step_

**$ coach codesignal --help**

```
usage: coach codesignal (--base <ref> | --baseline) [--format text|json] [--scope production|all] [--min-severity high|medium|advisory|low] [--top N] [--build-target <package>] [--project-config <path>] [--project-language go|typescript] [--no-interactive] [--fail-on-incomplete-coverage] [--worktree]
   or: coach codesignal --worktree [--format text|json] [--scope production|all] [--min-severity high|medium|advisory|low] [--top N] [--build-target <package>] [--project-config <path>] [--project-language go|typescript] [--no-interactive] [--fail-on-incomplete-coverage]
   or: coach codesignal --baseline --suggest-project-config [--output <path>]
   or: coach codesignal --baseline --suggest-project-config --project-language typescript [--output <path>]
   or: coach codesignal --baseline --check-project --project-language typescript [--project-config <path>] [--format text|json]
   or: coach codesignal --baseline --prepare-compiler --project-language typescript [--project-config <path>]
  -base string
    	git ref to diff against (mutually exclusive with --baseline)
  -baseline
    	scan every tracked file at HEAD instead of diffing against --base
  -build-target string
    	Go package pattern used to determine production reachability
  -check-project
    	report a read-only TypeScript project-readiness result for the selected revision (requires --baseline and --project-language typescript)
  -fail-on-incomplete-coverage
    	exit 3 when required project coverage (model or bypass) is incomplete on the side being judged (the head of a --base diff, the working tree under --worktree, the revision under --baseline), or when no project policy was read because the policy HEAD selects is absent on disk; the report is still written to stdout; under --worktree it is also incomplete when part of the working tree could not be read; an incomplete base is reported and does not change the exit status
  -format string
    	output format: text or json (default "text")
  -min-severity string
    	render only signals at or above this severity (high, medium, advisory, or low) and report how many were withheld; summary and coverage still describe the full analysis, and the exit status is unchanged
  -no-interactive
    	treat this invocation as non-interactive even if a controlling terminal is attached: a scan's interactive compiler-setup and guided-policy-authoring offers are skipped in favor of the plain message-only remediation a piped invocation gets, and --suggest-project-config/--prepare-compiler refuse instead of prompting (also honored via a non-empty CI environment variable)
  -output value
    	write the --suggest-project-config candidate only to this repository-relative path instead of .lousy-agents/coach.json (create-only; Go also omits the stdout candidate)
  -prepare-compiler
    	run the interactive, consented mise TypeScript compiler-setup session for the selected revision, prompting before any installation (requires --baseline and --project-language typescript)
  -project-config string
    	repository-relative path to a project-analysis config; the file must exist on disk and its content is read from disk; scope.policy says whether it matches HEAD's copy; enables opt-in cross-module project facts
  -project-language string
    	project-analysis language: go or typescript (default "go")
  -scope string
    	source scope: production or all (default "production")
  -suggest-project-config
    	generate a project-config candidate JSON from Go module/workspace discovery at HEAD (requires --baseline; human-reviewed candidate only, never auto-applied); combined with --project-language typescript, runs an interactive guided-authoring session over discovered TypeScript roots instead of emitting a Go candidate directly
  -top string
    	render only the first N signals in report order (a positive integer, applied after --min-severity; the order puts lifecycle group first, then severity) and report how many were withheld; summary and coverage still describe the full analysis, and the exit status is unchanged
  -worktree
    	analyze uncommitted supported files from the working tree on top of the analyzed revision; with no --base or --baseline it compares the working tree with HEAD
```
(exit status 0)

**$ coach codesignal --baseline --suggest-project-config --project-language typescript --no-interactive**

```
[stderr] coach codesignal: no terminal is available, so Coach will not ask for or write a policy here. Run this once in a terminal: coach codesignal --baseline --project-language typescript --suggest-project-config. Then commit .lousy-agents/coach.json and rerun here.
```
(exit status 2)
