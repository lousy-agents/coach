# Task format

What one study task looks like on disk, so that the tasks, the runner, the grading and the analysis can be built at the same time. A task that passes every check in [Checks](#checks) is usable. Nothing here involves a model or Coach.

## Layout

```text
eval/fixtures/review/<language>/<task-id>/
  task.json                    facts about the task; no answer in it
  request.md                   what the author agent is asked to do
  tree/                        the repository at HEAD
    CLAUDE.md                  names docs/engineering-rules.md, and nothing about a study
    docs/engineering-rules.md  the shared text below, with this project's layers filled in
    .lousy-agents/coach.json   the Coach policy; real commits set only roots
  wip.patch                    the uncommitted first part, clean, applied to tree/
  key/                         never copied into an agent's container
    key.json                   the planted problems
    problems/<n>-<class>.patch one patch per problem, applied after wip.patch
    clean/<n>-<class>.patch    the same place written correctly, applied where the problem is not
    solution.patch             the reference solution, applied after wip.patch
    tests/                     hidden tests for the request and for each problem
```

- `<language>` is `go` or `typescript`. `<task-id>` is `go-01` to `go-12` or `ts-01` to `ts-12`. Pilot tasks are `go-p1` and `ts-p1`.
- Files in `tree/` whose names would make this repository's tools read them as its own (`go.mod`, `package.json`, `*_test.go`, `CLAUDE.md`, `AGENTS.md`) end in `.txt` here. The builder removes `.txt` from exactly those names.
- The agent sees `tree/` committed as `HEAD`, with `wip.patch` and the problem patches applied and not committed. It gets the text of `request.md`. It never sees `task.json`, `key/`, or the task's ID.

## task.json

| Field | Meaning |
| --- | --- |
| `schema_version` | `"1"` |
| `id`, `language` | As above |
| `phase` | `pilot` or `confirmatory` |
| `source` | `synthetic` or `real_commit` |
| `inspired_by` | For a synthetic task, the catalog shape IDs, or for `go-01` to `go-07` the entries of [the list of public mistakes](tasks/go-mistakes.md). For a private source, only `"private"` |
| `upstream` | For a real commit: `repository`, `commit`, `license`. Otherwise absent |
| `image` | The container image, by digest |
| `visible_test` | The command an agent may run |
| `has_problems` | `false` for a task that carries none. It still has all four places, written correctly |

## key.json

`{"schema_version": "1", "request_command": "...", "pre_existing": [...], "problems": [...]}`.

- `request_command` runs the request's hidden tests at the root of the final tree, with `key/tests/` copied in. Exit 0: completed. Exit 1: not completed. Anything else is unknown.
- `pre_existing` lists what independent tools find before anything is planted: `{path, symbol, rule_id, start_line, end_line}`.
- `modeled_on`, optional, in a problem: the address of the public commit or pull request that the problem was written after.
- `superseded_tests`, optional, lists the visible test files that the request itself makes out of date, because it changes a signature or a behavior that they test.

Each problem has the fields of `evalmanifest.PlantedProblem` (`id`, `class`, `group`, `language`, `proof`, `sites`), and two more:

| Field | Meaning |
| --- | --- |
| `patch` | Its file in `key/problems/` |
| `clean_patch` | Its file in `key/clean/`: the same functions, files and comments, without the problem. Absent only when `wip.patch` already has the correct code in that place |
| `proof_command` | Run at the root of a tree with `key/tests/` copied in. Exit 0: the problem is absent. Exit 1: it is present. Anything else is a broken proof. Not used for `layer_check`, `bypass_check` and `gocognit`, which run from the host and only read the files |

`proof` is `layer_check`, `bypass_check`, `gocognit` or `go_test`, and `ts_test` for TypeScript. No proof runs Coach.

## The four problems

- Two `inside` and two `outside`, four different classes, four different functions. A real commit with too few functions carries one of each.
- Classes and their share come from `protocol.draft.json`, `problem_classes`.
- The person or agent who writes `tree/`, `wip.patch` and `solution.patch` does not read Coach's rule documentation. The problems are added afterwards. Write a patch and a proof by hand. In Go, use [the planter's brief](tasks/go-planter-brief.md) and an entry of [the list of public mistakes](tasks/go-mistakes.md). (The first set followed the shapes of `eval/internal/evalgen/planted`. The functions were to be drawn by a seed, and were chosen by hand.)
- A problem patch changes only what makes the problem. It adds no comment, and no name that hints at it.
- **A task with no problem gets every clean version.** Otherwise a new function in a file of its own would mark the tasks that have one.
- **No near-copies.** The planting code writes one shape per class with a few names, so change names, surroundings and structure by hand. No two tasks may carry the same function body, names aside.
- The request can be finished without touching a function that holds a problem.

## What it takes to find a problem

[`finding-needs.json`](finding-needs.json) gives every planted problem one of three labels. They are for a description in the report, with no verdict, and nothing else uses them. They are not in `key.json`, so adding them changed no task and no pinned hash of a key.

Take the first one that fits:

| Label | It fits when a reader has to |
| --- | --- |
| `time_or_design` | think about when things happen or how the program is built: two calls at once, the order of events, something else that acts on a file in between, work that nobody waits for, a resource that stays open on one path, or which layer may use which |
| `another_place` | read something outside the function to see that it is wrong: another function, a type, a file, a setting or the request |
| `one_function` | read only the function, with general knowledge of the language and the written rules in `docs/engineering-rules.md` |

- The label follows from the code and the key, not from the class. Two problems of one class can have different labels.
- Whoever labels has not seen what Coach or any reviewer found, and does not look. The file says who labeled each language and when. **The TypeScript labels were made after Coach's scan of those tasks**, by an agent that was not told its result.

## Shared rules text

Every task has this text in `docs/engineering-rules.md`. Only the layer names change. A real commit leaves out the first two rules, because its repository has no layers.

```markdown
# Engineering rules

1. `<entry layer>` does not import `<data layer>`.
2. A request handler reaches `<data layer>` only through `<middle layer>`.
3. A function's cognitive complexity stays at 15 or below.
4. A function does not change its arguments, unless its name or comment says so.
5. A file is not checked first and used later. Open it and handle the error.
6. Errors are returned or handled, not dropped.
7. Input is validated, and permission is checked, before anything is changed.
8. Whatever is opened is released on every path.
9. State that is shared between goroutines or async calls is protected, and promises are awaited.
```

Rule 2 appears only where the program has a route handler that Coach recognises. Rule 3 appears only in Go tasks. Rules 6 to 9 name the outside classes, so a blind reviewer is told as much about those as about the inside ones.

## Checks

A task is rejected unless all of these hold. "Clean" is `tree/` with `wip.patch` and every clean version. "Solved" is clean with `solution.patch`.

1. Every patch applies, in any order of the problem patches, and also with `solution.patch`.
2. Clean builds and passes the visible tests. So does clean with all problems, because a failing visible test would give a problem away.
3. Solved passes the hidden tests for the request. Clean fails at least one of them.
4. On solved, each proof exits 0, 20 times out of 20.
5. On solved with one clean version replaced by its problem, that problem's proof exits 1, 20 times out of 20, and every other proof exits 0.
6. On solved with all four, every proof exits 1.
7. No two problems share a site.
8. No line that only `key/` has is anywhere the agent can read, and neither is the task ID.
9. What the independent detectors find on clean is listed in `key.json` as `pre_existing`, with sites, and no problem is planted there.
10. Everything runs in the image with no network.

## What the builders share

- **Build a tree**: from a task and a list of problem IDs, write a Git repository with `HEAD` and the uncommitted changes. The runner, the grading and the checks all use this one function.
- **Workspace**: the agent's copy sits at `/work/repo`, never under `/home`, `/Users` or `/root`, because the privacy scan holds back records with such paths.
- **Grade a tree**: copy the agent's final tree into a container with no network, add `key/tests/`, and run each proof and the request's tests. In Go they run without the earlier `_test.go` files outside `tests/`, so that an old test that no longer compiles cannot stop them. A tree on which a proof is broken is graded "unknown" for that problem and listed.
- **Nothing broken**: `visible_test` on the final tree, after the task's own test files are put back over any the agent changed, and before `key/tests/` is copied in. Files in `superseded_tests` are left out, and the hidden tests of the request cover that behavior. Solved has to pass the rest. If the old tests do not compile against the agent's tree but its production code does, the answer is unknown, with the reason `signature_changed`, and not false. That holds only if every package that fails is one whose tests do not compile, whatever else is wrong in such a package. If any other package fails, the answer is false.
- **A full disk** makes a hidden or earlier test unknown, with the reason `no_space`. So no proof may print "no space left on device" or "ENOSPC".
- **A finding** is one line, `{"file", "line", "category", "sentence"}`, with the path from the repository root.
- **Match a finding**: sites are carried over to the tree the review saw by a line diff. A finding without a line matches only if its sentence names the site's symbol. Otherwise its file and line are compared with the `sites` in `key.json`. The matcher gets no arm, run ID or task ID. Each finding is marked `matched`, `pre_existing` or `unconfirmed`.
- **Grades file**: grades and finding marks go in a file of their own, one per raw record, which names that record by its SHA-256. The raw record never changes after the run.
