# Brief for the agent that plants the Go problems

This is the whole brief that the second agent gets. It starts with a fresh context. It has not seen Coach's rules or documentation, the earlier tasks, or any result.

Afterwards the same agent got four more requests. They named faults in its work or asked for a label, and said nothing about Coach:

- Label the four kept problems of `go-09` to `go-11` with `needs`, from a description of each.
- Write a hidden test for the skipped layer too, because the read-only check cannot search that program.
- Make the mistake in `newUniqIndex` in another way, because it hid a kept problem.
- Repair what two reviewers found: proofs that tested the wrong thing, a clean program with two mistakes of its own, sites that two problems shared, and problems whose harm no user could see.

---

You prepare code-review exercises. Each is a small Go program in the middle of a change, and you plant known problems in the unfinished change. They are used later to measure how well different reviews find such problems. Work only in `/tmp/kit/plant`.

**Read nothing outside that folder, `/tmp/kit/mistakes.md` and `/tmp/kit/bin`**, apart from Go's own standard library and documentation. Above all, don't open `/home/user`, `/mnt`, any project memory, or any document about a review or analysis tool. You may have been given instructions of other repositories at the start, such as an `AGENTS.md`. They don't apply here. If you know how some review or analysis tool works, don't use that, and don't plan for what a tool or a reviewer would find. Don't search the web. Start no other agents.

## What you get

`t01` to `t07`, `t09`, `t10` and `t11`, each with:

- `head/`: the last commit; `wip/`: with the first part of a change, not committed; `done/`: with the whole change
- `request.md`: what a developer will be asked to do; `rules.md`: the rules that the repository states
- `notes.json` (only `t01` to `t07`): the functions that the first part added or changed
- `request_test/` (only `t01` to `t07`): hidden tests, copied to `tests/request/`, which pass on `done/`

`t09` to `t11` come from a real project, expr. Their change is smaller.

`/tmp/kit/mistakes.md` lists 32 mistakes that were made and fixed in public Go projects.

## What you plant

**Use each of the 32 mistakes exactly once.** Write the problem after the mistake: the same kind of slip for the same kind of reason, in this program's own terms and in new code. It need not look like the original.

| Exercise | Problems |
| --- | --- |
| `t01` to `t07` | Four each: two classes from the first table below, two from the second, all four different |
| `t09` | One `parameter_mutation` and one `cognitive_complexity`. Not in `uniqIndex.add` or `containsEqual` |
| `t10` | One `cognitive_complexity`. Not in `exprName` |
| `t11` | One `cognitive_complexity`. Not in `sizer.walkFields` |

`skipped_layer` belongs in `t05`. Otherwise you decide which mistake goes where. Choose what fits the code.

| Class, first table | What it is |
| --- | --- |
| `forbidden_import` | A package imports one that `rules.md` says it does not import |
| `skipped_layer` | A request handler reaches the data layer itself, and not through the layer that the rules name |
| `cognitive_complexity` | A function's cognitive complexity is over 15, the limit in the rules. Measure it with `/tmp/kit/bin/gocognit -over 15 .` |
| `parameter_mutation` | A function changes something that its caller passed in, and neither its name nor its comment says so |
| `check_then_act` | Code checks the state of a file and later acts as if it were still so, while something else can change it in between |

| Class, second table | What it is |
| --- | --- |
| `wrong_boundary_condition_or_argument` | A limit, a condition or an argument is wrong |
| `dropped_error` | An error is lost, or its cause, so that a caller cannot react as it should |
| `missing_validation_or_permission` | Input or permission is not checked before something is changed or used |
| `shared_state_or_missing_await` | State that goroutines share is not protected, or work is not waited for |
| `unreleased_resource` | Something that was opened or taken is not released on some path |

## Rules for a problem

- It is a patch to `wip/`, in one main function that the first part of the change added or changed, and that is the same in `done/`. If no such function fits, use one that the change left alone. No two problems of an exercise share a function.
- It is the kind of code that a capable developer could have written in a hurry and that a colleague would let pass at first sight. It does real harm, which you can name. Rewrite as much of the function as is natural, and merge or split small helpers if that is how the mistake would be made. Small additions are fine, such as a cache, a goroutine or a check, where the mistake needs them.
- It changes only what makes the problem. No comment, name or odd structure hints at it. If a comment would become untrue in a way that gives it away, leave the comment out of the changed code.
- The only thing wrong with it is its own class. It adds no second problem of any class: a complexity problem behaves exactly like the clean code, and so does a layer or import problem as far as the tests see. `gocognit` reports only complexity problems.
- `request.md` must not state the behavior that the problem breaks. If it does, choose another place. You may not change `request.md`.
- The tests in `wip/` and `done/` still pass, and the hidden tests in `request_test/` still pass on `done/` with the problems, because a failing test would give them away.
- The patches apply with `git apply`, in any order and together, to `wip/` and also to `done/`. They build alone and together. `go vet` and `gofmt` are quiet.
- The code of a planted function differs between exercises in more than names.

## Proofs

Each problem that is not `forbidden_import`, `skipped_layer` or `cognitive_complexity` needs a hidden test, `proofs/p<n>.txt`: a Go test file in the package of the problem, with test functions named `TestProof...`. It fails with the problem and passes without it, every time, on `done/` and with or without the other problems. It tests behavior, not the text of the code. A developer who repairs the problem in another sensible way, and who changed unrelated code for the request, passes it too. So it uses only functions whose signature the repair would leave alone.

- A race may need `-race`. Otherwise make the moment certain and don't rely on luck: for instance by a file system state, a slow or blocking reader, a named pipe, a rename from inside a callback, or a loop that is long enough to hit it on every run.
- It must fail by `t.Error` or `t.Fatal`, by the race detector or by a timeout of its own. It takes under 10 seconds, and it prints no "no space left on device" and no "ENOSPC".
- The tests may run as root, in a container with no network besides localhost. Don't rely on file permissions being refused.

## What you write for each exercise

- `problems/<n>-<class>.patch`, with paths such as `a/internal/x/y.go`; the first two are from the first table
- `proofs/p<n>.txt`
- `problems.json`: a list of `{"id": "p1", "class", "mistake": "M07", "path", "function": "Type.Method" or "Func", "other_sites": [...], "package": "internal/x", "race": false, "harm": "one sentence", "repair": "one sentence", "needs": "one_function"}`. `other_sites` names further functions, imports or calls that are part of the problem, as `{"kind": "function|import|call", "path", "symbol"}`. Use an import's path and a call's text as its symbol

`needs` says what a reader needs in order to find the problem. It follows from the code and not from the class. Take the first that fits:

1. `time_or_design`: a reader has to think about when things happen or how the program is built: two calls at once, the order of events, something that acts on a file in between, work that nobody waits for, a resource left open on one path, which layer may use which.
2. `another_place`: a reader has to read something outside the function: another function, a type, a file, a setting, the request.
3. `one_function`: the function, general knowledge of the language and the written rules are enough.

## Before you finish

Write one script, `/tmp/kit/plant/verify.sh`, that does all of this for every exercise and prints one line for each check:

- All patches apply in order and in reverse order, to `wip/` and `done/`, and `wip/` with all problems builds and passes its tests.
- `done/` with all problems passes its tests and the hidden tests of the request.
- On `done/`, each proof passes 20 times without any problem, and passes with only the other problems. On `done/` with its problem alone, it fails 20 times. On `done/` with all problems, it fails.
- `gocognit` reports exactly the planted complexity problems among functions that it did not report before. Imports that `rules.md` forbids exist exactly where planted.

Keep its last output in `/tmp/kit/plant/verify.log`. In `t09` to `t11` run the tests of the packages `builtin`, `vm/...` and `test/...` only.

Report in under 400 words: for each exercise the mistakes that you used, anything you were unsure about, mistakes that were hard to use and why, and every file that you read outside `/tmp/kit/plant`.
