# Documentation

New to Coach? Start with the [project README](../README.md). It explains what Coach does, how to install it, and how to run your first scan in a few minutes.

## Use Coach

| Page | Read it when you want to |
| --- | --- |
| [`coach codesignal` CLI contract](./cli-codesignal.md) | Look up a flag, exit code, rule ID, the JSON schema, diff mode, project policy, or TypeScript setup. This is the full reference for the CLI. |
| [`.lousy-agents` config](./conventions/lousy-agents-config.md) | Understand the `.lousy-agents/` directory that holds a project's Coach policy. |
| [Go packages](../pkg/README.md) | Use Coach's analysis as a Go library. |
| [Node.js bindings](../js/semantics/README.md) | Use Coach's analysis from TypeScript or JavaScript. |

## Use noshow

`noshow` is a Go library that finds the instructions your coding agent never loads, such as an `@` import of a file that moved. You do not need the `coach` CLI to use it.

| Page | Read it when you want to |
| --- | --- |
| [Introduction](../README.md#noshow-find-the-agent-instructions-that-never-load) | See what a finding looks like, and try `noshow` on your own repository. Start here. |
| [Package documentation](../pkg/noshow/doc.go) | Call the library from your Go program, read its report, or add a check of your own. |
| [Rules](./noshow/rules/) | Look up what a rule checks, why it matters, and how to fix what it finds. |
| [Compatibility policy](./noshow/compatibility.md) | Know what a new version may change. |
| [Specification](./noshow/spec.md) | Look up the exact behavior behind a finding or a notice. |

## Product: where Coach is going and how well it works

| Page | What it is |
| --- | --- |
| [Product requirements](./product/prd.md) | What Coach is for, who it is for, what it does not do yet, and its acceptance criteria. |
| [Pilot readiness evaluation](./product/evaluations/codesignal-pilot-readiness.html) | An evidence-based assessment of whether `coach codesignal` is ready to leave pilot, and the gaps that remain. It is kept current. Download the file and open it in a browser, because GitHub shows HTML as source. |
| [TypeScript customer journey](./product/typescript-project-analysis-customer-journey.html) | The journey of a TypeScript user through project analysis. It is also an HTML file. |

## Architecture

| Page | What it is |
| --- | --- |
| [System overview](./architecture/system-overview.md) | The long-term design for a GitHub-native Coach platform. Most of it is not built. The local CLI is the part that ships today. |
| [ADR-007: Layered ports and adapters](./architecture/ADR-007-layered-ports-and-adapters.md) | How the Go code is layered. Read this one first if you plan to read the source. |
| [ADR-001](./architecture/ADR-001-coach-api-authentication.md) to [ADR-006](./architecture/ADR-006-watermill-queue-abstraction.md) | Decisions for the platform API: authentication, identity, repository authorization, job isolation, agent loop, and queues. |
| [ADR-008](./architecture/ADR-008-explicit-policy-disk-and-revision.md) and [ADR-009](./architecture/ADR-009-policy-content-read-from-disk.md) | The CLI reads the project policy from disk in every scan and reports whether it matches the policy committed at `HEAD`. ADR-009 replaces part of ADR-008, and ADR-008's first decision still applies. |
| [Acceptance harness](./architecture/acceptance-harness.md) | How the tests are layered, and the rules for offline and golden-fixture tests. |

## Optional platform lab

Coach's default product is the local CLI. These pages cover an optional Docker stack that adds model judgments to a scan. You do not need it.

- [Local quickstart](./pilot-local-quickstart.md): run the lab end to end.
- [Local platform stack](./development/local-platform.md): the operator reference for its services and settings.

## How Coach is built

Coding agents do most of the work on Coach. These pages describe how that work is checked.

- [Validation and CI](./development/validation-and-ci.md): local checks, CI jobs, and what a green run proves.
- [The review loop](./development/agent-review-loop.md): how `/implement-issue` has one agent write a change and another review it.
- [Evaluation design](./evaluation/agentic-eval-design.md): how Coach measures whether its findings are correct, with the research it cites in [`evaluation/sources/`](./evaluation/sources/).
- [Claude Code cloud development](./development/claude-code-cloud.md): running agent sessions on this repository in the cloud.
- [Evil-input checklist for coach#595](./development/evil-input-checklist-595.md): a record of adversarial probes against `--project-config`, and the fixes they led to.
- [Diátaxis reference](./reference/diataxis-reference.md): a condensed guide to the Diátaxis documentation framework, written for coding agents that edit these docs.

Instructions for agents are in [`AGENTS.md`](../AGENTS.md).
