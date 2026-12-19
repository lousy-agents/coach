# eval

How Coach measures whether its findings are correct. This is a separate Go module (`github.com/lousy-agents/coach/eval`). The CLI does not depend on it, and you do not need it to use Coach.

A code-quality tool is only useful if its findings are right. This module checks that against known answers:

- [`fixtures/`](./fixtures/): small programs, each with a `bad` version that contains a known problem, a `good` version that does not, and an `expect.json` that says what Coach should report. The ones in `antipatterns-derived/` are generated programs whose shape, such as nesting depth, follows statistics measured on Coach's own code.
- [`census/`](./census/): Coach's findings on a repository pinned at a commit. Today the only repository is Coach itself. `mise run eval-history` then compares how often flagged code takes part in later fix commits with how often unflagged code of the same size does. It measures an association, not a confirmation of each finding.
- [`ledger/runs.jsonl`](./ledger/runs.jsonl): a record of each evaluation run.
- [`patterns/`](./patterns/): the reference repository, pinned by commit, that evaluations scan. Today that is Coach itself.
- [`cmd/coach-eval`](./cmd/coach-eval/) and [`internal/`](./internal/): the tool that generates fixtures, runs Coach on them, and grades the results.

Evaluations run on a developer's machine, as `mise run eval-*` tasks. They never run in CI. The [evaluation design](../docs/evaluation/agentic-eval-design.md) explains the method, and the [pilot readiness evaluation](../docs/product/evaluations/codesignal-pilot-readiness.html) has the current results.
