# Real mistakes that the Go tasks are modeled on

The first eight Go tasks were modeled on Coach's own code, and their planted problems followed the examples in Coach's rule documentation. Both favor Coach. They are replaced: new programs, with problems modeled on mistakes that were made and fixed in public Go projects with no tie to Coach. The owner asked for this on 1 January 2027: representative examples of public mistakes, and everything that the study uses kept in this repository.

This page first fixes how the mistakes are chosen. It was committed before any mistake was looked at. (An earlier plan, to adapt whole commits of outside projects, was dropped before anything was built. It is in Git's history, up to `2beac787`.)

## Where they come from

The main source is [GoBug](https://github.com/ecylmz/go-bug-collector) (CC BY 4.0) at `46b5d7d793a2dc311f51ba72bb836234f41588a4`: pull requests that the maintainers of 16 Go projects labeled as bug fixes, in `commit_data/*/bug_prs.json.gz`. None of the 16 belongs to Coach's owner. Before this rule was written, only the names of the projects, the number of pull requests and the names of the fields were read.

## The sample

1. In each project, merged pull requests are ordered by the SHA-256 of `go-mistakes-1:` and the pull request's address.
2. A pull request qualifies if it changes 2 to 120 lines, added and removed together, in one to four Go files that are not tests, generated or vendored.
3. The first eight that qualify in each project are read: title, text and diff. That is up to 128.
4. Each gets one kind from the list below, or `other`, or `unclear`. The kind is that of the mistake that was fixed, whatever its shape.
5. The share of each kind in this sample is reported as how common it seems. It says nothing exact: maintainers label few design problems as bugs.

## The kinds and how many are needed

The numbers keep the counts of the tasks that are replaced: 28 problems in `go-01` to `go-07`, and four to replant in `go-09` to `go-11`.

| Kind | Needed |
| --- | --- |
| `cognitive_complexity` | 6 |
| `parameter_mutation` | 5 |
| `check_then_act`, on files | 3 |
| `forbidden_import` | 3 |
| `skipped_layer` | 1 |
| `wrong_boundary_condition_or_argument` | 3 |
| `dropped_error` | 3 |
| `missing_validation_or_permission` | 3 |
| `shared_state_or_missing_await` | 3 |
| `unreleased_resource` | 2 |

For each kind, the first confirmed entries in the order of their hash are taken, from different projects as long as there are any. An entry is refused only if the diff doesn't show the mistake, if it can't be written in a small program that uses only the standard library, or if it repeats the shape of one already taken. Every refusal is listed with its reason.

## When the sample has too few

Bug labels seldom name design problems. So the missing entries come from a search by words, in this order, with the hits again in the order of their hash:

1. titles and texts of all pull requests in GoBug;
2. commit messages of the 16 GoBug projects, and of the unrelated public projects that the dropped plan had listed.

| Kind | Words |
| --- | --- |
| `cognitive_complexity` | `cognitive complexity`, `gocognit`, `gocyclo`, `cyclomatic`, `reduce complexity`, `reduce nesting` |
| `parameter_mutation` | `mutat`, `modifies the input`, `modify the input`, `caller's slice`, `caller's map`, `defensive copy`, `aliasing` |
| `check_then_act` | `toctou`, `time-of-check`, `o_excl`, `race` together with `file` and `exist` or `stat` |
| `forbidden_import` | `depguard`, `should not import`, `must not import`, `shouldn't import`, `remove import of`, `layering` |
| `skipped_layer` | `service layer`, `bypass` together with `service`, `move` together with `to service` |
| others | the kind's own words, if the sample has too few |

## What is not a reason

No entry is taken or refused because of what Coach would find. Coach is not run on any entry, program or task. The agent that makes this list knows the study's problem classes and some of Coach's results on the old tasks, so it follows the order above and writes down what it refuses.

No code is copied. An entry says in words what went wrong.
