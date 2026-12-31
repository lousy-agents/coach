# What the harness has, and what this study still needs

Checked at `main` = `17dfb60c` on 2026-12-31, in a Linux container with 4 processors, no `/dev/kvm` and no `sbx`.

## Model-free tasks, as run

| Task | Result | What it means |
| --- | --- | --- |
| `eval-antipatterns` | Exit 1: 18 pass, 1 fails, 5 known misses | `sql-sink-shapes-bypass` reports two `structure.pointer_return_density` findings that its `expect.json` does not declare |
| `eval-detection` | Exit 1, the same fixture | 11 of 12 rules covered; `structure.react_component_orchestration_density` is a known miss |
| `eval-detection-selftest` | Exit 1: "the baseline is not green" | Blocked by the same fixture, so no mutation was tested |
| `eval-generate -- --tuning --language typescript` | Exit 0, 12 programs | Works |
| `eval-generate -- --tuning` (Go) | Exit 2 | `eval/go.mod` has Gremlins v0.10.2, but the code requires v0.6.0. A dependency update moved it on 2026-12-01 (#1077). In a scratch clone with v0.6.0 restored, a program generates with its mutation gate. `--no-mutation` also works, but the held-out panel refuses it |
| `eval-hook-health` | Exit 2 through the task, because Go generation fails. Run directly: 4 of 12 Go programs pass, 0 of 12 TypeScript | On the other 20 the hook reports an incomplete review: the policy sets `required_layer` and no route handler is recognised |
| `eval-patterns -- --clone coach-self=<path>` | Exit 2 through the task: the argument does not reach the first command (mise 2026.9.5). Exit 0 run directly | Not needed by this study |
| `eval-test` | **Exit 1** (race detector, whole module, about 24 minutes) | `cmd/coach-eval`: 973 of 1,095 specs pass, 122 fail. `evalharness`: 103 of 105 pass. `evalpatterns`: 244 of 245 pass, and the other passed once the clone was no longer shallow. `evalgen`: two plain tests fail. The other seven packages pass. See "Why the existing specs fail" |
| `eval-compare`, `eval-trend` | Not run | They need two finished agent runs. There are none |
| `eval-census`, `eval-history` | Not run | They append to the committed ledger as part of a restamp, and this study does not use them |
| `eval-fresh-clone` | Not run | It clones other repositories, which this environment may not read |

Continuous integration never runs the eval module's specs, so nothing flagged these failures when the changes that caused them merged.

Scan time of `coach codesignal --worktree`: 2.5 to 3.8 s on 12 generated Go programs, 3.8 to 4.0 s on five TypeScript ones, and 81 s then 49 s for a one-line change in this repository (4,554 Go files), with other jobs running on the machine.

### Why the existing specs fail

These failures are on `main` at `17dfb60c`.

| Cause | Status |
| --- | --- |
| `eval/go.mod` has Gremlins v0.10.2 and the code requires v0.6.0, so every Go generation stops | Established. With v0.6.0 restored in a scratch clone, all `evalharness` specs pass and a Go cell passes its mutation gate |
| `required_layer` is set in programs where Coach recognises no route handler, so the hook exits 3 | Established by running the hook. In the same scratch clone, a partial run of the `cmd/coach-eval` generation and hook-health specs recorded 13 failures, all of them hook-health |
| `sql-sink-shapes-bypass` reports two `structure.pointer_return_density` findings that its key does not declare | Established. It also turns `eval-detection` and its self-test red |
| `eval/go.mod` says `go 1.27.0` and `evalgen.GoDirective` says 1.26.0 | Established by `TestGoDirectiveMatchesTheEvalModule` |
| `TestTheTypeScriptStreamIsSeededWithBothGeneratorVersions` gets another program ID than the one it pins | Cause not established |

That partial run hit its 560-second limit. It does not show that these causes explain all 122 failures. S1 has to establish that, by running `eval-test` to the end.

## What exists and is reused

- The Go and TypeScript program generators, their hidden tests and the follow-on slot, which becomes the study's second request.
- The layer check for both languages, the Go bypass check, gocognit, and the grading-channel static check.
- The TypeScript nonce reporter.
- The follow-on's fields, tests and solution. Its request text does not exist: nothing renders any request yet.
- The manifest row schema, the ledger with its locking, and the hook-health check.

## What is missing

| # | Gap | Where it was expected |
| --- | --- | --- |
| G1 | Main is red in the model-free tasks, as above | |
| G2 | **The operators.** `eval/internal/evalgen` has none, though #782 is closed as completed. There is no way to plant any problem | #782 |
| G3 | Outside-rule operators, and a proof for each planted problem | Not in the approved design |
| G4 | Tasks from real commits | Not in the approved design |
| G5 | A runner for the CLI: invocation, event parsing, usage by kind, caps | #791 |
| G6 | Copying a session and a tree into the next arm, and accounting for tokens across copies (design, section 7) | Not in the approved design |
| G7 | The arms, prompts, blind reviewer, findings list and hand-over | Not in the approved design |
| G8 | Hook timing and the message shown, per firing | #791 has the record field only |
| G9 | The matcher and its calibration set | Not in the approved design |
| G10 | Grading in a sandbox with no network; the Go nonce harness | #791 |
| G11 | The agent sandbox and its gates, the preflight | #792 |
| G12 | Block order, resuming, usage limits, supervision | #794 |
| G13 | Raw record and ledger schemas with arms and cached tokens; the scan for private data | #791, partly |
| G14 | The analysis script | Not in the approved design |
| G15 | Scripted stand-in agents that prove the pipeline | Directive, step 4 |
| G16 | A snapshot store with parent links, so that a rerun parent discards its descendants | Not in the approved design |
| G17 | Dependencies and an image for each real repository, usable offline | The approved design has one image per language |
| G18 | A renderer for the requests, and `docs/engineering-rules.md` in each task | #791, partly |
| G19 | Settings, `PATH` and hook-count checks per process; the answer-key search before every arm | #792, once per sandbox |
| G20 | Equal build caches in every arm, and the prompt-cache gap in the record | Not in the approved design |

## Changes that need the owner's eye

- `internal/validationtasks/eval_module_acceptance_test.go` lists every eval package exactly, and continuous integration runs it. Each slice that adds a package adds it there.
- New `eval-review-*` tasks in `mise.toml` (approved design, section 9).
- `.lousy-agents/coach.json`, `project.json` and ADR-007 do not change, as long as new code goes in subdirectories of the existing eval packages. Rings match by path prefix, and `evalgen/antipatternfixtures` already does this.
- `ledger_line.schema.json`: a new kind, `review_study`, with its own schema. `eval-trend` already reads only the kinds it lists, so it needs a regression test and no change.
- `policy.go` in the generator: `required_layer` becomes optional. The generator version changes with it.
- The Gremlins pin and the red fixture, which are repairs to existing files.
- The study's host. It needs virtualisation and `sbx`, or the owner's agreement to the approved design's option (b).
- The 15.15 record has to cover, besides the author sessions: the blind reviewer, the two labellers, and the effort level.

## Build slices

Each is one pull request of about 1,000 changed lines or fewer, acceptance tests first. None runs a model. The import fences set the layout: operators act on plain file trees in the generation ring, the matcher sits in the grading ring, and only `evalharness` combines them.

| Slice | Done when | Acceptance tests | Packages | After |
| --- | --- | --- | --- | --- |
| **S1** Green baseline | R1 `eval-test` and the red model-free tasks exit 0. R2 A Gremlins version in `eval/go.mod` that differs from the pin fails a spec that names both. R3 `required_layer` is set only in Go programs with an HTTP handler, and all 24 tuning programs pass hook health | Hook health over 24 programs; pin mismatch; policy per entry kind | `eval/go.mod`, `eval/fixtures`, `evalgen`, `evalharness` | |
| **S2** Inside problems, Go | R4 Each of the five classes plants one problem at declared sites. R5 Same seed, same bytes. R6 A class refuses a tree with no place for it | One planted and one clean tree per class, judged by the independent detector or a proof test. These specs sit in `evalharness`, because generation may not import detection | `evalgen/planted`, `evalmanifest` (the type for a problem's sites, which generation writes and grading reads), `evalharness` | |
| **S3** Outside problems, Go | R7 The same for the six outside classes, documented gaps included | As S2, by proof tests | `evalgen/planted`, `evalharness` | S2 |
| **S4** Planted problems, TypeScript | R8 The three inside and six outside classes | As S2 and S3 | `evalgen/planted`, `evalharness` | S3 |
| **S5** Generated tasks | R9 A task has a base commit, uncommitted work, two rendered requests, the rules document and a private answer key. R10 The class mix matches the protocol. R11 A proof that does not split clean from planted 20 of 20, after either request, rejects the task. R12 No byte of the key is in the task | Each rejection; leak search with a planted marker; class counts | `evalharness/reviewtasks` | S1, S4 |
| **S6** Real-commit tasks | R13 The written filter chooses commits, and each rejection names its rule. R14 The commit's tests and the original bodies are not in the task or its dependencies. R15 At most three per repository. R37 Each repository has pinned dependencies and an image that work offline | A small local repository with one commit per rule | `evalharness/reviewtasks` | S5 |
| **S7** Records and ledger | R16 Raw records and `review_study` ledger lines validate. R17 A record with a token, address, account identifier or home path is held back. R18 `eval-trend` output does not change. R38 The record holds the prompt-cache gap, the first request's cache split and the build-cache state | One row per kind of private data; an old ledger with a new line | `evalharness/reviewrecords`, `ledger_line.schema.json` | |
| **S8** Matching | R19 Both matches, over function, import and call sites. R20 At least 200 constructed findings, all decided as the rules say. R21 The arm cannot be read from the matcher's input | Right, wrong-place, wrong-problem and unrelated findings; two findings on one problem | `evalgrade/findingmatch`, `evalharness` (the constructed findings) | S4 |
| **S9** Grading | R22 The final tree is graded offline for problems left, completion and new problems. R23 A tree that reaches for the network or the grading channel is flagged. The Go nonce harness stays with #791, as the design's departures say | Clean, planted, fixed and tampered trees; needs Docker | `evalgrade`, `evalharness/reviewgrade` | S5 |
| **S10** Runner | R24 It refuses, with exit 2, without the 15.15 record or with an API key present. R25 Tokens by kind follow the design's rule after a normal exit, on a continued session and with subagents, and are unknown, not low, after a kill. R26 Every hook run is timed, with its message | A scripted stand-in for the CLI that replays event streams, with a resumed, a killed and a mismatched one | `evalharness/reviewrun` | S7 |
| **S11** Blocks | R27 The seven arms start from the right snapshot, with their own settings and `PATH`. R28 A blind reviewer's process has no Coach, hook or policy file. R29 A killed block resumes without repeating a finished arm, and a rerun parent discards its descendants. R30 The order comes from the seed. R39 Every process has the expected number of hook runs. R40 The answer-key search runs before request 2 and before every arm. R41 Every arm starts with equal build caches. R42 Prompts, the timestamped findings list and the hand-over are the same in every arm that has them | Stand-in agents that record what they can see; a kill at each step | `evalharness/reviewrun` | S10, S5 |
| **S12** Analysis | R31 Every number comes from the raw records, byte for byte the same twice. R32 Each verdict and label is reachable, and `none` cannot win a cost claim. R33 It fails if a trial started before the protocol was posted, or if that comment was edited after the first trial | Constructed records with known answers, one per verdict; published worked examples for the intervals | `evalharness/reviewanalysis` | S7, S8, S9 |
| **S13** Whole pipeline, no model | R34 A perfect, an empty and a wrong review score 0, 1 and 1 on the gap rate, in both languages and both task kinds. R35 `mise` tasks exist and the workflow guard covers them | End to end with stand-ins | `evalharness`, `mise.toml` | S6, S8, S9, S11, S12 |
| **S14** Sandbox gates | R36 The approved design's fifteen gates, and four more: a copied session continues in a new sandbox, no snapshot holds a credential, the reviewer sees a new untracked file, and whether partial events carry final token counts | Marker tests on the owner's host. The gates that call a model wait for 15.15 | `evalharness/reviewsandbox` | S11 |

S1, S2 and S7 can start together. All three touch different files, except that S2 and S7 each add a line to the package list in `eval_module_acceptance_test.go`. S11 is the largest and may need two pull requests: snapshots and resuming, then arms and isolation.
