# coach

Coach reports structural risk in Go and TypeScript code before a person reads the diff. You, or your coding agent, run it on your own machine. It calls no model, contacts no GitHub, writes nothing to your repository during a scan, and sends no telemetry. The same input gives the same report.

This repository also has [`noshow`](#noshow-find-the-agent-instructions-that-never-load), a Go library that finds the `CLAUDE.md`, `AGENTS.md`, and Copilot instructions that your coding agent never loads.

Each Coach finding gives its rule, severity, file and line, the evidence, why it matters, and a recommendation. Within a release, a finding keeps its identity when lines move or its severity changes, so you can tell which findings are new. Commit a layer policy, and Coach also reports the file and line where code breaks the layers you declare.

Coach is for Go and TypeScript developers, and for the coding agents that work for them, who review changes locally. Coach is experimental and stays on the 0.x line. It is not a merge gate, a CI check, a security assurance, or a hosted service. Findings are advisory. A completed scan exits `0` even when it finds signals. An empty report means that no rule matched. It does not mean that the code is clean.

## Install

Coach needs `git` 2.43 or later on your `PATH`.

```sh
npm install -g @lousy-agents/coach
```

This way of installing needs Node 24 or later, and `coach` needs Node each time it runs. A [TypeScript project scan](#typescript-projects) needs Node 24 or 26. Check the install with `coach --version`.

To give everyone on a project the same version, add Coach to its dev dependencies and commit the lockfile. Then run it as `npx @lousy-agents/coach`, or as `coach` in a `package.json` script:

```sh
npm install -D @lousy-agents/coach
```

To try Coach without installing it, run this from the root of a Git repository:

```sh
npx @lousy-agents/coach codesignal --baseline --top 10
```

**Do not use `npx` in a repository that you do not trust.** `npx`, and a `package.json` script, run files from the repository's `node_modules` before Coach starts: a committed copy of Coach, or a file there named `node` or `sh`. Coach cannot prevent this. In such a repository, install Coach outside it (`npm install -g @lousy-agents/coach`, or an archive) and run `coach`.

Use the full name. The npm package named only `coach` is an unrelated project.

### Install without Node

With [mise](https://mise.jdx.dev/), name a tag from the [releases page](https://github.com/lousy-agents/coach/releases). This changes your global mise config:

```sh
mise use -g github:lousy-agents/coach@v0.19.0
```

With Go 1.26.7 or later:

```sh
go install github.com/lousy-agents/coach/cmd/coach@latest
```

You can also download a [signed archive](./docs/cli-codesignal.md#signed-archive-without-mise).

[Install](./docs/cli-codesignal.md#install) in the CLI contract covers `PATH` for mise and Go, company npm mirrors, and what to do when an install fails.

## First run

From the root of a Git repository, run:

```sh
coach codesignal --baseline --top 10
```

If you run Coach through npx or as a dev dependency, write `npx @lousy-agents/coach` in place of `coach`, here and in the commands below.

A coding agent that runs a scan adds `--no-interactive --format json --fail-on-incomplete-coverage`, and reads the JSON fields that [For coding agents](./docs/cli-codesignal.md#for-coding-agents) lists.

Coach scans the Go and TypeScript files at `HEAD` (`.go`, `.ts`, `.tsx`, `.mts`, and `.cts`) and prints the ten highest-ranked findings. Each finding shows its rule, severity, path, subject (the function or symbol, when there is one), line, evidence, why it matters, and a recommendation. The header counts the files analyzed and the signals found. Files that are not Go or TypeScript, such as `go.mod` or `.json` files, count as `unsupported`. A line says how many signals `--top` withheld.

If no rule matches, the report says `No active CodeSignal findings.` That message means no rule matched the committed code. It does not mean the code is clean. [What you should see](./docs/cli-codesignal.md#what-you-should-see) describes the full output.

The default `--scope production` leaves out test files. These files are test files:

- A Go file named `*_test.go`.
- A TypeScript file named `*.test.ts`, `*.test.tsx`, `*.spec.ts`, `*.spec.tsx`, `*.cy.ts`, or `*.cy.tsx` (Cypress), or the `.mts` and `.cts` forms of those names.
- A TypeScript file under a `__tests__/` or `__mocks__/` directory.
- A TypeScript file that a pattern in the policy's [`typescript_test_patterns`](./docs/cli-codesignal.md#the-typescript_test_patterns-key) names.

The tsconfig does not change which files are test files. Without a matching policy pattern, a `test/`, `tests/` or `e2e/` directory, a `*.e2e.ts` or `*.stories.tsx` file, and a declaration file such as `.d.ts` are not test files.

The default scope also leaves out vendored files: a Go file under a `vendor/` directory, and a TypeScript file under a `node_modules/` directory.

Coach still analyzes a TypeScript file that no tsconfig selects, and labels it `source_scope: unknown`. Only a file that a tsconfig selects is `production`. To analyze every tracked Go and TypeScript file, add `--scope all`.

## Check your layers

For a Go or TypeScript repository, Coach can propose a policy from the imports your committed code has today. A *policy* is a file that lists your *layers* and the imports between them that are not allowed. A *layer* is a named group of directories. Getting a proposal needs no terminal and writes nothing:

```text
coach codesignal --init
```

The proposal does not know your intent, so a person reads it and decides. In Go, where your imports already run one way, the proposed rules are often imports that the Go compiler already rejects; the report says how many are rejected in every build of your code. To adopt the proposal:

```text
coach codesignal --init --output .lousy-agents/coach.json
git add .lousy-agents/coach.json && git commit -m "Add Coach policy"
coach codesignal --baseline
```

Coach never proposes a *required layer*, the layer every route handler must call through to reach the database (the `required_layer` key). A TypeScript policy needs Node 24 or 26 and a supported TypeScript installed in the project, and the first proposal for a TypeScript project downloads Coach's own copy of that TypeScript with npm. A TypeScript proposal needs a Coach version after v0.19.0. Where something is missing, `--init` names the one next step.

A policy at `.lousy-agents/coach.json` declares your layers and the rules between them. This policy is for a Go service whose HTTP handlers must reach the database through `internal/usecases`:

```json
{
	"schema_version": "1",
	"roots": ["."],
	"layers": [
		{"name": "httpapi", "prefixes": ["internal/httpapi"]},
		{"name": "usecases", "prefixes": ["internal/usecases"]},
		{"name": "store", "prefixes": ["internal/store"]}
	],
	"forbidden_imports": [{"from": "httpapi", "to": "store"}],
	"required_layer": "usecases"
}
```

The two rules catch different problems:

- `forbidden_imports` reports code in one layer that imports code in another layer.
- `required_layer` reports a route handler that reaches the database without a call through that layer. It catches a handler that calls `database/sql` directly, which imports no forbidden layer.

For a Go project, the `required_layer` check needs `go` on `PATH`, and the packages under the roots must compile. After a build error, Coach does not evaluate the check and names the cause.

The report can also print notes that do not make coverage incomplete:

- A count of project files outside every layer, such as `cmd/` or a shared module. Coach does not check their imports against `forbidden_imports`.
- A `project_call_unresolved_framework_registration` diagnostic for each `http.HandleFunc` or `http.Handle` call. Coach still searches those handlers, because it starts from every function with a handler signature.

To add a policy:

1. Start from `coach codesignal --init`, or write `.lousy-agents/coach.json` by hand. `--suggest-project-config` writes only `roots`, and it needs a person at a terminal.
2. Commit the file. Until you commit it, a scan reads it from disk and warns that it is not committed.
3. Run `coach codesignal --baseline`.

[Write the policy file](./docs/cli-codesignal.md#write-the-policy-file) lists every key and its rules, and shows a policy for a Go workspace with several modules.

## TypeScript projects

A TypeScript project scan needs TypeScript 7.0.2 or TypeScript 7.1.2, exactly, and Node 24 or 26. Coach runs its own copy of TypeScript, not the one in your project: the first scan downloads it into Coach's cache with your npm (8.14.0 or later). To see what your machine and project are missing, run `coach codesignal --baseline --check-project --project-language typescript`.

The check reports the Node version it found and the compiler check, and it changes nothing in your repository. When it cannot resolve either version, it names the gap, for example `compiler: fail (typescript_compiler_missing) expected_version=7.1.2`. The two versions read a few settings differently. See [What differs between 7.0.2 and 7.1.2](./docs/cli-codesignal.md#what-differs-between-typescript-702-and-712).

If the TypeScript project is in a subdirectory such as `web/`, run the check with a policy that sets `"language": "typescript"` and `"roots": ["web"]`. Without a policy, the check reports `policy: fail (policy_missing)` and leaves `project_shape` as `not_checked`.

A committed policy for another language, such as Go, turns off the scan's note that the TypeScript project was not analyzed. Run the check to see the TypeScript status. [TypeScript project readiness](./docs/cli-codesignal.md#typescript-project-readiness) describes every result.

## Review work before you commit

`--worktree` reviews the changes that you have not committed yet: edited, staged, and new files. Coach reads them from disk and compares them with your last commit. Run it from the repository root before each commit, or after each turn of a coding agent:

```sh
coach codesignal --worktree
```

A finding that your last commit does not have is `lifecycle: introduced`. A finding that the commit already has is `existing`. `--worktree` covers uncommitted work only. To review committed changes in a pull request, use `--base`.

### Review a branch before you open a pull request

`--base` compares your branch with another branch. Commit your work, then run it from the repository root:

```sh
coach codesignal --base main
```

Each finding has a lifecycle. `introduced` means the branch added it. `existing` means the other branch already has it. `resolved` means the branch fixed it. `unknown` means Coach could not decide, so do not treat the branch as clean. The `active_signals` count includes `resolved` findings. To judge a branch, read `introduced_signals` and `unknown_signals` in the JSON report (`--format json`). A branch that fixes findings and adds none has `introduced_signals: 0`, `unknown_signals: 0`, and `resolved_signals` above 0.

### Run the review when your coding agent finishes

A hook script runs the review each time your coding agent finishes a turn. When the review is not clean, or it finds new findings, the hook asks the agent for one more turn. The agent then addresses each finding or explains why not. The findings are advice, not a gate. Coach has not yet measured how often its findings are right, so a reasoned "why not" is a valid answer.

The hook needs Coach v0.15.0 or later, the first release whose script checks TypeScript as described below. Releases before v0.14.0 have no `### The check` section, so the extraction command below writes an empty script.

1. Save the script as `scripts/coach-self-review.sh`. Copy the `sh` block under [The check](./docs/cli-codesignal.md#the-check), or extract it from the CLI contract of your release. Replace `<version>` with the tag of your release: `v` and the version that `coach --version` prints, such as `v0.18.0`:

	```sh
	mkdir -p scripts && curl -fsSL https://raw.githubusercontent.com/lousy-agents/coach/<version>/docs/cli-codesignal.md | awk '/^### The check$/{f=1} f&&/^```sh$/{p=1;next} p&&/^```$/{exit} p' > scripts/coach-self-review.sh && head -n 1 scripts/coach-self-review.sh | grep -qx '#!/bin/sh' || echo 'coach self-review: extraction failed; check <version>' >&2
	```

	A failed download or a release without the section leaves the file empty or wrong, and the command says so. Fix the version and run it again before you commit the script.

	Without network access, run the same `awk` program on a local copy of `docs/cli-codesignal.md`.

2. Commit the script and your policy. While the policy on disk differs from the committed policy, the hook reports the review as not clean.
3. Add the hook for your agent. The table names the file, and the snippets below give its content.
4. Make sure the hook's shell finds `coach`. That shell reads no startup file such as `~/.bashrc`, so start the hook command with an `export PATH=` line that fits your install. The quotes are escaped because the command sits inside a JSON string.
	- With mise: `export PATH=\"$HOME/.local/share/mise/shims:$PATH\";`.
	- With Coach as a dev dependency, name the project's `node_modules/.bin`, last, so that no dependency can replace `git`. For Claude Code: `export PATH=\"$PATH:${CLAUDE_PROJECT_DIR}/node_modules/.bin\";`. For Codex: `export PATH=\"$PATH:$(git rev-parse --show-toplevel)/node_modules/.bin\";`. For Copilot: `export PATH=\"$PATH:$PWD/node_modules/.bin\";`.
	- Otherwise, name each directory, for example `export PATH=\"/opt/coach/bin:/usr/local/go/bin:$PATH\";`. To find the one for Coach, run `dirname "$(command -v coach)"`. If it prints `.`, `coach` is not on your `PATH`, so do not use that value.

	After any npm install, the hook's shell also has to find `node`. If it does not, add the directory that `dirname "$(command -v node)"` prints. A directory written this way is specific to one machine, so tell your team to change it. Do not paste the value of your own `$PATH` into the file, because the file is committed.
5. For a Go policy that sets `required_layer`, make sure the hook's shell also finds `go`. When mise installs `go`, the shims directory covers it. Otherwise, add the directory that holds `go` to the same `export PATH=` line.
6. Test the hook. [Test the hook by hand](./docs/cli-codesignal.md#test-the-hook-by-hand) shows a clean run and a run that blocks.

The script takes one argument that says how the agent reads the reason: `exit2` for Claude Code and Codex, and `json` for Copilot.

| Agent | Event | Config file | How the reason is reported |
| --- | --- | --- | --- |
| Claude Code | `Stop` | `.claude/settings.json` | exit `2`, reason on stderr (`exit2`) |
| OpenAI Codex | `Stop` | `.codex/hooks.json` | exit `2`, reason on stderr (`exit2`) |
| GitHub Copilot (CLI and cloud agent) | `agentStop` | `.github/hooks/coach-self-review.json` | `{"decision":"block","reason":...}` on stdout (`json`) |

Each snippet checks that the script exists and is not empty. When it is missing or empty, the snippet exits `1`. Claude Code and Copilot document exit `1` as non-blocking. The Codex documentation names only exit `0` and `2` for `Stop`. The Claude Code wiring has run in Claude Code. The Codex and Copilot wiring follows their documentation and has not run in those agents.

**Claude Code**, in `.claude/settings.json`:

```json
{
	"hooks": {
		"Stop": [
			{
				"hooks": [
					{
						"type": "command",
						"command": "f=\"${CLAUDE_PROJECT_DIR}/scripts/coach-self-review.sh\"; if [ -s \"$f\" ]; then sh \"$f\" exit2; else echo \"coach self-review: $f not found or empty\" >&2; exit 1; fi"
					}
				]
			}
		]
	}
}
```

**OpenAI Codex**, in `.codex/hooks.json`. Review and trust the hook with `/hooks` before it runs:

```json
{
	"hooks": {
		"Stop": [
			{
				"hooks": [
					{
						"type": "command",
						"command": "f=\"$(git rev-parse --show-toplevel 2>/dev/null)/scripts/coach-self-review.sh\"; if [ -s \"$f\" ]; then sh \"$f\" exit2; else echo \"coach self-review: $f not found or empty\" >&2; exit 1; fi",
						"timeout": 600
					}
				]
			}
		]
	}
}
```

**GitHub Copilot**, in `.github/hooks/coach-self-review.json`:

```json
{
	"version": 1,
	"hooks": {
		"agentStop": [
			{
				"type": "command",
				"bash": "f=scripts/coach-self-review.sh; if [ -s \"$f\" ]; then sh \"$f\" json; else echo \"coach self-review: $f not found or empty\" >&2; exit 1; fi",
				"cwd": ".",
				"timeoutSec": 600
			}
		]
	}
}
```

The Copilot cloud agent runs on GitHub's infrastructure. It reads this file from the default branch, it needs `coach` installed in its environment, for example in its setup steps, and the extra turn counts against the job's timeout. The cloud agent [pushes its changes to its pull request](https://docs.github.com/en/copilot/how-tos/use-copilot-agents/cloud-agent/use-cloud-agent-on-github), so this hook may find little uncommitted work. Review that pull request with `coach codesignal --base <default branch>`. This README does not cover Copilot hooks in Visual Studio Code.

#### What the hook checks

The script runs `coach codesignal --worktree --no-interactive --fail-on-incomplete-coverage --format json`. It calls the review clean when all of these conditions hold:

- Coach ran and exited `0`. Exit `1`, `2`, or `127` means the review did not run.
- Coach read every in-scope file. Exit `3` means part of the project or the working tree went unread. Express and Fastify route handlers that the layer-bypass search could not enter are the exception. Coach reports them but does not fail on them, so it exits `0` and marks the report with `project_provenance.head.coverage.bypass_strict_exempt`. The hook script in releases after v0.18.0 reads that mark and calls the review not clean.
- The project policy on disk is the committed policy, so `scope.policy.matches_head` is not `false`. An agent therefore cannot loosen `.lousy-agents/coach.json` and have its work reviewed against the loosened policy. With no policy, this condition always holds.
- Coach analyzed at least one changed file, or every changed TypeScript file it left out is a test file (`test_only`) or, from v0.16.0, a file under `node_modules` (`vendored`). Otherwise, the hook says that no changed TypeScript file was analyzed, names the reason, and points to `coach codesignal --worktree --scope all`.

When the review is not clean, the hook states the cause first. It then lists up to 10 new findings, highest-ranked first, and says how many it left out. Each finding has its rule, severity, `path:line`, the function it concerns when the finding names one, the evidence, and the recommendation. The paths and evidence come from the repository's files, and the hook tells the agent to treat them as data, not instructions. Without `jq` on `PATH`, the hook gives only the number of new findings and asks the agent to run `coach codesignal --worktree`.

The hook does not flag a policy change or a code change that the agent commits. Review committed changes in the pull request with `--base`.

Since v0.15.0, `--fail-on-incomplete-coverage` judges only the working tree. An agent's edit that repairs a file that is broken at `HEAD` is therefore not blocked for that file.

#### Repositories with Go and TypeScript

The hook reads only `.lousy-agents/coach.json`, and a policy names one language. Pick the language that the hook checks. To scan the other language, write a second policy and pass it with `--project-config <second policy>`. For a TypeScript hook, set `"language": "typescript"` in `.lousy-agents/coach.json`. The `language` key needs Coach v0.14.0 or later. The scan then needs the versions in [TypeScript projects](#typescript-projects). When it cannot find them, the scan exits `2`, and the hook reports that the review did not run. See [The `language` key](./docs/cli-codesignal.md#the-language-key).

[Agent self-review hook](./docs/cli-codesignal.md#agent-self-review-hook) in the CLI contract explains each flag of the script, the full exit-code handling, and how to test the hook by hand.

## noshow: find the agent instructions that never load

You write rules for your coding agent in files such as `CLAUDE.md`, `AGENTS.md`, and `.github/copilot-instructions.md`. Then a file moves, an `@` import has a typo, or a path pattern is written in a way that your agent cannot read. The agent works without those instructions, and nothing tells you.

`noshow` is a Go library that finds these no-shows. It checks the links in instruction files for Claude Code, GitHub Copilot, and OpenAI Codex. For Claude Code, it also checks `@` imports, how the path patterns of rules are written, and `@` mentions in commands and skills. For Copilot, it also checks how `applyTo` is written.

`noshow` needs no configuration, no `git`, and no network, and it only reads the folder that you give it. You do not need the `coach` CLI.

For example, this `CLAUDE.md` names two files that do not exist:

```markdown
# Web shop

@docs/style.md

See [the deployment guide](docs/deploy.md) before a release.
```

The program below prints this report for it:

```text
"CLAUDE.md" line 3: noshow/malformed-claude-import "docs/style.md" (blocking: true)
This @import names a file that does not exist in the repository, so Claude Code loads nothing for it.

"CLAUDE.md" line 5: noshow/broken-reference "docs/deploy.md" (blocking: false)
This link names a path that does not exist in the repository, so an agent that follows it finds nothing.

complete: true
```

To try it on your own repository, you need Go 1.26.7 or later.

1. Create a module and add the library:

	```sh
	mkdir noshow-check && cd noshow-check
	go mod init noshow-check
	go get github.com/lousy-agents/coach/pkg/noshow@latest
	```

	Coach v0.16.0 and earlier releases do not have `noshow`. If `go get` says that the module "does not contain package", run only the `go get` command again, with `@main` in place of `@latest`.

2. Save this program as `main.go`:

	```go
	package main

	import (
		"context"
		"fmt"
		"log"
		"os"
		"time"

		"github.com/lousy-agents/coach/pkg/noshow"
		"github.com/lousy-agents/coach/pkg/noshow/osfs"
	)

	func main() {
		if len(os.Args) != 2 {
			log.Fatal("usage: noshow-check <repository>")
		}
		repository, err := osfs.Open(os.Args[1])
		if err != nil {
			log.Fatal(err)
		}
		defer repository.Close()

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		report, err := noshow.Run(ctx, noshow.Input{FS: repository, ParallelReads: true})
		if err != nil {
			log.Fatal(err)
		}

		for _, f := range report.Findings {
			line := 0 // A finding about a whole file has no line.
			if f.Range != nil {
				line = f.Range.StartLine
			}
			fmt.Printf("%q line %d: %s %q (blocking: %t)\n%s\n\n", f.Path, line, f.RuleID, f.Subject.Text, f.Blocking, f.Problem)
		}
		fmt.Println("complete:", report.Complete)
	}
	```

3. Run it on your repository:

	```sh
	go run . /path/to/your/repository
	```

`blocking: true` marks a finding that is meant to fail a build or stop an agent. Your program decides what to do with it. Each finding also has a `Remediation` that says how to fix it.

If the program prints only `complete: true`, `noshow` found nothing to fix. `complete: false` means that `noshow` could not check everything, so the report can miss problems. `report.Notices` says why. `noshow` does not report a well-written path pattern that matches no file in your repository. `noshow` checks whether instructions can load, not whether an agent follows them.

`noshow` is new and pre-1.0, so a release can change its API. To go further:

- [Package documentation](./pkg/noshow/doc.go): every check, how to read a report, and how to add a check of your own.
- [Claude Code hook example](./pkg/noshow/example_hook_test.go): tell Claude when an edit leaves a blocking problem.
- [Rule pages](./docs/noshow/rules/): what each rule checks, why it matters, and how to fix what it finds.

## Learn more

- [Documentation index](./docs/README.md): every guide, reference, and design document, grouped by what you want to do.
- [Find what you need](./docs/cli-codesignal.md#find-what-you-need): each task, mapped to the section of the CLI contract that covers it.
- [CLI contract](./docs/cli-codesignal.md): every flag, report ranking and narrowing, exit codes, JSON schema, diff mode (`--base`), and rule IDs.
- [For coding agents](./docs/cli-codesignal.md#for-coding-agents): the flags for an unattended run and the JSON fields that say whether a review is complete.
- [Project policy](./docs/cli-codesignal.md#project-policy): declare layers and forbidden imports, and what Coach reports when a policy is missing or invalid.
- [TypeScript setup](./docs/cli-codesignal.md#typescript-project-readiness): readiness checks, `--prepare-compiler`, and unattended runs.
- [Product requirements](./docs/product/prd.md).
- [Local quickstart](./docs/pilot-local-quickstart.md): run the optional Docker lab end to end.
- [Local platform lab](./docs/development/local-platform.md): an optional Docker stack that adds agent judgments. It is not the default install.
- Libraries: [Go packages](./pkg/README.md), starting with [`pkg/semantics`](./pkg/semantics/README.md), and the Node.js bindings [`@lousy-agents/coach-semantics`](./js/semantics/README.md). You do not need them to run `coach`.
