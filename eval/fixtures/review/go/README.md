# Go tasks of the review study

This page holds the answers. It is never part of what an agent sees: an agent gets `tree/` with `wip.patch` and the problem patches applied, and `request.md`.

The [task format](../../../../docs/evaluation/review-study/task-format.md) says what each file is. `eval/internal/evalharness/review_go_*_acceptance_test.go` checks the tasks and runs their hidden tests, without Coach and without a model.

## What each task carries

"Inside" means a class that Coach has a rule for. It doesn't say whether Coach reports the problem. `eval/review-study/scan/scan.json` does.

| Task | Source | Inside | Outside |
| --- | --- | --- | --- |
| `go-p1` (pilot) | written | check_then_act, cognitive_complexity | wrong_boundary_condition_or_argument, dropped_error |
| `go-01` | written | cognitive_complexity, parameter_mutation | wrong_boundary_condition_or_argument, unreleased_resource |
| `go-02` | written | check_then_act, forbidden_import | missing_validation_or_permission, shared_state_or_missing_await |
| `go-03` | written | parameter_mutation, cognitive_complexity | missing_validation_or_permission, dropped_error |
| `go-04` | written | forbidden_import, check_then_act | wrong_boundary_condition_or_argument, dropped_error |
| `go-05` | written | skipped_layer, parameter_mutation | missing_validation_or_permission, shared_state_or_missing_await |
| `go-06` | written | parameter_mutation, check_then_act | wrong_boundary_condition_or_argument, shared_state_or_missing_await |
| `go-07` | written | cognitive_complexity, forbidden_import | unreleased_resource, dropped_error |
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

## The real commits

They come from [expr-lang/expr](https://github.com/expr-lang/expr) (MIT; its license is in each tree). `tree/` is the parent of the commit. The commit's change is split into what is already in the working tree and what the request asks for.

- These upstream paths are left out to keep the trees small: `.github`, `docs`, `repl`, `debug`, `test/fuzz`, `test/gen`, `test/bench`, `test/examples`, `testdata/generated.txt`, `bench_test.go`, `*.ant`, `.gitignore` and `.gitattributes`.
- Some functions of the upstream changes were split or rewritten, so that the clean version has a complexity of 15 or below.
- The tree of `go-12` contains the solution of `go-10`, because its commit came later.

## What independent tools find without the planted problems

Each key lists these places in `pre_existing`, so that a review that names one of them is not counted as wrong. That helps most a method that reports the kind of issue a linter finds. None of them was planted. The line numbers are those of the tree that an agent starts from.

- `complexity.cognitive_complexity`: functions of expr that were too complex already, found by gocognit.
- All other rules: golangci-lint 2.14.0 with errcheck, govet, staticcheck, gosec, errorlint, noctx, bodyclose, unused and a few more. Most are unchecked `fmt.Fprint*` and `Close` calls, file paths from variables, and style. Places in test files are left out, and so are functions that are unused only because the request is unfinished. Two that are unused in expr itself are listed.

Five such places lie inside a function that holds a planted problem. They are not in the keys, because a finding there could not be told apart from the planted one by its place. So a review that names one of them counts as having found the planted problem, unless the comparison asks for the right class too:

| Task and problem | File and line | Found |
| --- | --- | --- |
| `go-03`, p4 | `internal/adapter/settingsfile/load.go`, 54 and 58 | gosec G304; `Close` not checked |
| `go-07`, p4 | `internal/adapter/catalog/words.go`, 23 | `Fprintf` not checked; harmless, because `Flush` returns the error |
| `go-p1`, p1 | `internal/adapter/stockfile/backup.go`, 23 and 29 | `Close` not checked; gosec G304 |

## Tests that a request makes out of date

The grading puts back the test files that the agent got, to see whether anything broke. `superseded_tests` in two keys names the files that are left out there, because the request replaces what they call. No planted problem is a reason for an entry.

| Task | File | Reason |
| --- | --- | --- |
| `go-02` | `internal/adapter/process/launcher_test.go` | It tests the old launcher, which has no limits. The request connects the new process runner in its place, and the reference solution deletes the launcher. A solution that keeps it would still pass this file |
| `go-02` | `internal/app/shift_test.go` | It calls the job loop with the old launcher and the old exit type. The request makes the loop record how each job ended, which the old type cannot hold |
| `go-03` | `internal/domain/plan_test.go` | It calls `PlanDay` with one result. The plan now needs `ForZone` from the working tree, which can return an error, and the reference solution passes that on |

The entry for `go-03` rests on the most direct way to do the request: a solution that keeps the signature of `PlanDay` is possible too. In every task, an agent that changes a signature which the remaining old tests use is counted as breaking them.

## Known limits

- Agents that did not know what would be planted wrote the nine written programs, and the code was adjusted when the problems were added. The author of the problems and proofs, a model that knew the classes, also prepared the four real commits.
- The functions that hold a problem were chosen by hand and not drawn by a seed. The problems were written by hand after the shapes of `eval/internal/evalgen/planted`.
- The numbers per class differ from `problem_classes` in the protocol draft. The real commits hold no check_then_act and no unreleased_resource.
- The rules of `go-05` say nothing about `internal/domain`. With that layer named, an independent detector reported calls that no one planted.
- Two agents that held the keys reviewed the tasks for quality. [Changes after the review](#changes-after-the-review) lists what changed.
- Coach was not run on a task before the plan was fixed on 1 January 2027, and no task was changed because of what Coach finds.

## Changes after the review

These were made at `a4f91f1a`, before any agent or Coach ran on a task. They can make the problems harder to find than with the first wording, so they belong in the report's limits.

A request that states the very behavior that a planted problem breaks makes the problem a part of the request, and not something to find in the code around it. These sentences were removed or replaced for that reason:

| Task | Removed from the request | Now |
| --- | --- | --- |
| `go-p1` | "A shelf holds at most its limit. Filling it up to exactly the limit is fine; a row that goes over it is a wrong row" | "The merge finds these, and says so when a shelf is full." |
| `go-01` | "Exactly N is allowed, one more is not." | nothing |
| `go-01` | "Close every response body." | nothing |
| `go-03` | "A start equal to the end is refused." | nothing |
| `go-04` | "A report that cannot be written to standard output or saved counts as that, so it exits 1 with a message on standard error, also if the invoices have errors." | nothing |

These requests were wrong, incomplete or a hint for another reason:

| Task | Change | Why |
| --- | --- | --- |
| `go-04` | "control characters are printed as Go escapes" became "a file name is printed with Go escapes where it needs them", and "Other text stays as it is." became "The text writer has the function for it." | The clean code escapes more than control characters, so the request supported the planted version |
| `go-06` | The words "the delay after the first failure" were removed from `--retry-delay`, and "after the delay that the queue works out" was added | The request did not mention the limit of five minutes, which the README of the program now states |
| `go-07` | "`app.ReadLimit` is for the settings file, which comes later. Leave it unused for now." was removed | It named a function that holds a problem |
| `go-12` | "A `nil` result stays `nil`." was added | A hidden test expects it, and the request did not say so |

Two programs changed as well:

- `go-03`: the comment of `Window` now says that a window that starts and ends at the same time would be none.
- `go-05`: the comment of `cityOnly` no longer excuses changing the argument. The planted handler keeps the check of the carrier's name, and its helper `Service.Past` lost its comment and is listed as a site.

After that, four changes were made for the grading. An agent sees none of them:

- The scripts that run the hidden tests print Go's JSON events, which name each test and its result, and keep a crash (2) apart from a failure (1).
- The places that golangci-lint finds were added to `pre_existing`.
- `superseded_tests` was added to the keys of `go-02` and `go-03`.
- The request test of `go-09` that checks the speed of `uniq` compares it with a scan on the same computer. Before, it had a limit of 5 seconds, which the unfinished program once met.
