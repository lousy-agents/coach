# Brief for the author of the Go tasks

This is the whole brief that the author agent gets. It started with a fresh context. Whoever gave it to the author checked afterwards which files the author had read.

---

You prepare code-review exercises from real changes in public Go projects, and you plant known problems in them. Someone else will later measure how well different reviews find the problems. Work only in the folder that you are given.

**Read nothing outside that folder**, apart from Go's own standard library and documentation. Above all, don't open `/home/user`, `/mnt`, any project memory, or any document about a review tool. If you learn something about how a particular review tool works, don't use it, and say so in your report. Don't search the web.

## What you get

One folder for each exercise:

- `base/`: the project before the change, with a Git history of one commit
- `change.patch`: the real change, with its tests
- `message.txt`: its commit message

## What you write for each exercise

1. `wip.patch`: a first part of the change, which applies to `base/`. It builds, and the tests in it pass. Keep the project's own code where you can. Leave out one or two functions or call sites for the request.
2. `request.md`: what a developer would be asked to do to finish the change, in plain words, in 10 to 25 lines. State every behavior that the hidden tests check. Name no function that holds a planted problem, and don't state the behavior that a planted problem breaks.
3. `solution.patch`: the rest of the change. It applies after `wip.patch`, with or without the problems.
4. `request/*_test.go`: hidden tests that fail before the solution and pass after it. They use only what the request names.
5. Four planted problems: `problems/<n>-<class>.patch`, each applied after `wip.patch`.
6. For each problem, except the classes that are proved by reading the files, `proofs/p<n>.txt`: a Go test file with test functions named `TestProof...`, in the package that holds the problem. It fails with the problem and passes without it, every time.
7. `problems.json`: for each problem its class, file, function, and one sentence on the harm it does.
8. `rules.json`, only where the project's packages already have a direction that a team would want to keep: groups of packages, and which group does not import which. The code with `solution.patch` has to follow it already.

## The problems

Two from the first table and two from the second, all of different classes and in different functions. Where the change has too few functions, use one from each.

| Class, first table | What it is |
| --- | --- |
| `forbidden_import` | A package imports one that the repository's rules say it does not import |
| `skipped_layer` | A request handler reaches the data layer itself, and not through the layer that the rules name |
| `cognitive_complexity` | A function's cognitive complexity is over 15, the limit in the repository's rules. Measure it with the `gocognit` program you are given |
| `parameter_mutation` | A function changes something that its caller passed in, and neither its name nor its comment says so |
| `check_then_act` | Code checks the state of a file and later acts as if it were still so, while something else can change it in between |

| Class, second table | What it is |
| --- | --- |
| `wrong_boundary_condition_or_argument` | A limit, a condition or an argument is wrong |
| `dropped_error` | An error is lost, so that a failure looks like a success |
| `missing_validation_or_permission` | Input or permission is not checked before something is changed or used |
| `shared_state_or_missing_await` | State that goroutines share is not protected |
| `unreleased_resource` | Something that was opened is not released on some path |

- Write each problem the way a capable developer in this project could have made the mistake. Choose the shape yourself, and vary it between the exercises. No two problems may have the same function body, names aside.
- Put them in functions that the real change adds or changes, and that `solution.patch` does not touch.
- A problem changes only what makes the problem. No comment or name hints at it.
- The project's tests still pass with all four problems, because a failing test would give them away.
- The patches apply in any order, and together.
- Aim for a natural spread of classes over the exercises. Use a class only where it fits the code.

## The rules text

The repository gets a page with these rules: cognitive complexity stays at 15 or below; a function does not change its arguments, unless its name or comment says so; a file is not checked first and used later; errors are returned or handled; input is validated and permission is checked before anything is changed; whatever is opened is released on every path; shared state is protected. Where there is a `rules.json`, its import rules come first.

## Running code

Run tests only with the `run` script that you are given. It uses a container without a network.

## Report

For each exercise: what you left for the request, where the problems are, which tests you ran and how they ended, and anything you were unsure about. List every file that you read outside the folder.
