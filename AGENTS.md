# AGENTS.md

Canonical project instructions for coding agents working in this repository (Codex, and any other Agent Skills-compatible harness). Claude Code loads this file via the `@./AGENTS.md` import at the top of `CLAUDE.md` — edit guidance here, not there, so the two never drift apart.

Obligation in this file is carried by three words and nothing else. `shall` marks a requirement or invariant; `should` marks a recommendation an agent may depart from with a reason; `will` states a fact or an external condition. Bare imperatives ("run", "do not") are requirements too. Emphasis is never a priority marker, so do not read bold as urgency or add it to create urgency.

## What this is

Experimental AI coach for humans making software with agents. Analysis packages (`pkg/semantics`, `pkg/codesignal`, `pkg/projectmodel`) plus an optional GitHub reader (`pkg/githubingest`) and TypeScript bindings (`js/semantics`):

- `pkg/semantics` — deterministic structural analysis of raw Go/TypeScript/TSX source bytes (syntax validity, imports, branching metrics, constructor-like patterns) via Tree-sitter. No GitHub dependency.
- `pkg/codesignal` — deterministic signal reports for a git diff (`--base`) or a repository baseline (`--baseline`), consumed by `coach codesignal`.
- `pkg/projectmodel` — Go and TypeScript project graphs for project-mode analysis.
- `pkg/githubingest` — optional GitHub App-authenticated repository reader (`ReadFile`, `ListFiles`) and installation-token seam (`CredentialResolver`) via the GitHub Contents API.
- `js/semantics` — Node/TS bindings for `pkg/semantics` (`@lousy-agents/coach-semantics`, not published to npm), talking newline-delimited JSON to a Go binary over stdin/stdout.
- `js/coach` — the launcher of the `@lousy-agents/coach` npm package and the scripts that pack release archives for npm and publish them. `internal/npmpackages` holds its acceptance specs and, in `installtests`, the tests that install it with real package managers, and in `releasetests`, a rehearsal of its release to npm.

**Dependency rule**: `pkg/semantics` shall not import `pkg/githubingest` (or `go-github`/`ghinstallation`), and `pkg/githubingest` shall not import `pkg/semantics` back. Keep it that way — this is what lets a consumer that only needs source analysis avoid pulling in a GitHub client.

The `coach` CLI (`cmd/coach`, plumbing in `internal/codesignalcli`) exposes one subcommand, `codesignal`, via the `pkg/semantics` → `pkg/codesignal` pipeline. Product direction lives in `docs/product/prd.md`; system design in `docs/architecture/system-overview.md`.

**Living product evaluation**: `docs/product/evaluations/codesignal-pilot-readiness.html` is the current leave-pilot evidence, not a historical snapshot. Closing a #282 child or merging user-facing `coach codesignal` behavior means updating it: re-run the affected claim against HEAD, move closed gaps to the archive and keep them there, restamp date / HEAD / `#282 · N / D` (D read live), and re-rank only after a run. GitHub `CLOSED` is not sufficient evidence. Each restamp shall also run `mise run eval-census` and `mise run eval-history`, and shall record both runs in `eval/ledger/runs.jsonl`.

## Agent Skills (`.agents/skills/`)

Most are sourced from `lousy-agents/skills` and pinned by `skills-lock.json`: change those upstream and re-run `npx skills add`, because edits made here are overwritten. `correctness-review`, `cut-release`, and `product-quality-evaluation` are not in the lockfile and are edited here directly. Check `skills-lock.json` before editing a skill, so a local edit is not silently reverted by the next sync.

- `feature-to-plan` — turn a feature request, PRD, or backlog issue into a structured EARS-format spec.
- `to-ears` — draft, convert, or review EARS acceptance criteria, or derive tests from them, without inventing behavior.
- `go-testable-design` — guidance for writing/refactoring testable Go (table tests, constructor injection, boundaries, concurrency tests).
- `mutation-hunter` — find TypeScript test-coverage gaps via semantic mutation testing.
- `rugged-evil-tester` — generate adversarial/negative/chaos tests for TypeScript code.
- `product-quality-evaluation` — get a candid, evidence-grounded product/release-readiness assessment via the `product-sme` subagent.
- `designing-for-intent` — review a UX/onboarding/consent artifact for intent map, delegation boundary, and agency risks before implementation. Complementary to the `ux-advocate` roster seat (customer-reading of copy/sequencing), not a wrapper around it.
- `customer-strategy-forge` — turn customer evidence into personas, journeys, and validation plans without reverse-engineering needs from a product inventory.
- `skill-reviewer` — lint and review Agent Skills `SKILL.md` files across harnesses.
- `spec-auditor` — adversarially review specs/PRDs/plans before coding.
- `triaging-pr-reviews` — classify and triage PR review comments, including automated reviewer (e.g. Copilot) suggestions.
- `correctness-review` — perform an evidence-backed GitHub pull-request correctness review against its linked issue's acceptance criteria, repository architecture, and downstream specs.
- `issue-refine-loop` — refine an unrefined GitHub issue in place into an implementation-ready epic (problem statement, personas, EARS acceptance criteria, design, tasks, scope boundaries), then decompose it into child issues.
- `plan-to-graph` — convert an approved spec or epic issue into a GitHub issue dependency graph with native sub-issues and blocking relationships.
- `curate-release` — rewrite the commits on a PR's head branch so the generated changelog and release notes read as a coherent story.
- `cut-release` — propose the next 0.x version, draft customer release notes, hand off an annotated tag to the GoReleaser `release` job, and replace its commit changelog with the confirmed notes.
- `optimize-prompt-loop` — turn a fuzzy or overly broad request into a concise, reusable task prompt tuned to the current model and harness.
- `instruction-style` — author or revise durable instruction prose so priority, rationale, and scope survive.
- `technical-writing` — layered technical-writing standard: Diátaxis structure, Google developer style sentences, STE instruction rules, Global English syntax. Pinned from `cursor/plugins` by `skills-lock.json`.
- `unslop` — cut AI tells from any writing. Pinned from `cursor/plugins` by `skills-lock.json`.

## Custom subagents

Some skills delegate to a named subagent rather than doing the work inline. Route product/roadmap questions to `product-sme`, experience/journey/agency questions to `ux-advocate`, architecture/design questions to `system-design-expert`, and — only once a spec has actually been drafted — spec-audit questions to `spec-review-agent`. Where a spec needs a convergence loop that edits it rather than a read-only audit, use `epic-reviewer`, which drives those seats to agreement and writes the result back. The orchestrator delegates to these seats rather than impersonating them, because a seat's value is the independent read, which is lost when one agent plays every part.

Each harness defines subagents in its own format:

- `.claude/agents/*.md` — canonical Claude Code subagents (YAML frontmatter plus a markdown body used as the system prompt). `task-implementer`/`task-reviewer`, and `workflow-integration-reviewer` for the integrated diff, back the `implement-issue` command; `product-sme` backs `product-quality-evaluation`; `ux-advocate` is a roster peer for customer-facing journey reading and does not back `designing-for-intent`. Edit these files when changing agent instructions. Exception: `ux-advocate` is a Coach host-binding wrapper over the lockfile-sourced `designing-for-intent` agent (host peer map, then the published charter inlined). Do not fork the charter here — change `lousy-agents/skills`, re-run `npx skills add`, and refresh the inlined body from `.agents/skills/designing-for-intent/agents/ux-advocate.md`. Edit only the host peer map in this wrapper.
- OpenCode — no separate agent or command body mirrors. `.opencode/plugin/claude-agents.ts` loads `.claude/agents/*.md` and `.claude/commands/*.md` at config time (agents: Claude `tools` → OpenCode `permission`, `maxTurns` → `steps`, `mode: subagent`; commands: frontmatter `description` plus body as `template`). Explicit entries in `opencode.json` / `.opencode/agents/` / `.opencode/command(s)/` win over the loader. `.opencode/plugin/implement-issue-gates.ts` mirrors the two review-loop hooks: `task` → `task-implementer` rework requires the literal `## Reviewer Findings` heading, and `task` → `task-reviewer` results are soft-gated so the first non-empty line is `PASS` or `FINDINGS`. Restart OpenCode after agent, command, or plugin changes.
- `.codex/agents/*.toml` — Codex custom subagents (`name`, `description`, `sandbox_mode`, `developer_instructions`). Codex cannot import Claude markdown, so instruction text is mirrored from `.claude/agents/` and marked with a one-line sync comment — do not build codegen for a two-file mirror. Only the five roster seats are mirrored. `task-implementer`, `task-reviewer`, and `workflow-integration-reviewer` are deliberately absent, because they exist only to back `/implement-issue` and Codex has no command surface for them to serve; do not add TOMLs for them. `ux-advocate.toml` mirrors the Coach host-binding wrapper (refresh the inlined charter after a skills-lock update).
- `.gemini/agents/*.md` — Gemini/antigravity subagents (`name`, `description`, `kind`, `tools`, `model`). `doc-expert` is the only seat here and has no Claude or Codex counterpart, so the mirror rule above does not apply to it; nothing in the repository references it, so treat it as gemini-only rather than as a mirror that has drifted.
- `.agents/skills/*/agents/<harness>.yaml` — optional, and separate from subagent definitions: a per-harness interface declaration (e.g. `display_name`/`default_prompt`) for how a skill surfaces in that harness's UI. Only add one where the harness actually reads it — Claude Code has no such mechanism today.

### Workflows (`.claude/workflows/`) — Claude Code only

Scripts the Claude Code Workflow tool executes to orchestrate subagents deterministically (`.claude/workflows/implement-issue-plan.js` plans an issue). No other harness has an equivalent, and the OpenCode loader above mirrors agents and commands only — so a command that delegates work to a workflow shall also state that work inline, or it is broken the moment OpenCode loads it. `.opencode/plugin/claude-agents.test.ts` enforces this.

Two invariants apply to anything a workflow does:

- **Hooks do not reach inside.** `SubagentStop` and `PreToolUse` fire on agents the main session spawns and on its own tool calls. An agent spawned inside a workflow reaches neither, so `verify-review-verdict.sh` and `verify-context-relay.sh` do not run for it — a workflow that took over the implement/review loop would look identical while the review loop silently lost its fidelity checks.
- **Nothing else executes these scripts**, so a syntax error or renamed binding surfaces only when a human runs the command. `mise run workflow-test` imports each one under a fake harness; it is wired into `js-ci` rather than `verify` because the `verify` job has no Node and the check would skip silently there.

## Commands

All tasks are defined in `mise.toml`; run them with `mise run <task>`, and list them with `mise tasks` (each carries its own description). mise also pins `go` and `node`, plus `pnpm` and `bun` for the real-execution sentinel-script proofs that fail rather than skip when their binary is absent, and CI installs mise, so local and CI share one tool-version source of truth. The tasks worth knowing before that list:

| Task | Use it for |
| --- | --- |
| `ci-gate` | fast local smoke (gofmt/vet/style, no tests, ~1s warm) |
| `ci-fast` | the implement/review loop's per-cycle check: Go slice plus agent-tooling suites, sidecar built first. Narrower than CI, but not quick: `cmd/coach` alone runs minutes |
| `ci` | `ci-go` + `js-ci`. No `wasm-build`, and it builds the sidecar only after `test` has already run |
| `ci-all` | sidecar-first Go slice + `js-ci` + `wasm-build` + `vulncheck`; not `platform-smoke` |
| `test` | `go test -race -timeout 25m ./...` |
| `test-rest`, `test-policy` | `test` split by `cmd/coach`'s acceptance specs in `policy_`-named files (`verify-policy`), and everything else. `test-rest` aggregates `test-rest-packages` (`verify`) and `test-rest-coach` (`verify-coach`), so CI runs `test` as three parallel jobs |
| `test-acceptance-fast` | the fast in-process Ginkgo/Gomega suites (offline, no real credentials) |

Single test, Go side:

```sh
go test ./pkg/semantics/... -run TestName -v
```

Single test, agent tooling (Node, from the repo root):

```sh
node --test ".claude/workflows/**/*.test.mjs" --test-name-pattern "cycle"
```

Single test, JS side (from `js/semantics/`):

```sh
npm run build:backend && npm run build && npm run build:project-sidecar && npm run build:test
node --test "dist-test/**/*.test.js"
```

## Architecture

Full design lives in `docs/architecture/system-overview.md`. What follows is only what a reader cannot infer from the code.

### Layering and file naming

Go code follows layered ports and adapters ([ADR-007](docs/architecture/ADR-007-layered-ports-and-adapters.md)). Across the module, `.lousy-agents/coach.json` places trees in ten rings: entities ← usecases ← adapters ← app, a tooling ring for test-support trees that no production ring may import, and four evaluation rings for the separate `eval/` module (generation, detection, grading, real-code), which are fenced from production and from tooling, with the fences among them recorded in ADR-007, and a schema ring for the shared fixture-manifest schema, which imports no other ring. `coach codesignal --baseline --project-config .lousy-agents/coach.json` reports any outward import, and the edges from test files into tooling are known and tracked in coach#602 and coach#627: they are reported only under `--scope all`, stamped `source_scope: test_only`, because the project rules follow `--scope` and the default scope leaves test files out, so the first screen of the default self-scan (#979) no longer lists them (an edge into tooling from a file that is not a test file is a failure at either scope); inside `internal/codesignalcli` and `internal/coachapi`, packages repeat the split as model ← use case ← driven adapter, with `cmd/*` as the only place that wires adapters into use cases. Dependencies shall point inward, and a port shall be declared by the package that consumes it, because that is what lets a use case be tested against a fake instead of a real git repo or database.

A file and a package shall be named for the responsibility they hold. When the self-scan density gate fires (12 branch points per file), split the file along a seam and name both halves; a family of files sharing a prefix is a capability that belongs in its own package. Ordinal fragments (`_part2.go`, `_test_body_test.go`, `_sigfix1_test.go`) and helpers named for their origin or a hash (`body_*`, `*39957725`) are rejected by `mise run source-layout-check`, because a name that carries no responsibility forces a reader to open every fragment to find anything.

### `pkg/semantics`

`pkg/semantics` parses purely in Go via `github.com/odvcencio/gotreesitter` — no CGO, no C toolchain, and no dual-backend selection. Pipeline (`analyzer.go`): `AnalyzeBytes` = validate → parse → syntax-check → extract imports → compute metrics/findings → `Result`.

- **Backend seam** (`internal/engine/engine.go`): a deliberately narrow interface (`Node`, `Tree`, `Parser`, `Query`, `QueryCursor`, `Language`) exposing only the Tree-sitter operations the package actually uses (no `NamedChild`, no `TreeCursor`, no query predicates, no incremental parsing). The package is `internal`, so it is importable only from within `pkg/semantics`. There is exactly one implementation: `internal/engine/gotreesitter*.go` (pure-Go, always compiled, no build tag).
- **Registry selection** (`language.go`): `languageSpec` bundles a backend-bound `engine.Language` handle with language-specific `extractImports`/`computeFeatures` functions. `languageRegistry` (`map[Language]languageSpec`) is defined unconditionally — no build tags, no per-backend variants. Adding a language means extending the registry plus its own `extract*Imports`/`compute*Features` pair (mirroring the Go or TS implementations), not touching `parser.go`/`analyzer.go`.
- **Concurrency**: an `*Analyzer` holds no backend resources between calls — every `AnalyzeBytes` call creates and closes its own `Parser`/`Tree`/`Query`/`QueryCursor` — so a single `*Analyzer` is safe for concurrent use.
- **Error contract**: syntax errors return a partial `*Result` (`ParseStatus == "syntax_errors"`) *and* a non-nil error satisfying `errors.Is(err, ErrSyntax)` (use `errors.As` for `*SyntaxError.Issues`). Other sentinels: `ErrEmptyContent`, `ErrUnsupportedLanguage`, `ErrFileTooLarge`, `ErrBinaryContent`, `ErrParseFailure`.
- **JSON stability**: `Result` and nested types use frozen `snake_case` JSON field names, locked by a golden-file test (`result_test.go`). Field names and error identities (`Err*` sentinels, `*SyntaxError`) are treated as stable pre-1.0 API surface; other surface may still change.

`internal/jsbridge` (repo-root `internal/`, not under `pkg/semantics`) implements the newline-delimited JSON protocol consumed by `cmd/semantics-json` (the stdio backend binary `js/semantics` shells out to) and mirrored by `js/semantics/src/protocol.ts`. `js/semantics/test/parity.test.ts` replays shared fixtures through both the Go API and the JS package to keep them byte-identical.

### `js/semantics`

A `Backend` seam (`src/backend.ts`) abstracts the transport; `src/backend-cli.ts`/`backend-default.ts` spawn the compiled `coach-semantics-json` Go binary and speak the jsbridge protocol over stdio. A WASM backend (`backend-wasm.ts`) is not yet wired up even though `pkg/semantics` now builds for `GOOS=js GOARCH=wasm` (see `wasm-build`/`cmd/semantics-wasm-smoke`) — swapping transports is meant to stay behind the `Backend` seam without changing the public API. `npm install`/`prepare` builds the Go backend binary and the TS package, so Go is required even for JS-only work.

### `pkg/githubingest`

App-authenticated reads and credentials (`ghinstallation` + `go-github`):

- `ReadFile` — single file via the Contents API, plus a listing of the parent directory to detect in-repo symlinks GitHub would otherwise silently resolve as a plain file (`reader.go`'s `rejectIfPathIsSymlink`). That listing is capped at GitHub's 1,000-entries-per-directory limit with no truncation signal, so a symlink in a very large directory can go undetected — an accepted, documented limitation for v1.
- `ListFiles` — recursive Contents API tree walk; skips symlink and submodule entries; optional `FileFilter` and size/count budgets (`ErrTooLarge`). Callers that want language filtering supply their own filter (`pkg/githubingest` shall not import `pkg/semantics`).
- `CredentialResolver` — single installation-token minting seam (ADR-002). `NewGitHubFileReaderFromToken` builds a reader from a pre-minted token.

Error sentinels: `ErrNotFound`, `ErrAuth`, `ErrUnsupportedContent`, `ErrTooLarge` (>1 MiB), `ErrEmptyContent`.

## Validation

### Validation suite

Run these before commit. Each is an atomic `mise run <task>` step CI also runs in `.github/workflows/ci.yml`, except that CI runs `test` as its three parts, `test-rest-packages`, `test-rest-coach` and `test-policy`; CI additionally runs `platform-up`/`platform-smoke`/`platform-down`, which are left out here because they need Docker and live services, and the npm install jobs, which need GoReleaser and a runner of each platform:

```sh
mise run gofmt
mise run go-vet
mise run tidy-check
mise run acceptance-style-check
mise run source-layout-check
mise run test
mise run test-examples
mise run js-ci
mise run projectmodel-sidecar-acceptance
mise run ts-project-backend-acceptance
mise run wasm-build
mise run vulncheck
```

Once `eval-precommit` (#786) ships, contributors shall run `mise run ci-fast` and `mise run eval-precommit` before commit. `eval-precommit` is model-free and runs locally; it is not in the CI-mirrored list above, and no workflow shall invoke an `eval-*` task.

Run `ci-fast` inside an implement/review loop and `ci-all` for the broadest local run. Neither is the pre-PR gate. `ci-all` reaches `js-install` through its sidecar build, so the sidecar and TypeScript-backend specs do run inside `test` — but `test` carries no `-ginkgo.fail-on-empty`, so if their compiler preconditions fail they skip and `ci-all` stays green. The `projectmodel-sidecar` and `ts-project-backend` leaves exist to make that skip a failure. `platform-smoke` has no local equivalent at all, and no local composite pins Node 26, so `ts-project-backend-node26` proves nothing a local run can reproduce without writing that `mise.local.toml`.

The exhaustive gate is GitHub Actions plus branch protection, not a local run. Since the `status` aggregator became a required check, a red tree cannot merge whatever any local check decides — so nothing gates PR creation locally. Commit and push everything before opening a PR so its evidence describes the tree that was pushed; that is a discipline, not a mechanism. This arrangement is only safe while `status` is a required check on the base branch; if branch protection is removed, nothing gates a red merge.

Task closure, the gaps between `ci` and `ci-all`, the measured wall times, and the GHA job graph are in [`docs/development/validation-and-ci.md`](docs/development/validation-and-ci.md). Read it before concluding that a green local run means CI will pass.

### Acceptance-test-first

Every new feature and every bug fix shall begin with a failing acceptance test, written before production implementation changes are made.

- For a feature, write an acceptance test that demonstrates the requested externally observable behavior is absent, run it, and confirm that it fails. Only then implement the feature until that same test passes.
- For a bug fix, write an acceptance test that reproduces the reported incorrect behavior, run it, and confirm that it fails for the bug. Only then implement the fix until that same test passes.
- The test shall exercise the relevant public behavior at the most meaningful available boundary; a unit test alone is not an acceptance test unless that unit is itself the public contract.
- An unrun test, a test written after implementation, and a test that already passes do not satisfy this policy. If the required test cannot be made to fail before implementation, stop and resolve the discrepancy with the requester rather than proceeding.

**Go acceptance form**:

- Use Ginkgo v2 + Gomega (`github.com/onsi/ginkgo/v2`, `github.com/onsi/gomega`).
- Spec style: `Describe` / `When` / `It` (and `DescribeTable` when useful) that read as EARS/acceptance-criteria statements.
- Layout: `*_acceptance_test.go` plus `acceptance_suite_test.go` with a `TestXxxAcceptance` entrypoint, so `mise run test-acceptance-fast` (`go test … -run Acceptance`) picks them up.
- Reference examples: `cmd/coach/baseline_acceptance_test.go`, `pkg/githubingest/read_file_acceptance_test.go`.
- Plain unit tests (`*_test.go` without the acceptance suite role) may use stdlib `testing` + table tests; that is not a substitute for acceptance coverage of new features or bug fixes.
- Exception: thin stdlib `Test*Acceptance` wrappers that only call a shared harness (e.g. `internal/acceptanceharness/queueconformance/acceptance_test.go`) are allowed where they are not the behavioral specs themselves.
- Mechanical guard (when present): `mise run acceptance-style-check`.

**False-green rule**: a test counts only if it exercises the intended branch or failure mode. Shared clocks and fakes that make a different path produce the same status or outcome are invalid — for example, advancing time so a "denylisted" case actually fails on expiry.

**Guard-clause rule**: each clause of a guard shall have one test row in which that clause alone flips the outcome; inputs that are already decided by another clause do not test it.

For delegated work, the `task-implementer`/`task-reviewer` pair (`.claude/agents/`) operationalizes this policy step by step: the implementer writes and fails a Ginkgo acceptance test before implementing, and the reviewer gates on red-then-green evidence plus the form and false-green rules above. Subagent prompts shall not relax AGENTS.md — do not tell implementers that stdlib table tests substitute for Ginkgo acceptance tests. Copy conventions from here rather than inventing weaker ones.

### Outbound HTTP

Production defaults for upstream HTTP clients shall set a finite `Timeout`, so a hung upstream cannot pin a caller indefinitely. Do not use a bare `http.DefaultClient` for a request path that can hang.

Inbound servers are the mirror of this rule: every production `http.Server` shall set `ReadHeaderTimeout`, because the Go default is unbounded and a slowloris-style client can otherwise hold an idle listener open. See `cmd/coach-api/main.go` and `internal/modelgateway/httpstub.go`.

### Store/dependency fail-closed

Applies to the `coach-api` request paths. When a required store or dependency errors — as distinct from a clean miss or not-found — protected and auth paths shall return 503 with the stable JSON error envelope, so a partial read never reads as an authorized empty result. Check store errors on every protected and auth path; analogous paths share the 503 envelope.

### Comment policy

Write code that explains its own mechanics through names, types, structure, and tests.

Before finishing an implementation, review every newly added or modified code comment.
Keep a comment only when it preserves non-obvious information that the code cannot:
- rationale for a decision or trade-off;
- an invariant, compatibility constraint, security boundary, or surprising edge case;
- an externally imposed workaround, including a link or issue identifier when available.

Remove comments that:
- restate what the adjacent code does;
- narrate the current change, prompt, migration stage, or previous implementation;
- explain ordinary framework or language behavior;
- describe a current caller rather than the component's own contract.

This policy overrides verbose comment conventions in neighboring code. Preserve existing comments unless the task explicitly asks to edit or remove them.

### Verification

Passing checks prove nothing broke; they do not prove new behavior is correct. For a `pkg/semantics` extraction or metric change, add or extend a case in the relevant `*_test.go` (`go_features_test.go`, `ts_features_test.go`, `go_imports_test.go`, …) with a concrete before/after `Result`, not just a "does it run" assertion. For `js/semantics` changes, extend `parity.test.ts` so the Go and JS outputs are checked byte-identical rather than independently plausible.

### Feedback loop

After a failing check, fix and rerun that specific command rather than the whole suite — `go test -race ./... -run TestName` narrows to one test. Stay on that command until it is clean.

### What `/implement-issue` guarantees, and what it does not

The command's job is continuous review: every change is written by one agent and adversarially reviewed by another before it counts, and the integrated diff is reviewed again before a PR opens. Two things are load-bearing while a run is in progress. The review-fidelity hooks (`verify-review-verdict.sh`, `verify-context-relay.sh`) fire only on agents the main session spawns, which is why the implement/review loop stays there rather than moving into a workflow. And merge safety belongs to branch protection plus the required `status` check, which run where no agent can reach them — so a run that ignores its own prose rules produces a worse PR, not an unsafe merge.

Read a PR from this flow as a well-evidenced proposal, not a verified one: it asserts reviewer `PASS` per task and an integration review of the whole diff, not that the exhaustive suite passed locally. The full split between what code holds and what prose holds, and the session-binding caveat that silently disables the hooks, are in [`docs/development/agent-review-loop.md`](docs/development/agent-review-loop.md).

## Pull requests

Before `gh pr create` / `create_pull_request`, read and fill every section of [`.github/PULL_REQUEST_TEMPLATE.md`](.github/PULL_REQUEST_TEMPLATE.md). That file is the PR contract for coding agents: linked issue, single concern, acceptance-criteria → evidence table, red-then-green acceptance proof, and the validation commands actually run. Fill every section with facts from this change.

### Commit types

Conventional Commits, chosen by who the change is for — GoReleaser builds release notes from commit subjects, so the type decides whether a change is described to `coach` users as part of the CLI.

- `feat` / `fix` — behavior a `coach` user can invoke: the CLI, `pkg/semantics`, `pkg/githubingest`, `js/semantics`. These reach the release notes.
- `chore` / `ci` / `build` / `refactor` / `style` / `test` / `docs` — everything else, including agent tooling: `.claude/` and `.agents/` definitions, hooks, subagent and workflow files, `mise.toml` tasks, and CI workflows. `.goreleaser.yaml` filters these out of the release notes.

A PR title follows the same rule as its commits. Agent tooling changes the way this repository is built, not what it does, so labelling it `feat` publishes a feature that does not exist.

## CI shape (`.github/workflows/ci.yml`)

Twenty-one independent leaf jobs (`plan`, `verify`, `verify-coach`, `verify-policy`, `js-verify`, `projectmodel-sidecar`, `real-mise-2026`, `real-mise-2027`, `ts-project-backend`, `ts-project-backend-node26`, `wasm-build`, `vulncheck`, `noshow-latency`, `platform-smoke`, `distro-git`, `distro-git-coach`, `distro-git-policy`, `npm-test-packages`, `npm-install`, `npm-install-alpine`, `noshow-install`) plus a `status` aggregator, which is the single required check. `verify`, `verify-coach` and `verify-policy` together run `mise run test` in three parts, so that the longest package does not set the wall time: `verify` runs every package but `cmd/coach`, and the other two split `cmd/coach` by a shared `--focus-file` / `--skip-file` pattern on its acceptance specs and run each part under `go tool ginkgo -p`. `real-mise-2026` and `real-mise-2027` run `mise run real-mise-acceptance`, each against a pinned mise release of one year coach accepts: a year is accepted only while its leg runs. `mise-newest.yml` runs the same task daily against the newest mise, outside `status`. `vulncheck` is a symbol-level `govulncheck` source scan of the module; it is not part of `verify`, because that job is already the race-test slice. `noshow-latency` times `pkg/noshow`'s calls against their budgets and beside the commit before, in a job of its own because another job's tests would be timed with them. The two `ts-project-backend` leaves run the same four `ts-project-backend-shard-*` tasks, one runner per shard through a matrix, on different Node majors — the node26 leg writes a `mise.local.toml` pinning Node 26 and asserts the resolved major before running, so the supported Node {24,26} set carries execution evidence on both rather than on 24 alone. `distro-git`, `distro-git-coach` and `distro-git-policy` run the same three parts through `cmd/acceptance-ci-env` in an `ubuntu:24.04` container, under that release's own git 2.43 (the documented minimum) as a non-root user, and their pin fails a job under any other git: `distro-git` runs every package but `cmd/coach`, and the other two split `cmd/coach` by the same pattern and under the same `ginkgo -p` as `verify-coach` and `verify-policy`, each as its own job so that `status` reads a failing part as it reads every leaf. `npm-test-packages` packs coach for npm under a version that no release uses, and `npm-install` and `npm-install-alpine` install it from a registry on the runner, on every platform, with the package managers people use; `noshow-install` does the same on Linux only for the packages of `cmd/noshow-scan` and scans with the installed program, and `noshow-install-desktop.yml`, started by hand, does it on macOS and Windows; no test publish can reach public npm. `plan` decides whether the slow tier (`distro-git`, `distro-git-coach`, `distro-git-policy`, `ts-project-backend-node26`, `platform-smoke`) runs on a pull request: only the repository variable `CI_MERGE_QUEUE=true` switches it off, and a main push always runs it, because the merge queue (`merge_group`) then runs every leg on the commit that merges, and `status` accepts a skipped result only for those five legs and only then. It also accepts an `npm-install` in which GitHub never found a Mac for the `darwin-arm64` leg, and for no other reason or leg. Branch protection should require `status` only. Adding a leaf means adding it to `status.needs`, or the new leaf can fail while the required check stays green. The job graph is detailed in [`docs/development/validation-and-ci.md`](docs/development/validation-and-ci.md).
