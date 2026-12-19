# eval

How Coach measures whether its findings are correct. This is a separate Go module (`github.com/lousy-agents/coach/eval`). The CLI does not depend on it, and you do not need it to use Coach.

A code-quality tool is only useful if its findings are right. This module checks that against known answers:

- [`fixtures/`](./fixtures/): small programs, each with a `bad` version that contains a known problem, a `good` version that does not, and an `expect.json` that says what Coach should report. The ones in `antipatterns-derived/` are cut from real code in a reference repository.
- [`census/`](./census/): Coach's findings on real repositories pinned at a commit. A later step traces which of those findings the repositories' own later fixes confirm.
- [`ledger/runs.jsonl`](./ledger/runs.jsonl): a record of each evaluation run.
- [`patterns/`](./patterns/): the reference repositories, pinned by commit, that evaluations scan.
- [`cmd/coach-eval`](./cmd/coach-eval/) and [`internal/`](./internal/): the tool that generates fixtures, runs Coach on them, and grades the results.

Evaluations run on a developer's machine, as `mise run eval-*` tasks. They never run in CI. The [evaluation design](../docs/evaluation/agentic-eval-design.md) explains the method, and the [pilot readiness evaluation](../docs/product/evaluations/codesignal-pilot-readiness.html) has the current results.
