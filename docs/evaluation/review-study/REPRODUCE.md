# Check the review study, or run it again

> Draft. The commands for grading and for running a task are added when the runner is finished. Nobody outside the build has followed this page yet.

You can stop after any step. Only step 3 uses an AI model.

| Step | What you learn | What you need |
| --- | --- | --- |
| 1. Work out the numbers | Whether the report's numbers follow from the published records | Git, Go |
| 2. Scan and grade again | Whether Coach finds what we say it finds | Git, Go, Node 24 or mise, Docker |
| 3. Run a task | What happens in a new run | Docker, a Claude subscription |

## 1. Work out the numbers

```sh
git clone https://github.com/lousy-agents/coach
cd coach
go -C eval build -o /tmp/coach-eval ./cmd/coach-eval
/tmp/coach-eval review-analysis \
  --records eval/review-study/records/confirmatory \
  --tries eval/review-study/records/confirmatory-blocks.json \
  --protocol eval/protocol/coach-vs-blind-review.json \
  --posted eval/review-study/posted.json \
  --raw-posted eval/review-study/raw-posted.json \
  --matcher-errors eval/review-study/matcher-errors.json > /tmp/analysis.json
diff /tmp/analysis.json eval/review-study/analysis.json && echo "same numbers"
```

Two files repeat what GitHub shows, so compare them with the comments themselves. `posted.json` has the address, the times and the fingerprint of the comment that announced the plan. `raw-posted.json` has the same for the comment with the fingerprints of the raw records and of the runner's list of tries, written when the last run had ended. `/tmp/coach-eval review-raw-hash --records eval/review-study/records/confirmatory` prints the first, and `sha256sum` on the list prints the second.

The command refuses to print anything if:

- a run started before the plan's fingerprint was posted;
- a record changed after it was graded;
- the records are not the ones in the runner's list of tries, or a block was tried more often than the plan allows;
- the versions under test are not the ones in the plan;
- the plan states other rules than the ones this program follows.

To see the report page with your numbers:

```sh
/tmp/coach-eval review-report \
  --analysis /tmp/analysis.json --scan eval/review-study/scan.json \
  --text docs/evaluation/review-study/report-words.json > /tmp/report.html
```

### How a number is worked out

- **Missed share of a task.** The share missed among problems that Coach has rules for, and the share missed among the others, averaged. The table shows the mean over tasks.
- **Added time and tokens.** What the review and the response to it added to the session. For the hook: everything from its first start to the end of the session. Tokens read from the cache are left out of the main number and shown beside it in the analysis.
- **Range.** Student's t interval over tasks, at 98.3% because each comparison has three claims. [interval-check.md](interval-check.md) shows how often such ranges are right with so few tasks. Time and tokens use the logarithm of the ratio of means.
- **Verdict.** Only when the whole range is on one side, and the checks in [design.md](design.md#2-what-the-report-gives) agree.

## 2. Scan and grade again

The scan needs Linux, Coach v0.18.0 and the TypeScript compiler. On a Mac or on Windows, run it in a Linux container, because the plan fixes the two Linux programs that the study used and the scan refuses any other. Take the Linux archive for your processor from the [v0.18.0 release](https://github.com/lousy-agents/coach/releases/tag/v0.18.0), and compare its checksum with `checksums.txt` there.

```sh
npm install --prefix /tmp/compiler --ignore-scripts typescript@7.0.2 @types/node@24.19.5
/tmp/coach-eval review-scan \
  --tasks eval/fixtures/review --coach <path to coach> \
  --protocol eval/protocol/coach-vs-blind-review.json \
  --node-modules /tmp/compiler/node_modules > /tmp/scan.json
```

Compare it with `eval/review-study/scan.json`. Findings must be the same. Times and, on another processor, the binary's hash differ.

Grading the records again runs the hidden tests in Docker, in images that each task names by their content. It also needs Node 24 and the pinned TypeScript compiler, which [mise](https://mise.jdx.dev) installs by itself with these commands: `mise run eval-review-check` checks the tasks and their proofs, and `mise run eval-review-grade -- --help` lists what grading needs.

## 3. Run a task

The runner was written for our own computer, and it starts only with a committed permission of the repository's owner. `mise run eval-review-host-check` shows what your computer lacks, and runs one full task with a stand-in for the model. To run it yourself, make a fork and write your own `eval/protocol/decisions/15.15.json` there. [host-and-release.md](host-and-release.md) says what the runner does. The repository and branch names in `eval/internal/evalharness/reviewhost/git.go` have to be yours.

One new run often differs from ours, and that alone does not make either wrong. Compare a pattern over several tasks.

**Check the terms for your own account first.** The permission that we recorded covers our account only.

## Use your own tasks

Copy the layout in [task-format.md](task-format.md). Use new tasks when your model is newer than this study, because it may have seen ours.

## Check the plan's history

Coach was run on the TypeScript tasks before the plan was final. [protocol-changes.md](protocol-changes.md) lists every change made after that, and the commit to compare with:

```sh
git fetch origin refs/pull/<number>/head
git show ab8584a1:docs/evaluation/review-study/protocol.draft.json | diff - eval/protocol/coach-vs-blind-review.json
```
