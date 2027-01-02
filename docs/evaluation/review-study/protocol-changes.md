# Changes to the protocol after Coach was run on tasks

On 1 January 2027 at about 00:50 UTC, the agent that writes the protocol and the analysis ran Coach v0.18.0 on the twelve TypeScript tasks and saw the result. The last protocol before that is [`protocol.draft.json` at `ab8584a1`](https://github.com/lousy-agents/coach/blob/ab8584a1/docs/evaluation/review-study/protocol.draft.json). The coordinating agent knows that the scan happened, and not what it showed.

Every later change to classes, counts, weights, matching, labels or sample size is listed here until the protocol is frozen. Whoever checks the report compares the frozen protocol with `ab8584a1`, and looks for a change that is missing here or that the result could have prompted.

| Commit | Change | Reason | Could it favor Coach? |
| --- | --- | --- | --- |
| `e7bb61b2` | `problem_classes.counts.typescript`: inside 5, 8, 7 and outside 5, 4, 4, 4, 3, instead of 7, 7, 6 and 4 each | The old numbers were the plan. The new ones are what the finished tasks hold, as `tasks/typescript.md` had stated before the scan | No. No task changed, and no number is worked out from these counts |
| `e7bb61b2` | `problem_classes.not_planted`: a planted problem may fall into a documented gap of a Coach rule, and still counts as inside | The scan showed that the old words were untrue: the authors never read the rules' documentation, so they could not avoid the gaps | No. Leaving such problems out would have favored it |
| `e7bb61b2` | `deviations`: the scan itself | It happened | No |
| The commit that adds this line | `pins`: model, effort and generator version filled in, and `real_repositories_sha256` removed. `publication.marker_string` filled in | The runner needs them. The tasks' hashes already cover the real commits | No |
| The commit that adds this line | `matching`: when a problem is unknown at the end, and what labellers do not see | The grading code works this way, and the thread that wrote it asked for the rules to be stated. That thread did not know of the scan | No. Both hold for every arm |
| The commit that adds this line | `exclusions`: five restarts after a fault instead of two, and tries that the runner stops are not counted. `agent_limits`: no commits, and caps for each process | Reviews of the runner found that an outage of ten minutes could use up every try. The other two state what the runner does | The ban on commits protects Coach's arms from missing the change; without it they would fail for a reason outside the method. The caps favor the blind review. Restarts hold for every arm |
| The commit that adds this line | `problem_classes.counts.go`: what the finished tasks hold, 36 problems instead of 40. `deviations`: functions chosen by hand | The Go tasks were finished. Two small commits have room for one problem inside and one outside, and one program has a request handler. Their author did not know of the scan | No. Coach has not run on a Go task, and inside and outside weigh the same in each task |
| The commit that adds this line | `task-format.md`: how "nothing broken" is judged when the request makes an old test out of date, and hidden Go tests run without the visible ones | The old rule called two correct Go solutions broken. The grading thread found it and does not know of the scan | No. It holds for every arm, and no label uses it |
| The commit that adds this line | `sample.settings`: a formula for the number of tasks instead of a judgment after the pilot. Runs are planned to end by 17:00 instead of 16:30 UTC, and a freeze after 12:00 is possible. The smallest size stays six | The owner's start may come late, and the size should follow from the clock alone | It uses only the time of day, the caps and the length of the pilot blocks. Fewer tasks make every verdict less likely, for either side |
| The commit that adds this line | `deviations`: Coach alone is scanned on all tasks before any agent run | No run could take place in the night to 1 January 2027 | No. It is the reason for the section below |

Three entries were added on 1 January after the scan, because an agent that compared the two versions found them missing here. The changes themselves were made before the plan was fixed:

| Commit | Change | Reason | Could it favor Coach? |
| --- | --- | --- | --- |
| `e98efdd9` | `pins` and `seeds`: the hashes of the Coach binary, the hook script, the prompts, the images, the tasks and the keys, and the version of the agent's program | They were empty until the parts were finished | No |
| `633acb39` | `problem_classes.allocation` and `counts.note` say that the finished tasks differ from the even split that was planned | The finished tasks do differ | No. No number is worked out from it |
| `130ba6b3` | `agent_limits.commits` in more exact words | It says what the runner does | No |

After the scan, `design.md` took over two things from the fixed plan: that "inside" is about the kind of a problem and not its exact shape, and who knew the rules' documentation. No count or label changes.

## The plan was fixed before the scan of all tasks

No agent run took place in the night to 1 January 2027, as first planned, so the report of that morning shows only what Coach finds by itself. To keep a later comparison valid, everything that it depends on was fixed before that scan: tasks, answer keys, prompts, versions, matching, measures, weights, label rules and the rule for the size. The SHA-256 of `protocol.draft.json` at that moment is

```
b0125b9087164e27f7cb822023ec38d2c1eff3b9fe532dd9fef3b35af214cf00
```

and a comment on [#1603](https://github.com/lousy-agents/coach/pull/1603) announced it. Only these may still change: the status, the dates and clock times, the number of tasks with the counts that follow from it, the number of parallel runs, and the pilot's hash. The size and the parallel runs follow from the pilot by the rule in `sample.settings`.

## Revision 2, after the scan and before any agent run

The owner saw the first report on 1 January 2027 and asked for two changes: a blind review that uses no more of the model than a reasonably sure answer needs, and Go tasks that do not come from Coach's own code. No agent has run on a task. The first plan, its hash above and the scan that followed it stay on record. This version of `protocol.draft.json` has the SHA-256

```
b755aa368dd3afa4050c7d694136b15f6c9fc480305497d6211c46fc778dea29
```

It is announced in a comment on [#1603](https://github.com/lousy-agents/coach/pull/1603) before Coach runs on any new task. Only the things named above may still change after that, by the same rule.

| Change | Reason | Could it favor Coach? |
| --- | --- | --- |
| `budget`, and a `{{steps}}` place in four prompts: each agent is told how many steps it has, and is stopped at 50 turns instead of 80, or at 80 with the larger budget. One process may use 5 million tokens and 20 minutes, or 10 million and 30 minutes with the larger budget | The owner asked for it. The first plan told no agent a budget | It can. A shorter blind review may find less, and it also costs less, which is a point against Coach. The sum of the steps for a review and its fixes is the same with Coach. The pilot checks the budget over all arms together, and can only enlarge it. The larger one gives most to the session that reviews with Coach as a tool |
| `blind-review.md` also says: start with what can do the most harm, write a problem to the list as soon as it is confirmed, and stop when every changed function was looked at or the steps are used up | A reviewer on a budget would otherwise lose what it found, or spend its steps on small things | It can. Only the blind reviewer is told when it may stop |
| `sample.order`: in each language the tasks without planted problems come last | A smaller sample took the first tasks of the seeded order, and both tasks without problems were among the first four in each language. Six tasks would have been four with problems, too few for a verdict | No. It is decided by the plan of each task and not by a result. On speed and tokens it probably works against the hook, which has nothing to fix in such a task while a blind review costs the same |
| `sample.settings`: the rule for the size counts tokens as the runner does, and a pilot block that never finished means no confirmatory run | A reviewer found that the old rule could promise more tasks than the runner would start | No |
| `labels.gap_rate_wording` and `checks.bug_weighted_gap_rate`: which of the two cases is looked at first, and among which kinds the shares are taken | The words allowed two readings. The program already worked this way | No |
| A step is a reply of the main agent, not the CLI's `num_turns` | That number also counts tool results, so the pilot would nearly always have asked for the larger budget | No |
| `pins.finding_needs_sha256` | The labels of what it takes to find a problem were not fixed by a hash | No |
| `deviations`: no arm with Coach and a blind review together | The goal asked for it, and the owner left the size to the coordinating agent, which chose about 140 runs without it | No |
| `go-01` to `go-08` are new programs, with problems modeled on mistakes that public Go projects with no tie to Coach fixed or cleaned up. The problems with a rule in `go-09` to `go-11` are planted again. The hashes of tasks, keys and images follow. The counts per kind stay the same | The first set followed Coach's own code and the examples in its rule documentation, which the owner called biased | No. The first set did. The agent that plants the new problems has not read the rules, and nobody runs Coach on them before the hash is posted. The 32 mistakes were chosen by an agent that knew the rules and the first result, by a rule that was committed before it looked at any |
| `claims.gap_rate.bug_kinds` and the check `bug_weighted_gap_rate`: a second gap rate, in which each kind weighs as much as among real bug fixes. No verdict when the two point opposite ways | Half of the planted problems are of kinds that Coach has rules for, and only 1 of 126 labeled Go bug fixes was. The Go task list showed this after the scan | No, it makes a verdict for Coach on missed problems less likely. In the scan Coach found nothing of the kinds that have most of this weight, so by this measure it can gain little. That was known when the rule was written |
| `descriptive`: for each experiment, how many planted problems both reviews found, only one or neither, also split by what it takes to find a problem. The labels for that split are in `finding-needs.json` | The owner wants to see where Coach adds something and what to work on. It needs no extra run | No. Neither count has a label or touches one. The TypeScript labels were made after the scan, by an agent that was not told its result and was asked not to look |
| `sample.settings`: also how the size follows when the pilot enlarges the budget | The rule would otherwise use the minutes and tokens of the smaller budget | No |
| `problem_classes.not_planted` is corrected | It was wrong for the first Go problems, as described below. It is true of the tasks that replace them | No |
| `deviations`: why the Go tasks were replaced, and what their authors could see | It happened | No |
| The report no longer says beside each Go label that the Go problems follow Coach's rules | It is not true of the new ones. The report still says that half of the problems are of kinds with a rule, and that the first set was replaced | No |

## The scan of the first set

It ran after that comment. The first try stopped without output, because Node was not on the path. The first complete one, at commit `91bcaba3`, counted signals that Coach marks as `resolved`, which means that the change removed the finding. Four of its 25 findings on correct Go code were of that kind. The command now leaves them out, and the scan ran again. What Coach printed was the same byte for byte, and so was which problems it found.

Two scans were not planned. They change no rule of the comparison, which does not read Coach's JSON: runs with the hook are graded from the hook's message, which lists only new findings, and all others from the agents' lists of findings.

**One statement in the fixed plan is wrong.** `problem_classes.not_planted` says that the authors did not read the rules' documentation. That holds for the programs and for the TypeScript problems. The Go problems were written after the shapes in `eval/internal/evalgen/planted`, which come from the published rules. So the Go result for problems with a rule is close to a test of conformance, and the report says so. A reviewer found this after the scan. The file stays as it is, because its hash was posted, and no rule depends on the sentence. The mistake favors Coach: half of the weight of the missed share is on problems with a rule. So a report of the comparison has to say this beside each Go label.

## New dates for a run on 2 January

No run took place in the night to 1 January. `clock` and the date in `stopping_rule` moved by one day, to 2 January 2027. The hours, and everything else in the plan, stay the same. These are changes that the comment allowed.

## The time zone of the runner

The check before the start failed on the owner's computer, because the runner wrote times in the computer's zone and the records' schema requires UTC. No agent had run. Both commands then ran with `TZ=UTC` in front, which changes nothing that an agent sees: agents work in containers with their own clock setting. The plan, the code and the pins stayed as they were for the run. The repair in the runner (R59) came afterwards.

## The scan of the second set

It ran on 1 January 2027, after [the comment with the hash](https://github.com/lousy-agents/coach/pull/1603#issuecomment-8289217344) of the second version, with the same Coach v0.18.0. Coach found 9 of the 18 Go problems with a rule, instead of 17 in the first set. The TypeScript counts are the same. One Go problem without a rule, `go-02` p4, counts as found because Coach reports another thing about the same function, also in the correct version. The matching rule looks at the place only and was fixed before, so it stays. The check `place_and_category` shows its effect. The first scan is in `eval/review-study/scan/first/`.

## Changes to the TypeScript tasks

Trees are those of `eval/fixtures/review/typescript`. The scan ran on `907977d4b66f`, which commits `7f4b03ef` and `8f70b981` hold. The frozen tasks are tree `c2a6735fc2ca`, at commit `7abd37c0` of [#1585](https://github.com/lousy-agents/coach/pull/1585).

**Before the scan, after a quality review** (`61f8a535` to `7f4b03ef`). Six problems changed. The list with reasons is in the table "Problems changed after that review" of [`tasks/typescript.md`](https://github.com/lousy-agents/coach/blob/821fd8b2/docs/evaluation/review-study/tasks/typescript.md): `ts-01` p4, `ts-02` p4, `ts-08` p3 and p4, `ts-09` p2, `ts-11` p1. The last one changed before the review. Defects in the correct code of ten tasks were fixed as well.

**After the scan** (`8f70b981` to `821fd8b2`), for faults that a second reviewer found. Neither that reviewer nor the tasks' author was told of the scan. No problem was added, removed, moved to another function or given another class:

| Task | Change |
| --- | --- |
| `ts-01` | The correct code reads the glossary once, not in two steps. The patch and proof of p4, an unreleased file, follow |
| `ts-04` | The correct code accepts parts of a second and refuses a list as a time; two visible tests for that. Nothing is planted here |
| `ts-05`, `ts-08` | One helper in each is no longer exported. The patches follow |
| `ts-11` | The correct code writes to a file with a random name and removes it on failure. The patches of p2, check then act, and p3 follow with new line numbers only. One stray semicolon |
| `ts-03`, `ts-p1` | The stand-in file in the proof of p4 also accepts `await using` |
| All but the two without problems | The proof of a forbidden import, or the file that holds it, ignores comments |

**A check's result added to the keys** (`821fd8b2` to `7abd37c0`). ESLint ran on the final tasks, and five places that it reports in the correct code went into `pre_existing` of `ts-07`, `ts-09`, `ts-10` and `ts-12`. A finding there is counted as an older problem, not as unconfirmed, for every arm. No file that an agent sees changed. What ESLint reports inside planted functions and in test files is left out of the keys, and `tasks/typescript.md` names it.

To compare: `git diff 8f70b981 7abd37c0 -- eval/fixtures/review`.

## Changes to the Go tasks

Coach did not run on them before the plan was fixed. Two agents who held the answers reviewed them for quality. Sentences that asked for the very behavior that a planted problem breaks were then taken out of the requests, before any agent ran on a task. That can make the problems harder to find, for every method. The [list](../../../eval/fixtures/review/go/README.md#changes-before-the-folders-were-final) has the old and new wording.

## The runs, and what did not go by the plan

On 1 January 2027 (UTC) the pilot ran from 22:34 to 22:40. [The comment with the plan's hash](https://github.com/lousy-agents/coach/pull/1603#issuecomment-8292728651) was posted at 22:42, and the runs that count began at 22:50. The last try ended at 00:02 on 2 January. The runner then pushed the hash of the raw records to `review-study-results` and started the labellers. [The comment with that hash](https://github.com/lousy-agents/coach/pull/1603#issuecomment-8294357136) followed at 00:10, after the labelling and before any grading. Nobody looked at results by method before that.

- **`go-08` never finished.** In all six tries the runner could not store the author agent's record. It is one of the four tasks without planted problems. The records are not in the list of raw records. The cause is a mistake in the setup, in the same place all six times: the record's `task.source` was empty, and the schema refuses that. The runner fills it from `inspired_by` in the task file, and that list became empty for `go-08` when the Go tasks were replaced on 1 January, because nothing in the list of public mistakes fits a task without planted problems. The host check runs one pilot task per language, and the runner's specs ran one sample task, so neither met an empty list. `go-08` stays failed and was not run again. The task file stays as it is, because the plan names its hash. The runner now writes `none stated`, and a spec takes every task of the study through a whole block (R61).
- **What the evidence for `go-08` is.** Its records are not published. The cause comes from the runner's fault log on the owner's computer, which has the same message for all six tries. The comment with the hash of the raw records says “five times out of five”. Six is right, [a second comment](https://github.com/lousy-agents/coach/pull/1603#issuecomment-8294361967) corrects it, and the first one stays unedited because the analysis checks that.
- **`ts-02` is left out.** The privacy scan held back two of its records for something that looks like a token. A block counts whole or not at all.
- **The labels.** `review-matcher-errors` refuses to work while a record is held back and not at hand. So it ran on a copy of the records without the two notices of `ts-02`. None of the 50 findings that the labellers saw comes from that task, and the program checked the draw as usual.
- **The plan did not foresee that the author would fix nearly everything.** It lists the risk, and counts a problem that is gone before the review as missed for every method. That rule stays, and so do its shares and labels. The report now leads with the 3 problems that were left (R60), because the shares alone would mislead.
- **Not done:** nobody outside the build has followed `REPRODUCE.md`, which the design asked for. Agents that had not built the study followed its first step. The ledger has no `review_study` line, because no command writes one: the records and `analysis.json` in `eval/review-study/` are the record.
- **Added after the results:** the check of all 97 findings against the code, which is marked as exploratory wherever it appears. So are the tokens per changed line, added on 2 January when the owner asked why Go used more tokens than TypeScript.
