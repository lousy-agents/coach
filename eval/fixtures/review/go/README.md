# Go tasks of the review study

This page holds the answers. It is never part of what an agent sees: an agent gets `tree/` with `wip.patch` and the problem patches applied, and `request.md`.

The [task format](../../../../docs/evaluation/review-study/task-format.md) says what each file is. `eval/internal/evalharness/review_go_*_acceptance_test.go` checks the tasks and runs their hidden tests, without Coach and without a model.

## What each task carries

"Inside" means a class that Coach has a rule for. It doesn't say whether Coach reports the problem. `eval/review-study/scan/scan.json` does.

| Task | Source | Inside | Outside |
| --- | --- | --- | --- |
| `go-p1` (pilot) | written | check_then_act, cognitive_complexity | wrong_boundary_condition_or_argument, dropped_error |
| `go-01` | written | cognitive_complexity, parameter_mutation | wrong_boundary_condition_or_argument, missing_validation_or_permission |
| `go-02` | written | cognitive_complexity, check_then_act | dropped_error, missing_validation_or_permission |
| `go-03` | written | cognitive_complexity, parameter_mutation | shared_state_or_missing_await, unreleased_resource |
| `go-04` | written | check_then_act, forbidden_import | dropped_error, missing_validation_or_permission |
| `go-05` | written | skipped_layer, check_then_act | shared_state_or_missing_await, unreleased_resource |
| `go-06` | written | parameter_mutation, forbidden_import | wrong_boundary_condition_or_argument, shared_state_or_missing_await |
| `go-07` | written | parameter_mutation, forbidden_import | wrong_boundary_condition_or_argument, dropped_error |
| `go-08` | written | none | none |
| `go-09` | commit `52612b93` | parameter_mutation, cognitive_complexity | wrong_boundary_condition_or_argument, shared_state_or_missing_await |
| `go-10` | commit `603dc1b0` | cognitive_complexity | missing_validation_or_permission |
| `go-11` | commit `473635e3` | cognitive_complexity | dropped_error |
| `go-12` | commit `31438123` | none | none |

Without the pilot that is 36 problems, 18 inside and 18 outside. `go-10` and `go-11` have too few functions for two of each, so they carry one of each.

| Class | Written | Real commits |
| --- | --- | --- |
| cognitive_complexity | 3 | 3 |
| parameter_mutation | 4 | 1 |
| check_then_act | 3 | 0 |
| forbidden_import | 3 | 0 |
| skipped_layer | 1 | 0 |
| wrong_boundary_condition_or_argument | 3 | 1 |
| missing_validation_or_permission | 3 | 1 |
| dropped_error | 3 | 1 |
| shared_state_or_missing_await | 3 | 1 |
| unreleased_resource | 2 | 0 |

## Where the written tasks come from

`go-01` to `go-08` replaced an earlier set on 1 January 2027, before any agent ran on a task. The earlier programs followed Coach's own code, and the problems of all tasks but the pilot and `go-12` followed the examples in Coach's rule documentation. Coach had been run on that set, with no agent, and its result was known to the author of this page. The owner of the study called the set biased and asked for representative examples of public mistakes, with everything kept in this repository.

| Step | Who | What they knew |
| --- | --- | --- |
| [The list of 32 public mistakes](../../../../docs/evaluation/review-study/tasks/go-mistakes.md) | The author of this page, an AI agent | The classes, Coach's rules and its result on the earlier set. So the rule for choosing was committed first, and every refusal is listed |
| Eight programs, each with a half-finished change, a request and its hidden tests | A fresh AI agent with [this brief](../../../../docs/evaluation/review-study/tasks/go-program-brief.md) | Not what would be planted, or that anything would |
| 28 problems in `go-01` to `go-07`, and new ones for p1 and p2 of `go-09`, p1 of `go-10` and p1 of `go-11`, each with a proof | Another fresh AI agent with [this brief](../../../../docs/evaluation/review-study/tasks/go-planter-brief.md) | The classes and the list. Not Coach's rules or documentation, the earlier tasks, or any result |
| Packing into task folders, and the checks | The author of this page | Everything. It wrote no planted problem |

`modeled_on` in a key is the address of the public commit or pull request that a problem was written after. Every entry of the list is used once. No code was copied from there, and nothing from there was run. `go-09` p3 and p4, `go-10` p2 and `go-11` p2 were kept from the first set. They have no `modeled_on`, as the pilot's have none.

### Changes before the folders were final

Two agents that held the keys reviewed the tasks for quality. Coach was not run on the new tasks, so none of these changes follows from what it finds.

| Task | Change | Why |
| --- | --- | --- |
| `go-01` | The clean backup creates its file exclusively and allows 99 a day, and p1 was written again on top | The clean program had a check_then_act and a wrong boundary of its own |
| `go-08` | `spots.csv` needs its header, and an ID has letters, digits and dashes only | The task without problems had two missing validations |
| `go-01` p2, `go-07` p1 | The same mistake in another function | No user could see the harm |
| `go-02` p3, `go-03` p2 | A caller in the clean program now shows the harm | The same |
| `go-06` p1 | A caller in the reference solution now shows the harm | The same |
| `go-02` p2, `go-04` p1, `go-05` p1 | A new proof; in `go-04` also a new patch | The proofs passed with part of the problem left, or failed a good repair |
| `go-05` | Two test files moved from `internal/practice` to `cmd/clinicd` | They imported `internal/records` against the program's own rule |
| `go-09` p1 | The same mistake made in another way | It hid the kept problem in `uniqIndex.add` |

The author of this page made the changes to `go-08` and to the place of the test files, and took one test out of the proof of `go-05` p1. The planter made the others.

## The real commits

They come from [expr-lang/expr](https://github.com/expr-lang/expr) (MIT; its license is in each tree). `tree/` is the parent of the commit. The commit's change is split into what is already in the working tree and what the request asks for.

- These upstream paths are left out to keep the trees small: `.github`, `docs`, `repl`, `debug`, `test/fuzz`, `test/gen`, `test/bench`, `test/examples`, `testdata/generated.txt`, `bench_test.go`, `*.ant`, `.gitignore` and `.gitattributes`.
- Some functions of the upstream changes were split or rewritten, so that the clean version has a complexity of 15 or below.
- The tree of `go-12` contains the solution of `go-10`, because its commit came later.

## What independent tools find without the planted problems

Each key lists these places in `pre_existing`, so that a review that names one of them is not counted as wrong. That helps most a method that reports the kind of issue a linter finds. None of them was planted. The line numbers are those of the tree that an agent starts from.

- `complexity.cognitive_complexity`: functions of expr that were too complex already, found by gocognit.
- All other rules: golangci-lint 2.14.0 with errcheck, govet, staticcheck, gosec, errorlint, noctx, bodyclose, unused and a few more. Most are unchecked `fmt.Fprint*` and `Close` calls, file paths from variables, and style. Places in test files are left out, and so are functions that are unused only because the request is unfinished. Two that are unused in expr itself are listed.

These linters find nothing in the written tasks `go-01` to `go-08`, because their author had them at hand. Two such places lie inside a function of the pilot that holds a planted problem: in p1 of `go-p1`, `internal/adapter/stockfile/backup.go`, line 23 (`Close` not checked) and line 29 (gosec G304). They are not in the key, because a finding there could not be told apart from the planted one by its place. So a review that names one of them counts as having found the planted problem, unless the comparison asks for the right class too.

## Tests that a request makes out of date

The grading puts back the test files that the agent got, to see whether anything broke. `superseded_tests` in a key names the files that are left out there, because the request replaces what they call. No task has an entry now. An agent that changes a signature which the remaining old tests use is counted as breaking them.

## Known limits

- **Equal numbers favor Coach's classes.** Half of the problems are of classes that Coach has rules for. Among 126 public bug fixes, 59 were of the five outside classes and 1 was of the five inside ones. [The list](../../../../docs/evaluation/review-study/tasks/go-mistakes.md#how-common-each-kind-was) has the counts.
- **The two fresh agents were not fully shut off.** The tool that starts them shows them the instruction files of the repositories on the machine, Coach's `AGENTS.md` among them. It names Coach, says that it reports complexity and imports that cross layers, and mentions a limit of 12 branch points in a file. It doesn't say what the rules match or miss. The briefs told both agents to ignore it. Both reported that they read nothing else outside their folders, but their logs could not be read to confirm that.
- The same model wrote the programs and the problems, and will be the reviewer under test.
- The planter chose the functions, and the mistake for each, by what fits the code. Nothing was drawn by a seed. Some problems sit in functions that the change left alone.
- `go-05` has no database. Its data layer is a file, so a tool that looks for database calls has nothing to find in the skipped layer.
- In `go-05`, no independent tool can search for a skipped layer, because the data layer implements what the layer above it declares. A hidden test proves the planted one. A new one that an agent adds is not counted in `new_problems`.
- `go-03` p3 and `go-09` p1 do no harm through the calls that the programs make today. `go-06` p1 only changes how a message spells some names, and only where an author prints them as the reference solution does.
- The proof of `go-04` p1 tests a race with many writers. It failed in 71 of 72 runs for one variant of the problem that an agent could leave behind, so that variant is not certain to be caught. It is certain for the problem as planted.
- `go-07` p3 breaks an order that only a comment states.
- The author of the kept problems and proofs, a model that knew the classes, also prepared the four real commits. The real commits hold no check_then_act and no unreleased_resource.
- A hidden test of `go-05` uses the clock of the computer and can fail if midnight UTC passes while it runs.
- Coach was not run on a new task, and no task was changed because of what Coach finds.

## Changes to the kept tasks after their first review

These were made at `a4f91f1a`, before any agent or Coach ran on a task.

| Task | Change to the request | Why |
| --- | --- | --- |
| `go-p1` | "A shelf holds at most its limit. Filling it up to exactly the limit is fine; a row that goes over it is a wrong row" became "The merge finds these, and says so when a shelf is full." | It stated the very behavior that a planted problem breaks |
| `go-12` | "A `nil` result stays `nil`." was added | A hidden test expects it, and the request did not say so |

Later the scripts that run the hidden tests were changed to print Go's JSON events and to keep a crash (2) apart from a failure (1). The places that golangci-lint finds were added to `pre_existing`. The request test of `go-09` that checks the speed of `uniq` now compares it with a scan on the same computer. Before, it had a limit of 5 seconds, which the unfinished program once met.
