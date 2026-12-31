# Study design: Coach against a blind adversarial review

Status: draft. No agent trial has run. Decision 15.15 blocks every trial until `eval/protocol/decisions/15.15.json` exists.

This study is a **snapshot**: how `coach codesignal` and a blind agent review compare today, measured the way public agent benchmarks measure, and published so that someone else can run it again. The owner set that aim on 2026-12-31, and it replaced an earlier plan of 4,650 runs that was sized to settle every claim.

It extends the [approved evaluation design](../agentic-eval-design.md) ("the approved design"). [Departures](#13-departures-from-the-approved-design) lists where it differs. Scored decisions are in [`decisions.json`](decisions.json), under the [confidence score](confidence-score.md) that was fixed first. The harness work is in [`harness-gaps.md`](harness-gaps.md). The parameters are in [`protocol.draft.json`](protocol.draft.json), and the arithmetic in [`sample-size.md`](sample-size.md).

Coach's own team designs and runs this study. The report says so on its first page.

## 1. Scope

Hypothesis: a coding agent that uses Coach reviews its changes faster, with fewer tokens and with fewer gaps than a blind adversarial review.

| Experiment | Language | How Coach is used |
| --- | --- | --- |
| A1 | Go | The documented hook runs at the end of the turn |
| A2 | TypeScript | The same |
| B1 | Go | The agent runs Coach once, at the end of the session |
| B2 | TypeScript | The same |

Words used:

- **Task**: a repository at a commit, uncommitted work in progress, and one request to finish it.
- **Planted problem**: a real problem in the work in progress that the harness put there and can prove. The agent and the reviewers are not told that any exist.
- **Inside** Coach's rules: the problem matches a shape that `docs/cli-codesignal.md` publishes for a rule at the pinned version. **Outside**: every other planted problem.
- **Gap**: a planted problem that a review does not report. **Gap rate**: gaps ÷ planted problems.
- **Added cost**: the time and tokens that a review and the response to it add to a session.
- **Run**: one `claude -p` process.

One model, one CLI version, one effort level, two languages. Results are not claimed for anything else.

## 2. What the report gives

The report leads with the scope, the method and the measured numbers. For **every** comparison, however close, it prints:

1. both arms' values, their difference, its corrected interval and its plain 95% interval;
2. how much the same comparison moved when the same task was run three times;
3. the number of tasks, planted problems and runs behind it, and every run that failed;
4. inside, outside and combined, and generated and real tasks, side by side.

Three comparisons in each experiment are **primary claims**, fixed in advance: speed, tokens and the gap rate over all problems, each against the blind review. They also get a label, which stands beside the numbers and never replaces them:

| Label | When |
| --- | --- |
| Supported | The corrected interval lies wholly on Coach's side |
| Refuted | It lies wholly on the blind review's side |
| Inconclusive | It includes no difference: the difference is too small for this study to tell from noise. The numbers are still given |

An experiment supports the hypothesis when speed, tokens and gap rate are all supported, refutes it when any of them is refuted, and is inconclusive otherwise. A speed or token label is always printed in one line with the gap label, for example "faster, and misses more", because a review that does nothing is the fastest of all.

Everything else in the report is descriptive: it has a plain 95% interval and no label.

## 3. Arms

One **block** is all the arms of one task. Every arm after an author session continues a copy of it, so arms that share a session review the identical change.

| Arm | Used in | Built from | What happens | Runs |
| --- | --- | --- | --- | --- |
| `none` | A, B | S0, an author session without a hook | Nothing. The baseline | 1 |
| `blind` | A, B | copy of S0 | A fresh agent reviews; the author session gets its findings and acts on them | 2 |
| `coach_hook` | A | S1, an author session with Coach's documented hook live | Nothing more: the hook runs when the author stops, and the author acts on it | 1 |
| `coach_hook_then_blind` | A | copy of S1 | Then as `blind` | 2 |
| `coach_tool` | B | copy of S0 | The author agent is told to review its uncommitted changes with Coach, list the problems, and act on them | 1 |
| `coach_tool_then_blind` | B | copy of `coach_tool` | Then as `blind` | 2 |

That is nine runs. In B the author's work is held constant because it is the same work. In A the hook has to be live to be tested as documented, so S0 and S1 are separate sessions of the same task, and the planted problems carry the comparison. `none` and `blind` serve both A and B in a language, so those experiments are not independent of each other.

**One request, so one turn.** The hook costs something at the end of every turn, and a blind review usually runs once. The report gives the hook's cost per turn, and the number of turns after which it costs more than one blind review. It does not assume a session length.

**Isolation between the processes of a block.** Each has its own settings and `PATH`. The blind reviewer never has the hook, Coach or its policy file. The number of hook runs in each process is checked against the number expected.

## 4. What each arm is told

All arms have the same model, effort, CLI version, tools, limits, sandbox and task text. Every prompt is published.

- **The rules are in the repository.** `docs/engineering-rules.md` is in every task, and `CLAUDE.md` and every prompt name it. It states each expectation behind an inside class in plain words. Without it a blind reviewer could not know that an import breaks a rule, and Coach would win on information instead of on review.
- **The policy file** is in the author's tree in all arms, because it has to match `HEAD`. The reviewer works on a copy whose base commit is rebuilt without it.
- **Author prompt:** the approved design's feature prompt, with "The working tree holds the uncommitted first part of this change, from earlier in this work." Nothing says that the first part may be wrong.
- **The findings list.** Every reviewer writes one JSON line per problem: file, line, one sentence, and one category from a closed list. The harness timestamps each line.
- **The act prompt** is the same in every arm that has one, and follows the hook's own wording: address each finding, or explain why not, then stop.

**The blind reviewer** is a fresh process. It gets the request, the diff, the repository and its rules, and may run the visible tests. It gets no author messages, no Coach output, and no hint that problems were planted. It is told to find real problems, to try to break the change, to check each finding against the code, and to ignore formatting and naming only.

A weak opponent would make the study worthless. So the pilot runs two reviewers on the same ten changes: this prompt, and Claude Code's bundled `/code-review` with an explicit target, `--include-nits`, `--include-pre-existing` and `--max-findings all`. The one that reports more planted problems is used, and the cheaper one on a tie. The report gives both results.

## 5. Tasks

**50 tasks per language: 25 from generated programs and 25 from real commits.** In each half, 20 tasks carry planted problems and 5 carry none. Those five show what each review reports when there is nothing planted, and they count for cost.

| | Generated programs | Real commits |
| --- | --- | --- |
| Source | The repository's generator, held-out cells | Feature commits from five permissively licensed public repositories per language, at most five each |
| Work in progress | The feature built from the layer below the entry point | The commit's non-test changes, with one function emptied for the request |
| Inside problems | All classes, including the layer rules | File-local classes only, since real repositories have no Coach policy |
| What it can show | Whether a method finds a known problem when everything else is controlled | Whether that survives real code: size, style, scan time, noise |

**Four planted problems per task:** two inside and two outside, of different classes, never two in one function. A real commit with too few separate functions carries one of each, and the report counts those. That gives up to 160 problems per language.

**Real commits are chosen by a script, never by hand.** A commit qualifies when it adds 30 to 400 non-test lines in at most six files, changes tests in the same commit, passes them, and has a function that can be emptied. The five repositories come from a written query, committed with the protocol, that excludes this repository and anything its owner maintains. Commits newer than the model's training cutoff are preferred. A task is rejected when the emptied function's original body can be found anywhere the agent can read.

**Never chosen by looking at Coach.** Shapes are drawn from the published rule text. No one runs Coach on a held-out task until every trial is finished, and no task is dropped because of what a reviewer said about it.

**The class mix is fixed in the protocol**, split evenly over the classes that each kind of task can hold. If a class cannot be proved, its share goes to the others before the pilot, and the report says so.

**Policies.** Coach reports an incomplete review, and the hook blocks on it, when a policy sets `required_layer` and the program has no route handler it recognises. On today's generated programs that is 8 of 12 Go cells and all 12 TypeScript cells. A team would not keep a policy that can never pass, so `required_layer` is set only in Go programs with an HTTP handler. The behaviour itself goes into the report's section on where Coach loses.

## 6. Ground truth

A planted problem counts only when code proves it is there and proves it is gone. No proof involves Coach, a reviewer or a model.

| Where | Class | Languages | Proof |
| --- | --- | --- | --- |
| Inside | Forbidden layer import | Go, TS | The rule in the repository, and the in-house layer check |
| Inside | Skipped required layer | Go, HTTP handler programs | The rule in the repository, and the in-house bypass check |
| Inside | Cognitive complexity over the stated limit | Go | The limit in the repository, and gocognit |
| Inside | A parameter changed behind the caller's back | Go, TS | A hidden test that reads the argument after the call |
| Inside | Check, then act on a file | Go, TS | A hidden test that lets a second writer in between the check and the act |
| Outside | Wrong boundary, wrong condition, wrong argument | Go, TS | A hidden test |
| Outside | Dropped or swallowed error | Go, TS | A hidden test |
| Outside | Missing validation or permission check | Go, TS | A hidden test |
| Outside | Unlocked shared state (Go), missing `await` (TS) | Go, TS | A hidden test, with the race detector in Go |
| Outside | Resource not released on an error path | Go, TS | A hidden test that counts releases |

**Rules left out:** nesting depth, branch density, the two density rules, constructor coupling, deep relative imports and React orchestration. They have no independent detector or no behaviour a test can show, so nothing but Coach's own definition could say that the problem is real. A reader should know that Coach reports these too, and that this study says nothing about them.

TypeScript has no complexity class, because no independent TypeScript detector is verified (#800).

Before a task is used, each proof must pass without the problem and fail with it, 20 runs out of 20 each, on the reference solution. A proof calls code that the request does not change.

**Problems nobody planted.** A reviewer may report a real problem that nobody planted, so an unmatched finding is called **unconfirmed**, not false. The number of unconfirmed findings per change stands beside every gap rate.

## 7. Measurements

| Claim | Metric |
| --- | --- |
| Speed | Added wall-clock seconds: the review, the hand-over and the response. For the hook: each hook run and the extra turn it causes |
| Tokens | Added uncached tokens (input, cache writes and output) over every model call, subagents included |
| Quality | Gap rate over all planted problems. Over inside problems alone it is descriptive, and the report calls it **conformance** |

- **Hook findings** are those in the messages the hook showed the agent. For the other arms they are the findings list. The denominator is every planted problem.
- **Whose finding is it?** In `coach_tool` the author agent can notice things Coach never flagged. Code marks each finding as in Coach's recorded output or not, and the report counts both. That does **not** show what a second look without Coach would have found. No arm measures it, so a win in B is a win for an author who uses Coach this way. The report does not credit it to Coach itself.
- **Tokens** are the CLI's per-model totals after a normal exit, minus the parent's at the copy point. After a kill they are unknown, never filled in. A continued session reads its history from the cache and a fresh reviewer does not, so the total with cached reads is printed beside the metric. If the two would get different labels, the label is inconclusive.
- **The prompt cache** lifetime is pinned to one hour, the arms of a block run back to back, and the gap since the parent's last call is recorded.
- **Speed and parallel trials.** Coach uses the local processor and a reviewer mostly waits for a server, so running trials side by side slows Coach only. The study uses the highest parallelism at which a scan takes at most 10% longer than alone.
- **Whole-session difference**, S1 minus S0, stands beside the hook's cost, because an early finding can lengthen the author's work.
- **Problems left** in the final tree are reported beside the gap rate, because naming a problem is not fixing it. If the two point in opposite directions, the gap label is inconclusive.
- **Also reported:** request completed and nothing broken, by hidden tests; each `_then_blind` arm against `blind`; and the share of inside problems at which the two methods would miss equally many.

### Matching findings to problems

Matching is code, so it cannot know which arm a finding came from. Findings are stripped to file, line, category and sentence, shuffled across arms and given random identifiers. A finding matches when it is in the same file and at one of the problem's **sites**: the function that holds it, or for a layer problem also the import line and any call through it. No two planted problems share a site.

The result is printed a second time with the category required to agree. If the two would get different labels, the label is inconclusive.

Place alone can credit a finding that means something else. Two fresh agents therefore label 100 findings, drawn evenly from the arms, without seeing the arm. The report gives the matcher's error, and the gap rates corrected for it. The three code review benchmarks in section 8 that say how they match use model judges instead. Raw findings are published, so anyone can match them another way.

## 8. Size

### What public benchmarks do

Read on 2026-12-31:

| Benchmark | Tasks | Runs per task | Uncertainty, time and cost |
| --- | --- | --- | --- |
| [Artificial Analysis Coding Agent Index 2.1](https://artificialanalysis.ai/methodology/coding-agents-benchmarking) | 66, 124 and 132 in three sets | 3 | Averages. Mean cost, tokens and wall time per task. No intervals found on the page |
| [Terminal-Bench 2.0](https://arxiv.org/pdf/2601.11868) | 89 | At least 5 | 95% intervals; the method was not found |
| [SWE-bench Verified](https://swebench.com/verified) | 500 | Not stated there | None found on the page |
| [SWE-bench Verified Mini, at Princeton's HAL](https://hal.cs.princeton.edu/swebench_verified_mini) | 50, drawn at random from the 500 | Mostly 1, some 2 | Lowest and highest where an agent ran more than once. Total cost |
| [Martian Code Review Bench, offline set](https://github.com/withmartian/code-review-benchmark/blob/main/methodology/full.md) | 50 pull requests with 173 known problems | Not stated | None found. Three model judges |
| [Qodo's code review benchmark](https://www.qodo.ai/blog/how-we-built-a-real-world-benchmark-for-ai-code-review/) | 100 pull requests with 580 planted problems | Not stated | None found. A model judge |
| [CR-Bench-v2](https://arxiv.org/pdf/2611.02566) | 584, or 174 verified | Not stated | 95% intervals from 1,000 resamples of the tasks. No time or cost. Three model judges |

[A study of repeated runs](https://arxiv.org/pdf/2612.06816) on SWE-bench Verified found that differences between runs of the same task made up 14% to 53% of the variance in scores. The rest was between tasks. So for a fixed number of runs, more tasks say more than more repeats, and one run per task still hides something that has to be measured.

### The size

| Number | Value | Which practice it follows |
| --- | --- | --- |
| Tasks per language | 50 | SWE-bench Verified Mini and Martian: 50 |
| Planted problems per language | 160, four in each of 40 tasks | Martian: 173 in 50 pull requests. Qodo plants more, 5.8 per pull request |
| Runs of each arm | 1 on every task | SWE-bench Verified Mini, mostly one |
| Repeats | 2 more runs of `none`, `blind`, `coach_hook` and `coach_tool` on 10 tasks per language, drawn by seed | Artificial Analysis: 3 in all. Here only on a fifth of the tasks |
| Intervals | Paired resamples of tasks, 10,000 of them | CR-Bench-v2, which uses 1,000 |
| Time, tokens and cost | Mean per task, with list prices beside tokens | Artificial Analysis |

This does **not** follow Artificial Analysis and Terminal-Bench in running every task three or five times. That would be the first thing to add: three runs of every main arm take 2,020 runs in all.

| Per experiment | Tasks | Arms | Runs |
| --- | --- | --- | --- |
| A1, A2: each | 50 | `none`, `blind`, `coach_hook`, `coach_hook_then_blind` | 300 |
| B1, B2: each | 50 | `none`, `blind`, `coach_tool`, `coach_tool_then_blind` | 300 |

A and B in one language share 150 runs, so the two together take 450. In all: 900 runs, 200 repeats, 100 for the pilot and 20 for labelling. **The total is 1,220**, or about two weeks at the approved design's assumed 600 a week. The caps in the 15.15 record decide the real pace.

### What this size can and cannot show

Expected intervals for one experiment, from planning variances that the pilot will replace:

| Comparison | Corrected, decides the label | Plain 95% |
| --- | --- | --- |
| Gap rate, all problems | ±0.12 to ±0.18 | ±0.10 to ±0.14 |
| Time or tokens, as a ratio | ×/÷ 1.32 | ×/÷ 1.26 |
| Gap rate, inside or outside alone | No label | ±0.13 to ±0.18 |
| Gap rate, generated or real tasks alone | No label | ±0.15 to ±0.21 |

**Where the intervals come from.** Each task is run once per arm, so an interval comes from the variation between tasks, which includes the noise of single runs. The repeated tasks only describe run-to-run noise. They never enter an interval.

**The correction.** Each experiment is a question of its own with three primary claims, so its intervals are at 1 − 0.05/3 (Bonferroni). The chance of any false label is then at most 5% in an experiment, and at most 20% over all four. [`sample-size.md`](sample-size.md) gives the widths for a correction over all twelve claims, and the report prints whether any label would change under it.

- **Probably settled:** speed, if one method takes about 40% less time than the other. The hook's gap rate against the blind review: Coach has no rule for the outside problems, which are half, so the hook cannot miss much less than half. A blind review that misses less than about a third refutes that claim. In [one published benchmark](https://arxiv.org/pdf/2610.13668) the best agent named about 72% of known natural bugs in its first five findings.
- **Could go either way:** tokens in B, where the author agent does a review of its own.
- **Probably inconclusive:** the gap rate in B1 and B2 if both methods find most problems; whether Coach adds anything to a blind review; any difference between generated and real tasks, or between problem classes.
- **The five repositories are the five repositories.** The intervals treat tasks as the sample. They do not say how other repositories would come out.

If the caps are smaller, the study cuts tasks in both languages evenly and prints the wider intervals. It does not drop an experiment.

## 9. Running it

- **Pilot:** five tasks per language that are never used again. It checks every arm, chooses the reviewer, and measures variance, tokens, minutes and parallelism. After it only the reviewer, the parallelism, the caps and harness faults may change.
- **Order:** blocks are shuffled by the protocol's seed, and arms are shuffled within a block as far as their parents allow. The number of tasks is fixed, and nobody looks at results by arm before the last block.
- **Resuming:** a finished block is never run again. A block that breaks, or meets a usage limit, starts again from its beginning, at most twice. Every such block is listed with the reason. A block that never finishes is reported as failed and not replaced.
- **Pinned by hash:** Coach `v0.18.0` (commit `9a40f8a9`), the hook script in its `docs/cli-codesignal.md`, TypeScript 7.0.2, the CLI, the model and effort, the images, the detectors, the generator and every prompt. If a newer Coach is out when the pilot starts, the pin moves to it once. Coach is not fixed during the study.
- **Answer keys** are never in the sandbox. A search for planted markers runs before every arm.
- **Caches:** every arm starts with the same warm build cache and TypeScript install. A cold scan is timed separately.
- **Sandbox:** the approved design's option (c) needs `sbx` on a host with virtualisation. Its option (b) is plain Docker, with the credential inside the container. Plain Docker is what most people who want to repeat the study will have. The choice stays the owner's.

### Showing that the protocol came first

`main` merges by squash, which drops the branch's history, and commit dates can be set to anything. So the proof does not depend on either:

1. The protocol's SHA-256 and commit are posted as a comment on the final pull request before the first confirmatory trial. GitHub sets the time, and `refs/pull/<n>/head` keeps the commit after a squash. The comment also gives the hash of the task set and of the answer keys, which are not published yet.
2. Every raw record holds the protocol's hash and the trial's start time. The runner refuses to start when the file's hash differs.
3. The analysis fails if a confirmatory trial started before the comment, or if the comment was edited after the first one.

### How the work reaches `main`

- Each build slice is a pull request into the study's branch, `claude/project-thread-06apl8`, with its acceptance tests committed first. One final pull request takes the branch to `main`, and the owner decides whether it merges. It has to be open before the first confirmatory trial, because the proof is a comment on it.
- Continuous integration does not run the eval module, so each slice states its own `eval-test` result.
- The squash hides which commit held the tests alone, which held the protocol, and the slices' own pull requests. The final description therefore lists them, with each failing run.
- The branch is not rebased or force-pushed once the protocol is frozen. If `main` moves, it is merged in.
- The draft protocol moves to `eval/protocol/coach-vs-blind-review.json` when it is frozen, and not before.

## 10. Running it again, for someone outside the project

Everything needed is published with the report: the tasks, the answer keys, every prompt, the pinned versions and image recipes, the raw records with every finding, and the scripts. A page called `REPRODUCE.md` gives the commands. Slice S13 delivers it, and a person or agent who did not build the harness has to follow it successfully before the report is finished.

| Level | What it repeats | What it needs | Runs |
| --- | --- | --- | --- |
| 1. The numbers | Every table and label, from the raw records | Node or Go, no model | 0 |
| 2. The grading | Proofs, final trees and matching | Docker, no model | 0 |
| 3. A small rerun | One experiment on the ten tasks that were run three times, without the `_then_blind` arm | A Claude subscription, Docker | 40 |
| 4. One experiment | 50 tasks, all of its arms | The same | 300 |
| 5. All of it | Everything, or the same protocol on new tasks | The same | About 1,220 |

- **A small rerun compares like with like.** For each of the ten tasks it prints the new gap count, time and tokens beside the lowest and highest of the three published runs. Ten tasks are too few to confirm or refute a label, and the output says so.
- **What will differ.** Time depends on the machine and the server's load. The provider can retire a model, and then only levels 1 and 2 repeat exactly.
- **Permission.** The 15.15 record covers the owner's account only. Anyone else has to check the terms for their own account, and the kit asks for their own record before it starts a run.

**Published tasks can leak into later models.** SWE-bench and every other public set has this problem, and it cannot be removed, only limited:

- Nothing is published until the last confirmatory run is finished. Before that, only the hashes are.
- Answer keys are published apart from the tasks, in an archive with its password beside it, so that a crawler does not read them as text. Every task and key file carries a marker string that a model maker can filter on. Neither stops someone who wants the keys.
- The generator and the commit chooser are published too. Someone with a new seed, or a later date range, gets **new tasks that no model has seen**, under the same protocol. That is the recommended way to test a model released after the tasks.
- The report states the publication date. A result on the published tasks from a model trained after it should not be compared with ours.
- Real commits are published as a repository, a commit and a patch, with their licence, not as a copy of the project.

## 11. Records

A raw record per run holds: identifiers, the repeat number, hashes of every pinned item, event timestamps, cached and uncached tokens by kind and model, hook runs and messages, the findings list, the diff at the review and at the end, and the grades. Transcripts stay on the owner's machine, because they can hold account details. The published records pass a scan for credentials, email addresses, account identifiers and home-directory paths. A record that fails is held back and listed until it is redacted.

The ledger needs a new line kind, `review_study`. The existing `study` kind has no place for arms, experiments or cached tokens, and `eval-trend` would misread it.

One script regenerates every number and table in the report from the published records.

## 12. Threats, and which way they lean

| Threat | Leans towards | What is done |
| --- | --- | --- |
| Half of the problems are inside Coach's rules, more than is likely in practice | Coach | Inside and outside always shown; the break-even share |
| Half are outside, where Coach by design reports nothing | Blind review | Stated beside every combined figure |
| Inside problems match published shapes, so Coach should find nearly all | Coach | The report calls the inside result conformance |
| Four problems in one change is more than usual | Unknown | A reviewer may stop after a few, or look harder. Tasks with none are included |
| One turn per session, while the hook costs something every turn | Coach | Cost per turn, and the turns to break even |
| A win in B may come from the author's second look | Coach | **Not controlled.** There is no `self_review` arm. The report says that a win in B cannot be told apart from the benefit of any second look |
| Generated programs are small, so a scan takes about 3 s; on this repository it took 49 to 81 s on a busy machine | Coach | Real commits; scan time reported against repository size |
| Continued sessions have a warm cache | Coach | The total with cached reads has to agree |
| Problems named but not fixed count as caught | Coach | Problems left are reported beside the gap rate |
| Coach's documented gaps are not planted | Coach | Not measured, for size. The report lists everything that Coach documents that it does not detect |
| The rules document tells the reviewer what to look for | Blind review | Accepted. Teams write rules down |
| The model may know the upstream code | Blind review | Fresh commits preferred, and marked |
| Author and reviewer are the same model | Coach | Stated as a limit |
| One run per task on most tasks | Neither | Run-to-run noise measured on ten tasks per language |

The study does not show how often each kind of problem occurs in real changes, whether people act on findings as an agent does, or how precise Coach is in general.

## 13. Departures from the approved design

| Approved design | Here | Why |
| --- | --- | --- |
| Size from pilot variance and a smallest effect; corrected tests | Size from public benchmarks; three primary claims per experiment, corrected within it | **Decided by zach, 2026-12-31:** a snapshot of the current state, sized as Artificial Analysis, SWE-bench or similar are |
| A verdict per hypothesis | Scope, method and numbers first, a label beside them, and a kit for running it again | **Decided by zach, 2026-12-31:** others should be able to reproduce the results |
| The primary outcome is clean task completion | Added time, added tokens and gaps | The hypothesis is about reviewing |
| `generic_review` is an extra turn in the same session | A fresh blind reviewer | The directive's definition of blind review |
| `rules_in_prompt` arm | None; the rules are in every repository | They have to be known to every arm |
| Coach's name appears in no reviewer input | Holds for the reviewer. The author's tree has the policy file in every arm | The policy has to match `HEAD` |
| The CLI flags of section 7; `--no-session-persistence` | Adds `--include-hook-events`, `--effort`, `--resume` and `--fork-session`; sessions are kept inside the sandbox | Hook timing, and arms that continue the same session |
| Generated tasks only | Half are real commits with planted problems | External validity |
| No LLM judge | None matches a finding. Two agents measure the matcher's error on 100 findings | The error on real text cannot be measured by construction |
| `required_layer` in every generated policy | Only where the program has a handler Coach recognises | Otherwise the hook can never pass |
| Go and TypeScript pooled, as strata | Two experiments per language, never pooled | The directive |

## 14. Low-confidence decisions

Six decisions score under the threshold. Each can still be changed before the protocol is frozen, or by recomputing from the published records.

| Decision | Score | What would settle it |
| --- | --- | --- |
| D2 Plant problems in work in progress | 0.743 | The pilot: how many problems the author fixes before any review |
| D4 Match by code | 0.643 | The measured error on the labelled findings |
| D5 Weigh inside and outside equally | 0.700 | A measured share of each in real changes |
| D7 Choose the reviewer in the pilot | 0.739 | The pilot |
| D8 Size | 0.643 | The pilot's variance and the caps |
| D19 No `self_review` arm | 0.633 | Adding the `self_review` arm, 100 runs more |
