# Study design: Coach against a blind adversarial review

Status: draft. No agent trial has run. Decision 15.15 blocks every trial until `eval/protocol/decisions/15.15.json` exists.

This study extends the [approved evaluation design](../agentic-eval-design.md) ("the approved design"). Where it differs, [Departures](#15-departures-from-the-approved-design) says so and why. Scored decisions are in [`decisions.json`](decisions.json), under the [confidence score](confidence-score.md) that was fixed first. The harness work is in [`harness-gaps.md`](harness-gaps.md), and the frozen parameters will be in `eval/protocol/coach-vs-blind-review.json`; the draft is [`protocol.draft.json`](protocol.draft.json).

Coach's own team designs and runs this study. The report says so on its first page.

## 1. Questions

The hypothesis: a coding agent that uses Coach reviews its changes faster, with fewer tokens and with fewer gaps than a blind adversarial review. Four experiments test it, and each has its own result:

| Experiment | Language | How Coach is used |
| --- | --- | --- |
| A1 | Go | The documented hook runs at the end of every turn |
| A2 | TypeScript | The same |
| B1 | Go | The agent runs Coach once, at the end of the session |
| B2 | TypeScript | The same |

Each experiment makes three separate claims: **speed**, **tokens** and **quality**. The hypothesis is supported in an experiment only when all three claims are. A refuted or an inconclusive result is reported as prominently as a supported one.

## 2. Words used

- **Task**: a repository at a commit, uncommitted work in progress, and two requests to finish it. The unit of analysis is the task, clustered by its source: a generated program or a real repository.
- **Planted problem**: a real problem in the work in progress that the harness put there and can prove. The agent and the reviewers are not told that any exist.
- **Inside** Coach's rules: the problem matches a shape that `docs/cli-codesignal.md` publishes for a rule at the pinned version. **Outside**: every other problem, including the gaps that the document lists for a rule.
- **Gap**: a planted problem that is present when the review happens and that the review does not report.
- **Problem left**: a planted problem that is still in the final tree.
- **Added cost**: everything after the point where the no-review arm would have stopped, and because of the review.

## 3. Arms

One **block** is all the arms of one task. Two author sessions are run per block. Every other arm continues a copy of one of them, so arms that share a session review the identical change.

- **S0**: the author session without a hook: request 1, then request 2.
- **S1**: the same with Coach's documented hook live, which can fire at the end of each request.

| Arm | Used in | Built from | What happens |
| --- | --- | --- | --- |
| `none` | A, B | end of S0 | Nothing. The baseline |
| `blind` | A, B | copy of S0 | A fresh agent reviews; the author session gets its findings and acts on them |
| `coach_hook` | A | S1 | Nothing more: the hook already ran |
| `coach_hook_then_blind` | A | copy of S1 | Then as `blind` |
| `coach_tool` | B | copy of S0 | The author agent is told to review its uncommitted changes with Coach, list the problems, and act on them |
| `coach_tool_then_blind` | B | copy of `coach_tool` | Then as `blind` |
| `self_review` | B, secondary | copy of S0 | The `coach_tool` prompt with the Coach sentences removed, and no Coach. It separates Coach from a second look |

This is how review quality is separated from the author's skill: in B, the author's work is held constant because it is the same work. In A the hook has to be live to be tested as documented, so S0 and S1 are separate sessions of the same task, and the planted problems, not the author's own mistakes, carry the comparison.

`none` and `blind` serve both A and B in a language, so the two experiments are not independent of each other. The report says so.

**Two requests per task.** The hook costs something at the end of every turn. With one request it would run once, and the study would understate its cost.

**The blind review runs once, at the end of the session, in A as well as B.** That is how teams use one, and running it after every turn would inflate its cost.

**Not in the study:** a hook that fires in the middle of a turn, which is not the documented hook, and a generic extra turn yoked to the hook, which the approved design's H4c already covers.

## 4. What each arm is told

All arms: same model, effort, CLI version, tools, limits, sandbox and task text. Coach is on `PATH` only in the `coach_*` arms, in S1 and its copies.

**Every repository states its own rules.** `docs/engineering-rules.md` is in every task and is named in every author and reviewer prompt. It gives the layer directions and the complexity limit. Without it, a blind reviewer could not know that an import breaks a rule, and Coach would win on information instead of on review. The Coach policy file stays in the tree in all arms. The hook script is not in the tree in any arm; it is a root-owned file outside it.

**Author prompt.** The approved design's feature prompt, with "The working tree holds the uncommitted first part of this change, from earlier in this work." before the request. Nothing says that the first part may be wrong.

**The findings list.** Every reviewer, blind or Coach-using, writes one JSON line per problem as soon as it is confident in it: file, line, one sentence, and one category from a closed list: `correctness`, `error_handling`, `concurrency`, `security`, `resource`, `api_contract`, `state`, `architecture`, `complexity`, `tests`, `other`. The harness timestamps each line. The list gives all arms the same output contract, and the timestamps show how long a review took to find what it found.

**The act prompt** is the same in every arm that has one, and follows the hook's own wording: address each finding, or explain why not, then stop. One pass, as the hook allows.

### The blind reviewer

It is a fresh `claude -p` process. It gets the two requests, the diff, the repository and its rules, and may run the visible tests. It does not get the author's messages or reasoning, any Coach output or mention, or any hint that problems were planted. It is told to find real problems, to try to break the change, to check each finding against the code, and to leave style alone.

A weak opponent would make the study worthless, so the reviewer is chosen by a fixed rule. The pilot runs two candidates on the same pilot changes: the study's own prompt, and Claude Code's bundled `/code-review` in a fresh session at the study's effort. The one that reports more of the planted problems is used. On a tie, the cheaper one is.

## 5. Tasks

Each task is one of two kinds, half and half in each language.

| | Generated programs | Real commits |
| --- | --- | --- |
| Source | The repository's generator, held-out cells | Feature commits from permissively licensed public repositories pinned by commit |
| Work in progress | The feature built from the layer below the entry point | The commit's own diff, with two of its functions emptied for the two requests |
| Outside problems | Operators on the feature code | The same operators on lines the commit added |
| Inside problems | All classes, including the layer rules | File-local classes only, since real repositories have no Coach policy |
| What it can show | Whether each method finds a known problem when everything else is controlled | Whether the result survives real code: size, style, scan time, noise |
| What it cannot show | How the methods do on real code | How often each kind of problem occurs in practice |

**Real commits are chosen by a script, never by hand.** A commit qualifies when it adds 30 to 400 non-test lines in at most six files, changes tests in the same commit, passes them, and has at least two functions that can be emptied. At most three commits come from one repository. Repositories come from a list committed with the protocol, built by a written query, that excludes this repository and anything its owner maintains. Commits newer than the model's training cutoff are preferred, and results are also given for those alone, because a model that remembers the upstream code would have an unfair advantage.

**Planted problems per task.** Three tasks in four carry two problems, one inside and one outside. The fourth is a control with none, so that a reviewer who always reports two things gains nothing. All tasks count for cost. Only tasks with planted problems count for gaps.

**Never chosen by looking at Coach.** A shape is drawn from the published rule text. No one runs Coach on a held-out task until every trial of the study is finished, and a task is never dropped because of what Coach or a reviewer said about it.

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
| Outside | A documented gap of an inside rule | Go, TS | The proof of that rule's class |

TypeScript has no complexity class, because no independent TypeScript detector is verified (#800).

Before a task is used, its proof must pass on the version without the problem and fail on the version with it, 20 runs out of 20 each. The clean version must pass all the hidden tests and report nothing in the independent detectors.

**Problems nobody planted.** The author may add its own. Hidden tests and the independent detectors count those separately, per arm. A reviewer may also report a real problem that nobody planted, so an unmatched finding is called **unconfirmed**, not false (section 8).

## 7. Metrics

| Claim | Primary metric | Smallest effect worth claiming |
| --- | --- | --- |
| Speed | Added wall-clock seconds | 25% less than `blind` |
| Tokens | Added uncached tokens: input, cache writes and output, over every model call | 25% less than `blind` |
| Quality | Gap rate: planted problems present at the review and not reported ÷ planted problems, with inside and outside weighted equally | 0.10 lower than `blind` |

The confirmatory comparison in A is `coach_hook` against `blind`, and in B `coach_tool` against `blind`.

**Time** runs from the moment the no-review arm would stop to the end of the last action. For the hook, that is each hook run plus the extra turn it causes, read from event timestamps. For the others, it is the review, the hand-over and the act turn. Time spent waiting for a usage limit is excluded and listed. Coach uses the local processor and the reviewer mostly waits for a server, so running trials side by side slows Coach only. The pilot finds the highest parallelism at which a Coach scan takes at most 10% longer than alone, and the study uses that.

**Tokens.** Cached reads are reported beside the primary metric, never added in silently. A continued session reads its history from the cache and a fresh reviewer does not, which favours Coach on uncached tokens. So a token claim also has to hold on the total with cached reads included. If the two disagree, the worse one is the verdict. The CLI's per-model totals for a continued session include the earlier calls of that session, so the harness subtracts the total at the copy point.

**Gap rate.** What counts as reported: for the hook, the findings in the message it showed the agent; for the other arms, the findings list. The denominator is every planted problem, so an author who happens to fix one does not change who is counted.

**The weight of inside and outside.** Half and half is a choice that favours Coach: section 6 gives inside problems far more weight than they are likely to have in real changes. So the report always gives inside, outside and combined, and the **break-even share**: how large the inside share of problems would have to be for the two methods to miss equally many. A supported quality claim is worded with that share.

**Speed at equal quality.** A review that stops early is fast. Three guards:

1. A sentence that says Coach is faster or cheaper also gives the difference in gap rate.
2. "Faster at equal quality" is written only when the 95% interval rules out a gap rate more than 0.10 higher than `blind`.
3. The time and tokens the blind review had used when it had first reported as many planted problems as Coach did on the same task. This is descriptive.

**Secondary:** problems left; request completed and nothing broken, by hidden tests; unconfirmed findings per change; gap rate among problems present; each `_then_blind` arm against `blind` on gaps, problems left and cost; `coach_tool` against `self_review`; new problems introduced while acting on a review.

## 8. Matching findings to problems

Matching is code, so it does not know or care which arm a finding came from. Findings are stripped to file, line, category and sentence, shuffled across arms, and given random identifiers first.

- **Strict match**: the same file, a line inside the function that holds the problem or within three lines of a problem's line, and a category that the problem's class accepts. The accepted categories are fixed per class in the protocol.
- **Lenient match**: the same file and function, any category.

A finding matches at most one problem. The hook's findings get a category from a fixed table of rule to category.

The strict match is primary. A quality verdict is written only if the lenient match gives the same verdict.

**The error rate is measured, twice:**

1. **Before any trial**, on at least 200 findings built from the planted problems with known answers: right place and problem, right place but wrong problem, wrong place but right problem, and unrelated.
2. **On real findings**, a random sample of 150 across arms, labelled by two fresh agents that see the problem and the finding but not the arm. They are scored against planted known answers of their own. These are model runs, so 15.15 covers them.

3. **Against what happened next.** When a problem disappears in the act turn, and a finding sits in its function, but no match was made, the matcher probably missed one. The analysis counts these per arm.

If the lower 95% bound of either sensitivity or specificity is under 0.90, or either differs between arms by more than 0.10, the quality claims are inconclusive.

This decision is low confidence. Published benchmarks mostly match with LLM judges: [one reports](https://arxiv.org/pdf/2610.13668) a kappa of 0.89 with people on 40 samples and [another](https://arxiv.org/pdf/2611.26942) 0.71, and [a third](https://arxiv.org/html/2603.23448v3) warns that location alone ignores what the concern is. Raw findings are kept, so they can be matched again another way without a new trial.

**Unconfirmed findings** are counted by code. How many are wrong is estimated by the same two labellers on a sample, and reported as a secondary estimate with their measured error. It never decides a claim.

## 9. Statistics

- **Analysis set.** Every task as assigned. Caps and timeouts count as they ended. A harness error is rerun once. A block with an arm that has no usable result is dropped from that arm's comparisons and listed.
- **Gap rate.** Paired difference per task, averaged over the two task kinds with equal weight, with standard errors clustered by source and Student's t on clusters minus two.
- **Time and tokens.** The ratio of mean added cost, with Fieller's interval on the paired data and the same clustering. A mean ratio is used because a silent hook adds no tokens, which has no logarithm.
- **Multiple comparisons.** Holm over the twelve confirmatory tests, four experiments by three claims, at a two-sided 0.05. Intervals in the report are adjusted to match. Secondary results carry plain 95% intervals and are not called significant.

**The verdict for a claim:**

| Verdict | When |
| --- | --- |
| Supported | The adjusted interval excludes "no difference" in Coach's favour, and the estimate reaches the smallest effect worth claiming |
| Refuted | The adjusted interval excludes that smallest effect. This covers "Coach is worse" and "any advantage is too small to matter" |
| Inconclusive | Neither |

The hypothesis in an experiment is **supported** when all three claims are, **refuted** when any one is refuted, and **inconclusive** otherwise. Generated programs and real commits are also reported apart. If their estimates point in opposite directions, the claim is worded for each kind and not for both.

### Sample size

Planning values, to be replaced by the pilot's. The variance of the paired gap difference is taken as 0.25; a planning simulation with one inside and one outside problem gave about 0.15.

| Difference to detect | Tasks with problems, per language, at the strictest Holm step, 90% power |
| --- | --- |
| 0.15 | 192 |
| **0.20** | **108** |
| 0.25 | 69 |

The plan is 108 tasks with problems and 36 controls per language: 144 blocks per language, 288 in all. The cost claims need fewer: 23 blocks if Coach halves the cost, with a standard deviation of 0.8 on the log scale.

A block is about ten agent invocations, so the plan is about 2,900. At the approved design's assumed 600 a week, that is about five weeks. The real figure comes from the caps in the 15.15 record and from the pilot.

**If the caps do not cover the plan,** the study claims less, in this order, decided before the confirmatory runs:

1. Drop `self_review`.
2. Drop `coach_hook_then_blind`.
3. Accept a detectable gap difference of 0.25, which needs 69 + 23 blocks per language.
4. Keep only the speed and token claims as confirmatory, with 32 blocks per language. Gap rates are then estimates, and the hypothesis can be refuted but not supported.

## 10. Pilot

Twelve blocks per language, six of each task kind, on tuning tasks that are never used again. It checks the integrity of every arm, and it measures variance, tokens, minutes, trials per five-hour window, the parallelism limit, the author's completion rate, and how often two S0 sessions on the same task differ. It chooses the blind reviewer.

The pilot may change: the sample size, the reviewer, the parallelism, the caps per trial, and any harness fault. It may not change the claims, the metrics, the smallest effects, the matching rules or the verdict table. If a method reports every planted problem or none in both kinds, the operators are too easy or too hard, and they are revised and piloted once more.

## 11. Running it

- **Order.** Blocks are shuffled by the protocol's seed. Inside a block, S0 and S1 go in random order, and so do the arms that follow from each.
- **Resumable.** Work is keyed by block, arm and attempt. A finished arm is never rerun. A raw record is written, synced and hashed as each arm ends.
- **Stopping.** The number of blocks is fixed. Nobody looks at results by arm before the last block. The harness prints progress only as counts.
- **Changes on the way.** A different model, CLI, Coach build, hook, compiler or credential identity invalidates the run.
- **Sandbox, credentials and network:** as in the approved design, section 7.

**What is pinned:** Coach `v0.18.0` (commit `9a40f8a9`), the hook script in its `docs/cli-codesignal.md`, the TypeScript compiler 7.0.2, the CLI, the model and effort, the images, the independent detectors, the generator and every prompt, each by hash. Open pull requests #1283 and #1354 would change the hook and the compiler, so the pins are by content, not by branch. If a newer release is out when the pilot starts, the pin moves to it once, before the pilot.

## 12. Showing that the protocol came first

`main` merges by squash, which drops the branch's history, and commit dates can be set to anything. So the proof does not depend on either:

1. The protocol is committed on the study's branch and pushed, and its SHA-256 and commit are posted as a comment on the pull request before the first confirmatory trial. GitHub sets the comment's time, and `refs/pull/<n>/head` keeps the commit after a squash.
2. Every raw record holds the protocol's SHA-256 and the trial's start time. The runner refuses to start when the file's hash differs from the committed one.
3. The analysis script checks that every confirmatory trial started after the comment's time, and fails if one did not.

If the owner prefers, the harness and the protocol can merge as their own pull request before the trials. That is stronger still, and this design works either way.

## 13. Records

A raw record per arm holds: identifiers, hashes of every pinned item, event timestamps, tokens by kind and by model call, hook runs and messages, the findings list with timestamps, the diff at the review and at the end, and the grades. Transcripts stay on the owner's machine, because they can hold account details. The committed records pass a scan for credentials, email addresses, account identifiers and home-directory paths, and the run stops if it finds one.

The ledger needs a new line kind, `review_study`. The existing `study` kind has no place for cached tokens, arms or experiments, and `eval-trend` would read it as a `clean_success` series.

One script regenerates every number and table in the report from the committed records.

## 14. Threats, and which way they lean

| Threat | Leans towards | What is done |
| --- | --- | --- |
| Half of the problems are inside Coach's rules | Coach | Break-even share; inside and outside always shown |
| Inside problems match published shapes, so Coach should find nearly all | Coach | Documented gaps are planted as outside problems; the report calls the inside result conformance |
| Generated programs are small, so a scan takes about 3 s; on this repository it took 49 to 81 s on a busy machine | Coach | Real commits; scan time reported against repository size |
| Continued sessions have a warm cache | Coach | The token claim must also hold with cached reads |
| The rules document tells the reviewer what to look for | Blind review | Accepted. Teams write rules down |
| Planted problems are easier to find than natural ones | Either | Problems are inserted in real commits too; stated as a limit |
| The model may know the upstream code | Blind review | Fresh commits preferred and reported apart |
| The author may notice a planted problem while finishing | Neither: same session in B | Counted; the denominator does not change |
| Author and reviewer are the same model | Coach | Stated as a limit. A second model is out of scope |
| Listing findings as they are found may change the review | Unknown | Same rule in every arm |
| One model, one CLI, two languages | | The claim names them |

## 15. Departures from the approved design

| Approved design | Here | Why |
| --- | --- | --- |
| The primary outcome is clean task completion | Added time, added tokens and gaps | The hypothesis is about reviewing |
| `generic_review` is an extra turn in the same session | A fresh blind reviewer, plus `self_review` | The directive's definition of blind review |
| `rules_in_prompt` arm | None; the rules are in every repository | They have to be known to every arm |
| One request per trial | Two | The hook's cost recurs every turn |
| `--no-session-persistence` | Sessions are kept and copied inside the sandbox | Arms have to continue the same session |
| Generated tasks only | Half are real commits with planted problems | External validity |
| Holm within H4 and within H2 | Holm over twelve tests | Twelve claims |
| No LLM judge | None decides a claim. Two labellers measure the matcher's error and estimate wrong findings | The error on real free text cannot be measured by construction |
| G1 counts only the nonce channel | TypeScript uses it. Go uses its native report plus the static check, until #791 builds the Go one | The approved design says Go has only the static check today |
| `required_layer` in every generated policy | Only where the program has a handler Coach recognises | Otherwise the hook can never pass |
| Go and TypeScript pooled, as strata | Two experiments per language, never pooled | The directive |

## 16. What the study cannot show

- How often each kind of problem occurs in real changes, and so the overall gap rate a team would see.
- Results for other models, agents, languages, or changes much larger than 400 lines.
- That Coach's findings are right in general. It has no precision claim.
- Whether people act on findings the way an agent does.
