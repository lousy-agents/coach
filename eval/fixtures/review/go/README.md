# Go tasks of the review study

This page holds the answers. It is never part of what an agent sees: an agent gets `tree/` with `wip.patch` and the problem patches applied, and `request.md`.

The [task format](../../../../docs/evaluation/review-study/task-format.md) says what each file is. `eval/internal/evalharness/review_go_*_acceptance_test.go` checks the tasks and runs their hidden tests, without Coach and without a model.

## What each task carries

"Inside" means a class that Coach has a rule for. It doesn't say whether Coach reports the problem: that was not tried.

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
- Complex functions that the project already had are listed in `pre_existing` in each key, and are not planted problems.
- The tree of `go-12` contains the solution of `go-10`, because its commit came later.

## Known limits

- Agents that did not know what would be planted wrote the nine written programs, and the code was adjusted when the problems were added. The author of the problems and proofs, a model that knew the classes, also prepared the four real commits.
- The functions that hold a problem were chosen by hand and not drawn by a seed. The problems were written by hand after the shapes of `eval/internal/evalgen/planted`.
- The numbers per class differ from `problem_classes` in the protocol draft. The real commits hold no check_then_act and no unreleased_resource.
- The rules of `go-05` say nothing about `internal/domain`. With that layer named, an independent detector reported calls that no one planted.
- Two agents that held the keys reviewed the tasks for quality. Some requests asked for the very behavior that a problem breaks, and those sentences were removed. The code's comments still state that behavior.
- Coach was never run on a task, and no task was changed because of what Coach finds.
