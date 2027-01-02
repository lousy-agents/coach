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

- The Go and TypeScript program generators, their hidden tests and the follow-on slot, which the study no longer needs.
- The layer check for both languages, the Go bypass check, gocognit, and the grading-channel static check.
- The TypeScript nonce reporter.
- The request's fields. Its text does not exist: nothing renders any request yet.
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
| G16 | A block that breaks starts again whole, so finished blocks have to be told from broken ones | #794, partly |
| G17 | Dependencies and an image for each of ten real repositories, usable offline | The approved design has one image per language |
| G18 | A renderer for the requests, and `docs/engineering-rules.md` in each task | #791, partly |
| G19 | Settings, `PATH` and hook-count checks per process; the answer-key search before every arm | #792, once per sandbox |
| G20 | Equal build caches in every arm, and the prompt-cache gap in the record | Not in the approved design |
| G21 | A kit that lets someone outside repeat the numbers, the grading or part of the runs, and new tasks from a new seed | Not in the approved design |

## Changes that need the owner's eye

- `internal/validationtasks/eval_module_acceptance_test.go` lists every eval package exactly, and continuous integration runs it. Each slice that adds a package adds it there.
- New `eval-review-*` tasks in `mise.toml` (approved design, section 9).
- `.lousy-agents/coach.json`, `project.json` and ADR-007 do not change, as long as new code goes in subdirectories of the existing eval packages. Rings match by path prefix, and `evalgen/antipatternfixtures` already does this.
- `ledger_line.schema.json`: a new kind, `review_study`, with its own schema. `eval-trend` already reads only the kinds it lists, so it needs a regression test and no change.
- `policy.go` in the generator: `required_layer` becomes optional. The generator version changes with it.
- The Gremlins pin and the red fixture, which are repairs to existing files.
- The study's host: the owner's computer with plain Docker, the approved design's option (b), agreed on 2026-12-31.
- The 15.15 record has to cover, besides the author sessions: the blind reviewer, the two labellers, and the effort level.

## Build slices

Each is one pull request of about 1,000 changed lines or fewer, acceptance tests first. None runs a model. The import fences set the layout: operators act on plain file trees in the generation ring, the matcher sits in the grading ring, and only `evalharness` combines them.

The 24-hour plan of 2026-12-31 merges the slices into five pieces of work that go on at the same time, one builder each. The done items keep their numbers.

| Work | Slices |
| --- | --- |
| Go tasks, synthetic and real | S2, S3, S5, S6 |
| TypeScript tasks, synthetic and real | S4, S5, S6 |
| Records, runner, blocks, sandbox | S7, S10, S11, S14 |
| Repairs, matching, grading | S1, S8, S9 |
| Analysis, report, rerun page | S12, S13 |

[`task-format.md`](task-format.md) is what joins them. "Against the first plan" says what the resizes did to each slice.

| Slice | Issue | Done when | Acceptance tests | Packages | After | Against the first plan |
| --- | --- | --- | --- | --- | --- | --- |
| **S1** Green baseline | #1570 | R1 `eval-test` and the red model-free tasks exit 0. R2 A Gremlins version in `eval/go.mod` that differs from the pin fails a spec that names both. R3 `required_layer` is set only in Go programs with an HTTP handler, and all 24 tuning programs pass hook health | Hook health over 24 programs; pin mismatch; policy per entry kind | `eval/go.mod`, `eval/fixtures`, `evalgen`, `evalharness` |  | Keep. Nothing can be generated for Go without it |
| **S2** Inside problems, Go | #1571 | R4 Each of the five classes plants one problem at declared sites, and never in a function already used by another. R5 Same seed, same bytes. R6 A class refuses a tree with no place for it | One planted and one clean tree per class, judged by the independent detector or a proof test; four problems in one tree. These specs sit in `evalharness`, because generation may not import detection | `evalgen/planted`, `evalmanifest` (the type for a problem's sites, which generation writes and grading reads), `evalharness` |  | Keep. One more rule: four problems share a tree |
| **S3** Outside problems, Go | #1572 | R7 The same for the five outside classes | As S2, by proof tests | `evalgen/planted`, `evalharness` | S2 | Shrink. Five classes, not six |
| **S4** Planted problems, TypeScript | #1573 | R8 The three inside and five outside classes | As S2 and S3 | `evalgen/planted`, `evalharness` | S3 | Shrink. Five outside classes, not six |
| **S5** Generated tasks | #1574 | R9 Each synthetic task has the files that `task-format.md` lists: a base commit, uncommitted work with four planted problems or none, one request, the rules document and a private answer key. R10 The class mix matches the protocol. R11 A proof that does not split clean from planted 20 of 20 rejects the task. R12 No byte of the key is in the task | Each rejection; leak search with a planted marker; class counts | `evalharness/reviewtasks` | S1, S4 | Changed. Eight synthetic tasks a language, modeled on past work and written by hand, instead of generated programs |
| **S6** Real-commit tasks | #1575 | R13 The project and the commits are chosen by written rules, and each rejection names its rule. R14 The commit's tests and the original body are not in the task or its dependencies. R15 One project, unrelated to this one and its owner. R37 It has pinned dependencies and an image that work offline | A small local repository with one commit per rule | `evalharness/reviewtasks` | S5 | Shrink. Go only, one repository and four tasks, because a package install for TypeScript was not permitted. Dropped if not ready at 05:00 UTC, and then the scope says so |
| **S7** Records and ledger | #1576 | R16 Raw records, with a repeat number and separate cached and uncached tokens, and `review_study` ledger lines validate. R17 A record with a token, address, account identifier or home path is held back. R18 `eval-trend` output does not change. R38 The record holds the prompt-cache gap | One row per kind of private data; an old ledger with a new line | `evalharness/reviewrecords`, `ledger_line.schema.json` |  | Shrink. No first-request cache split, build-cache state or parent links |
| **S8** Matching | #1577 | R19 Both matches, over function, import and call sites. R20 Constructed findings, one or more per rule and per kind of site, are decided as the rules say. R21 The arm cannot be read from the matcher's input. R43 A blinded sample of 50 is drawn evenly from the arms, and its labels give the error and the corrected gap rates | Right, wrong-place, wrong-problem and unrelated findings; two findings on one problem; a sample with known errors | `evalgrade/findingmatch`, `evalharness` (the constructed findings) | S4 | Shrink. No fixed 200 cases, no accuracy gate, 50 labels and not 450 |
| **S9** Grading | #1578 | R22 The final tree is graded offline for problems left and completion. R23 A tree that reaches for the network or the grading channel is flagged by the existing static check | Clean, planted, fixed and tampered trees; needs Docker | `evalgrade`, `evalharness/reviewgrade` | S5 | Shrink. One request to grade. The Go nonce harness stays with #791 |
| **S10** Runner | #1579 | R24 It refuses, with exit 2, without a 15.15 record for the account in use or with an API key present. R25 Tokens by kind follow the design's rule after a normal exit, on a continued session and with subagents, and are unknown, not low, after a kill. R26 Every hook run is timed, with its message | A scripted stand-in for the CLI that replays event streams, with a resumed, a killed and a mismatched one | `evalharness/reviewrun` | S7 | Keep. Every number depends on it |
| **S11** Blocks | #1580 | R27 The arms start from the right session copy, with their own settings and `PATH`. R28 A blind reviewer's process has no Coach, hook or policy file. R29 A finished block never runs again; a broken one starts again whole, at most five times, and is listed. R30 The order comes from the seed. R39 Every process has the expected number of hook runs. R40 The answer-key search runs before every arm. R41 Every arm starts with equal build caches. R42 Prompts, the timestamped findings list and the hand-over are the same in every arm that has them. R44 The number of tasks and the set of arms come from the protocol. R50 After the pilot it waits for a frozen protocol that passes the five checks in `host-and-release.md`, and it runs nothing else that it fetches | Stand-in agents that record what they can see; a kill in the middle of a block | `evalharness/reviewrun` | S10, S5 | Shrink. Six arms, no snapshot store; one pull request, not two |
| **S12** Analysis | #1581 | R31 Every number comes from the raw records, byte for byte the same twice. R32 The three primary claims get their label from intervals corrected within the experiment, each label is reachable, and every comparison prints its numbers. R33 It fails if a trial started before the protocol was posted, or if that comment was edited after the first trial. R45 A task without a measurement is left out of that claim and listed | Constructed records with known answers, one per label; a published worked example for the interval | `evalharness/reviewanalysis` | S7, S8, S9 | Shrink. Student's t over tasks, 12 labels, no power gates. A report page comes with it |
| **S13** Whole pipeline and rerun kit | #1582 | R34 A perfect, an empty and a wrong review score 0, 1 and 1 on the gap rate, in both languages and both task kinds. R35 `mise` tasks exist and the workflow guard covers them. R46 `REPRODUCE.md` repeats the numbers and the grading with no model, and someone who did not build the harness follows it successfully. R47 One command reruns one task and prints each result beside the published one. R48 `REPRODUCE.md` says how to add tasks and run them under the same protocol. R49 Every answer key has the marker string. R51 The report has a version that needs no agent run, with what Coach finds and misses by itself. R52 One chart can stand alone, with its sample size and ranges in the image. R53 Every agent is told a budget, which the pilot can enlarge for all arms at once. R54 A second gap rate weights each kind by how often it was fixed as a bug, and a verdict needs it not to point the other way. R55 Each experiment counts the problems found by both, by one alone and by neither, without a verdict. R56 The same counts, and those of the scan, are split by what it takes to find a problem | End to end with stand-ins; the kit run from a clean clone | `evalharness`, `mise.toml`, `docs/evaluation/review-study` | S6, S8, S9, S11, S12 | Changed. Now carries reproduction by outsiders |
| **S14** Sandbox gates | #1583 | R36 The gates of the approved design that apply to the sandbox the owner chooses, and four more: a copied session continues in a new sandbox, no copy holds a credential, the reviewer sees a new untracked file, and whether partial events carry final token counts | Marker tests on the owner's host. The gates that call a model wait for 15.15 | `evalharness/reviewsandbox` | S11 | Shrink. Under plain Docker, only the gates that apply to it |
| **Revision 2** | #1603 | R53 Each agent is told the protocol's steps and stopped at its turns and tokens. The pilot, pooled over all arms, can make the budget larger once, and the report gives the counts. R54 A second gap rate weighs each kind as among real bug fixes, and no verdict stands against it. R55 Each experiment counts the problems found by both, only one or neither. R56 The same by what it takes to find a problem, with labels that are fixed by a hash. R57 No run starts with a permission below the larger budget, or after the protocol's last start. R58 Tasks without planted problems come last. R59 Records and labels have their times in UTC in every time zone. R60 The report and the chart lead with the number of planted problems that the author had fixed before any review, and say that less time is then no win by itself. R61 Every task of the study gives records that fit the schema | Specs in `reviewhost`, `reviewrun`, `reviewanalysis` and `studyreport` |

The parent issue is #1569. S1, S2 and S7 can start together. All three touch different files, except that S2 and S7 each add a line to the package list in `eval_module_acceptance_test.go`.
