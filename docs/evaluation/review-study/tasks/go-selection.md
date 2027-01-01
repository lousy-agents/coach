# How the unrelated Go projects and commits were chosen

Eight Go tasks, `go-01` to `go-08`, were first modeled on Coach's own code. They are replaced with real commits of public projects that have no tie to Coach. This page fixes the rules before any project was looked at. Git's history shows the order.

## Projects

A project qualifies when all of these hold:

1. It is public on GitHub, not a fork and not archived, its main language is Go, and GitHub's search finds it with 100 to 20,000 stars and a push since 1 July 2026.
2. Its license is MIT, BSD-2-Clause, BSD-3-Clause, Apache-2.0 or ISC.
3. It has no tie to Coach or its owner: not owned by `lousy-agents` or `zpratt`, not among the dependencies of Coach's modules, not in the task catalog, and not `expr-lang/expr`, which `go-09` to `go-12` use.
4. Its module is at the root of the repository and needs no other module, so everything runs without a network.
5. It has 1,000 to 40,000 lines of Go without tests, and `go test ./...` passes offline with Go 1.27.5 within 120 seconds, twice in a row.

Projects are taken in the order of the SHA-256 of `go-review-2:` and the name, and not by reputation or by reading the code. Half of the tasks come from **programs**: modules with a `main` package and at least three other packages. Without that, all would be small libraries, and the classes about layers and files would have no place. The other half comes from any qualifying project. Each project gives one task, or two if there are too few projects.

## Commits

In a project, the newest commit that qualifies is taken:

1. It is not a merge, and it was made since 1 January 2025.
2. It adds 60 to 400 lines to at most eight Go files that are not tests, and changes a test in the same commit.
3. At least five functions outside the tests are added or changed.
4. `go test ./...` passes at the commit and at its parent.
5. It is a feature or a fix. Generated code, renames and vendored code do not count.

A commit can still be refused while the task is built, for a reason that is written down here, for example that no function can be left for the request. Then the next commit of the project is taken, or the next project.

## What is not a reason

Nobody runs Coach on a candidate or on a task, and nobody asks what Coach would find. No candidate is refused or taken for that.
