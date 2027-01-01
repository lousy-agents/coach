# coach

Coach reports structural risk in Go and TypeScript code before a person reads the diff: functions that are hard to follow, hidden changes to inputs, and imports that break your layers. You, or your coding agent, run it in a Git repository on your own machine. Each finding names the file, says why it matters, and gives a recommendation.

A scan calls no AI model, sends no telemetry, and writes nothing to your repository. The same input gives the same report.

## Try it

You need Node 24 or later, and `git` 2.43 or later on your `PATH`. Run this from the root of a Git repository that has Go or TypeScript code:

```sh
npx @lousy-agents/coach codesignal --baseline --top 10
```

**Do not use `npx` in a repository that you do not trust.** `npx`, and a `package.json` script, run files from the repository's `node_modules` before Coach starts: a committed copy of Coach, or a file there named `node` or `sh`. Coach cannot prevent this. In such a repository, install Coach outside it (`npm install -g @lousy-agents/coach`, or an archive) and run `coach`.

Coach scans the committed files and prints the ten highest-ranked findings. This is one of them, from a small TypeScript file:

```text
rule_id: complexity.cognitive_complexity
severity: medium
path: orders.ts
subject: shippingCost
line: 1
lifecycle: baseline
changed: false
evidence: cognitive_complexity=27
why it matters: High cognitive complexity means the control flow takes more mental effort to follow: nested branches, mixed logical sequences, and jumps compound so reviewers and authors miss paths.
recommendation: Extract nested branches into named helpers, replace nested conditionals with early returns or lookup tables, and simplify boolean expressions so each function stays linearly readable.
```

Coach reads Go, TypeScript, and TSX files. It does not read JavaScript, and it leaves out test files unless you add `--scope all`. In a TypeScript repository, a note at the end can say that the TypeScript project was not analyzed. The findings above it still count.

Use the full package name. The npm package named only `coach` is an unrelated project.

## Install

There is a build for macOS and Linux on arm64 and x64, and for Windows on x64.

```sh
npm install -g @lousy-agents/coach
```

To give everyone on a project the same version, add Coach to its dev dependencies and commit the lockfile. Then run it as `npx @lousy-agents/coach`, or as `coach` in a `package.json` script:

```sh
npm install -D @lousy-agents/coach
```

No package of Coach runs a script at install. [Install](https://github.com/lousy-agents/coach/blob/main/docs/cli-codesignal.md#install) also covers the ways that need no Node.

## Review your changes

Run these from the root of the repository. The first command reviews the work that you have not committed yet. The second reviews your branch against `main`. If you did not install Coach globally, write `npx @lousy-agents/coach` in place of `coach`:

```sh
coach codesignal --worktree
coach codesignal --base main
```

The `lifecycle` of a finding says where it stands: `introduced` (your change added it), `existing` (the code already had it), `resolved` (your change fixed it), or `unknown` (Coach could not decide).

## What Coach reports

- **Code that is hard to follow:** functions with high cognitive complexity, and files with deep nesting or many branches.
- **Hidden changes to inputs:** functions that modify an argument that the caller passed in.
- **Tight coupling:** constructors that build what they need, or read it from outside, instead of receiving it, and TypeScript imports that climb many folders.
- **Checks that can go stale:** code that checks a file and then acts on it, when the file can change in between.
- **Broken layers:** imports that you forbid between layers in [a policy file](https://github.com/lousy-agents/coach/blob/main/docs/cli-codesignal.md#write-the-policy-file), and route handlers that reach the database without the layer you require. In a TypeScript project, a scan with a policy needs TypeScript 7.0.2 or 7.1.2, and Node 24 or 26 ([setup](https://github.com/lousy-agents/coach/blob/main/docs/cli-codesignal.md#typescript-project-readiness)). Without a policy, a scan does not need TypeScript.

[Rule IDs](https://github.com/lousy-agents/coach/blob/main/docs/cli-codesignal.md#rule-ids) lists every rule.

The findings are advice. A completed scan exits `0` even when it finds something, and an empty report means that no rule matched, not that the code is clean. Coach is experimental and stays on the 0.x line.

## For coding agents

Run a scan with these flags, and read the JSON report from stdout:

```sh
coach codesignal --worktree --no-interactive --format json --fail-on-incomplete-coverage
```

- Exit `0` means that the scan completed, also when it found something.
- Exit `3` means that Coach could not read everything, so the review is not complete.
- Exit `1` or `2` means that no review ran. The reason is on stderr.
- `summary.introduced_signals` counts the findings that your change added. `summary.unknown_signals` counts those that Coach could not compare with the old code, so do not treat them as clean.
- If `summary.files_analyzed` is `0`, Coach reviewed nothing. For work that you already committed, use `--base main` instead of `--worktree`.
- `incomplete_causes` lists what Coach could not analyze.

[For coding agents](https://github.com/lousy-agents/coach/blob/main/docs/cli-codesignal.md#for-coding-agents) explains the fields to read. [Agent self-review hook](https://github.com/lousy-agents/coach/blob/main/docs/cli-codesignal.md#agent-self-review-hook) is a script to copy into your repository. It runs the review each time your agent finishes a turn. It has run in Claude Code. The Codex and GitHub Copilot setups follow their documentation and have not run there yet.

## Learn more

- [README on GitHub](https://github.com/lousy-agents/coach#readme): a first run, layer policies, TypeScript projects, and hooks.
- [CLI contract](https://github.com/lousy-agents/coach/blob/main/docs/cli-codesignal.md): every flag, rule, exit code, and JSON field.
- [Releases](https://github.com/lousy-agents/coach/releases): what changed in each version.
- [Issues](https://github.com/lousy-agents/coach/issues): report a problem or ask a question.
