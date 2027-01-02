# eval

How Coach measures whether its findings are correct. This is a separate Go module (`github.com/lousy-agents/coach/eval`). The CLI does not depend on it, and you do not need it to use Coach.

This module checks Coach's findings against known answers:

- [`fixtures/`](./fixtures/): small programs with an `expect.json` that says what Coach should report. Most have a `bad` version that contains a known problem and a `good` version that does not. A few have one `fire` version that must raise a finding. The ones in `antipatterns-derived/` are generated programs whose shape, such as nesting depth, follows the statistics in `patterns/`.
- [`fixtures/review/`](./fixtures/review/): tasks for the [review study](../docs/evaluation/review-study/design.md), which compares Coach with a blind reviewer. They have no `expect.json`. The study's last trial ended on 2 January 2027. Leave the tasks out of a scan that is meant to measure this repository, because their problems were planted.
- [`census/`](./census/): Coach's findings on a repository pinned at a commit. Today the only repository is Coach itself. The history step (`coach-eval history`, run as `mise run eval-history` with a seed and this corpus) then compares how often flagged code takes part in later fix commits with how often unflagged code of the same size does. It measures an association, not a confirmation of each finding.
- [`ledger/runs.jsonl`](./ledger/runs.jsonl): a record of each census and history run, and of evaluation studies. The review study is not in it: its record is in [`eval/review-study/`](./review-study/).
- [`patterns/`](./patterns/): `references.json` pins a reference repository by commit (today Coach itself), and `profiles/` holds statistics measured from its syntax. `mise run eval-patterns` writes the profiles and generates the `antipatterns-derived/` fixtures from them. Coach does not scan the reference.
- [`cmd/coach-eval`](./cmd/coach-eval/) and [`internal/`](./internal/): the tool that generates fixtures, runs Coach on them, and grades the results.

Evaluations run on a developer's machine, as `mise run eval-*` tasks. They never run in CI. The [evaluation design](../docs/evaluation/agentic-eval-design.md) explains the method, and the [pilot readiness evaluation](../docs/product/evaluations/codesignal-pilot-readiness.html) has the current results.
