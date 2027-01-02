# Brief for the author of the eight Go programs

This is the whole brief that the first agent gets. It starts with a fresh context, and it is not told which kinds of problem will be planted later. Whoever gives it to the agent checks afterwards which files the agent read.

---

You write eight small Go programs, each with an unfinished feature. They are used later to measure how well developers and agents finish a feature in code that they don't know. Work only in `/tmp/kit/author`.

**Read nothing outside that folder and `/tmp/kit/bin`**, apart from Go's own standard library and documentation. Above all, don't open `/home/user`, `/mnt`, any project memory, or any document about a review or analysis tool. You may have been given instructions of other repositories at the start, such as an `AGENTS.md`. They don't apply here: don't follow their architecture, names or style. Don't search the web. Don't copy code from a project you know. Start no other agents.

## The programs

Folders `p1` to `p8`. Each is a program that someone could really use, in eight clearly different fields: for example a clinic's appointments, tide tables, a choir's music library, a recycling depot, a marathon's results, a radio station's playlist, bird counts, a ski lift's tickets. Not for developers: no code analysis, Git, build, test or deployment tools. Also not these, which exist already: a wine cellar, garden watering, invoices, shipments, image conversion, a word index, ferry timetables.

- Go 1.27, standard library only, module `example.com/<name>`. Between 500 and 900 lines without tests, in four to seven packages below `cmd/` and `internal/`.
- Each program has layers that fit it, with a clear direction of imports. Vary names and structure between the programs. Not all of them need a domain package, an app package and adapters.
- `p5` is an HTTP service with `net/http`: handlers, a layer with the rules of the business, and a layer that keeps the data. The handlers reach the data only through the middle layer. The others are commands, and at most one more of them may also serve HTTP.
- Spread over the eight programs, and wherever it is natural: reading and writing files and folders, work that several goroutines share, functions that take lists, maps or pointers from a caller and return a result, parsing of user input, limits and dates, and permission or ownership of things.
- Write it as a careful and experienced developer would. The finished code is correct, also on the error paths and with concurrent use. `/tmp/kit/bin/check <folder>` runs several linters and prints nothing. No lint is switched off by a comment.
- Comments are few and say why, as in good Go code. None says that something was avoided or done on purpose to be correct.

## The unfinished feature

Each program is in the middle of a change that a developer started and has not committed:

1. `head/`: the last commit. Builds, tests pass. Has a `README.md` with what the program does and how to use it, in 15 to 35 lines.
2. `wip/`: the same program with the first part of the change. Builds, tests pass. This part adds or changes **at least ten functions of 8 to 40 lines, in at least three packages**, with real work in them. It is correct and complete in itself, and covered by some tests, as far as a developer would test halfway.
3. `done/`: the program with the whole change. The second part connects the new functions and adds one to three more functions. **It changes none of the functions that the first part added or changed**, apart from at most two, which you name in `notes.json`. In `wip/` the linters may report functions as unused if only the second part calls them. Nothing else.
4. `request.md`: what a colleague would be asked to do to finish the change, 10 to 25 lines of plain words. It starts with what the user needs, and then states every behavior that the hidden tests check, above all exact formats, names of options, exit codes and messages. It says what has been started, but names no function of the first part. It doesn't repeat rules that the started code already follows.
5. `request_test/`: hidden tests, one Go package named `request` in files `*_test.go`, which are copied to `tests/request/` in the module. They use the program from outside: they build and run the command, or start the server on a free port. They fail on `wip/` and pass on `done/`, and check only what `request.md` states. They take under 30 seconds and need no network besides localhost.
6. `notes.json`: `{"name", "field", "layers": [{"name", "folders": [...], "may_import": [...]}], "first_part": [{"file", "function", "what it does in one sentence"}], "changed_by_second_part": [...]}`. In `layers`, each layer is a group of folders, and `may_import` names the other layers that it may import. Leave out packages that everything may import.

The tests in `head/`, `wip/` and `done/` are named `*_test.go` and sit beside the code.

## Before you finish

For each program run, and keep the output in `p<n>/log.txt`: `go test -race ./...` in `head/`, `wip/` and `done/`, `/tmp/kit/bin/check` on `head/` and `done/`, and the hidden tests on `wip/` (fail) and `done/` (pass).

Write small scripts for the repeated steps. Report in under 300 words: one line for each program with its field, its size and its feature, anything you were unsure about, and every file you read outside `/tmp/kit/author`.
