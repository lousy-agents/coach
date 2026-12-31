# What the harness has, and what this study still needs

Checked at `main` = `17dfb60c` on 2026-12-31, in a Linux container with 4 processors, no `/dev/kvm` and no `sbx`.

## Model-free tasks, as run

| Task | Result | What it means |
| --- | --- | --- |
| `eval-antipatterns` | Exit 1: 18 pass, 1 fails, 5 known misses | `sql-sink-shapes-bypass` reports two `structure.pointer_return_density` findings that its `expect.json` does not declare |
| `eval-detection` | Exit 1, the same fixture | 11 of 12 rules covered; `structure.react_component_orchestration_density` is a known miss |
| `eval-detection-selftest` | Exit 1: "the baseline is not green" | Blocked by the same fixture, so no mutation was tested |
| `eval-generate -- --tuning --language typescript` | Exit 0, 12 programs | Works |
| `eval-generate -- --tuning` (Go) | Exit 2 | `eval/go.mod` has Gremlins v0.10.2, but the code requires v0.6.0. Works with `--no-mutation`, which the held-out panel refuses |
| `eval-hook-health` | Exit 2 through the task, because Go generation fails. Run directly: 4 of 12 Go programs pass, 0 of 12 TypeScript | On the other 20 the hook reports an incomplete review: the policy sets `required_layer` and no route handler is recognised |
| `eval-patterns -- --clone coach-self=<path>` | Exit 2 through the task: the argument does not reach the first command (mise 2026.9.5). Exit 0 run directly | Not needed by this study |
| `eval-test` | Running when this was written; see the next revision | |
| `eval-compare`, `eval-trend` | Not run | They need two finished agent runs. There are none |
| `eval-census`, `eval-history` | Not run | They append to the committed ledger as part of a restamp, and this study does not use them |
| `eval-fresh-clone` | Not run | It clones other repositories, which this environment may not read |

Continuous integration never runs the eval module's specs, so nothing flagged these failures when the changes that caused them merged.

Scan time of `coach codesignal --worktree`: 2.5 to 3.8 s on 12 generated Go programs, 3.8 to 4.0 s on five TypeScript ones, and 81 s then 49 s for a one-line change in this repository (4,554 Go files), with other jobs running on the machine.

## What exists and is reused

- The Go and TypeScript program generators, their hidden tests and the follow-on request, which becomes the study's second request.
- The layer check for both languages, the Go bypass check, gocognit, and the grading-channel static check.
- The TypeScript nonce reporter.
- The manifest row schema, the ledger with its locking, and the hook-health check.

## What is missing

| # | Gap | Where it was expected |
| --- | --- | --- |
| G1 | Main is red in the model-free tasks, as above | |
| G2 | **The operators.** `eval/internal/evalgen` has none, though #782 is closed as completed. There is no way to plant any problem | #782 |
| G3 | Outside-rule operators, and a proof for each planted problem | Not in the approved design |
| G4 | Tasks from real commits | Not in the approved design |
| G5 | A runner for the CLI: invocation, event parsing, usage by kind, caps | #791 |
| G6 | Copying a session and a tree into the next arm, and subtracting the copied totals | Not in the approved design |
| G7 | The arms, prompts, blind reviewer, findings list and hand-over | Not in the approved design |
| G8 | Hook timing and the message shown, per firing | #791 has the record field only |
| G9 | The matcher and its calibration set | Not in the approved design |
| G10 | Grading in a sandbox with no network; the Go nonce harness | #791 |
| G11 | The agent sandbox and its gates, the preflight | #792 |
| G12 | Block order, resuming, usage limits, supervision | #794 |
| G13 | Raw record and ledger schemas with arms and cached tokens; the scan for private data | #791, partly |
| G14 | The analysis script | Not in the approved design |
| G15 | Scripted stand-in agents that prove the pipeline | Directive, step 4 |

## Changes that need the owner's eye

- New `eval-review-*` tasks in `mise.toml` (approved design, section 9).
- `.lousy-agents/coach.json`, `project.json` and ADR-007, if new packages get a ring. The slices below avoid it where they can by using the existing rings' packages.
- `ledger_line.schema.json`: a new kind, `review_study`, with its own schema. `eval-trend` has to skip it.
- `policy.go` in the generator: `required_layer` becomes optional. The generator version changes with it.
- The Gremlins pin and the red fixture, which are repairs to existing files.
