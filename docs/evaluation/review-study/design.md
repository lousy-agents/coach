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
- **Gap**: a planted problem that is present when the review happens and that the review does not report. The hook reviews at the end of both requests, so for it a gap is a planted problem present at the end of request 1 that neither run reported.
- **Problem left**: a planted problem that is still in the final tree.
- **Added cost**: what the review adds to the session. Section 7 says which events count.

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
| `self_review` | B | copy of S0 | The `coach_tool` prompt with the Coach sentences removed, and no Coach. It separates Coach from a second look, so it is never dropped |

This is how review quality is separated from the author's skill: in B, the author's work is held constant because it is the same work. In A the hook has to be live to be tested as documented, so S0 and S1 are separate sessions of the same task, and the planted problems, not the author's own mistakes, carry the comparison.

**Isolation between the processes of a block.** Each process gets its own settings and `PATH`. The blind reviewer never has the hook or Coach, whichever arm it serves. In `coach_hook_then_blind` the hook stays live while the author acts on the blind findings, as it would for a real user, and that cost belongs to that arm. The harness checks the number of hook runs in every process against the number expected.

`none` and `blind` serve both A and B in a language, so the two experiments are not independent of each other. The report says so.

**Two requests per task.** The hook costs something at the end of every turn. With one request it would run once, and the study would understate its cost.

**The blind review runs once, at the end of the session, in A as well as B.** That is how teams use one, and running it after every turn would inflate its cost.

**Not in the study:** a hook that fires in the middle of a turn, which is not the documented hook, and a generic extra turn yoked to the hook, which the approved design's H4c already covers.

## 4. What each arm is told

All arms: same model, effort, CLI version, tools, limits, sandbox and task text. Coach is on `PATH` only in the `coach_*` arms, in S1 and its copies.

**Every repository states its own rules.** `docs/engineering-rules.md` is in every task. The task's `CLAUDE.md` names it, and so does every author and reviewer prompt. `/code-review` reads `CLAUDE.md`, so it learns the rules too. It states every expectation behind an inside class, in plain words: the layer directions, the layer that must not be skipped, the complexity limit, that a function does not change its arguments unless its name or comment says so, and that a file is not checked first and used later. Without it, a blind reviewer could not know that an import breaks a rule, and Coach would win on information instead of on review.

The Coach policy file is in the author's tree in all arms, because it has to match `HEAD`. The blind reviewer works on its own copy, whose base commit is rebuilt without it, so neither the diff nor the history shows it. The hook script is not in the tree in any arm; it is a root-owned file outside it.

**Author prompt.** The approved design's feature prompt, with "The working tree holds the uncommitted first part of this change, from earlier in this work." before the request. Nothing says that the first part may be wrong.

**The findings list.** Every reviewer, blind or Coach-using, writes one JSON line per problem as soon as it is confident in it: file, line, one sentence, and one category from a closed list: `correctness`, `error_handling`, `concurrency`, `security`, `resource`, `api_contract`, `state`, `architecture`, `complexity`, `tests`, `other`. The harness timestamps each line. The list gives all arms the same output contract, and the timestamps show how long a review took to find what it found.

**The act prompt** is the same in every arm that has one, and follows the hook's own wording: address each finding, or explain why not, then stop. One pass, as the hook allows.

### The blind reviewer

It is a fresh `claude -p` process. It gets the two requests, the diff, the repository and its rules, and may run the visible tests. It does not get the author's messages or reasoning, any Coach output or mention, or any hint that problems were planted. It is told to find real problems, to try to break the change, to check each finding against the code, and to ignore formatting and naming only.

A weak opponent would make the study worthless, so the reviewer is chosen by a fixed rule. The pilot runs two candidates on the same pilot changes: the study's own prompt, and Claude Code's bundled `/code-review` in a fresh session at the study's effort. The one that reports more of the planted problems is used. On a tie, the cheaper one is. With about 18 pilot changes the choice can be luck, so the report gives the pilot's gap rate and cost for both, and every claim names the reviewer it was made against.

`/code-review` reviews only tracked files when it is given no target, hides small and older problems by default, and caps its findings. It is also built to find correctness bugs more than structural ones. For the pilot it is given the target explicitly, `--include-nits`, `--include-pre-existing` and `--max-findings all`, and a probe checks that it sees a new, untracked file. Those flags may cost more than the defaults, so the pilot also runs it with its defaults, and any claim against it names the flags.

## 5. Tasks

Each task is one of two kinds, half and half in each language.

| | Generated programs | Real commits |
| --- | --- | --- |
| Source | The repository's generator, held-out cells | Feature commits from permissively licensed public repositories pinned by commit |
| Work in progress | The feature built from the layer below the entry point | The commit's non-test changes, with two of its functions emptied for the two requests |
| Hidden tests | The generator's, and one per planted problem | The commit's test changes, which are removed from the tree, and one per planted problem |
| Outside problems | Operators on the feature code | The same operators on lines the commit added |
| Inside problems | All classes, including the layer rules | File-local classes only, since real repositories have no Coach policy |
| What it can show | Whether each method finds a known problem when everything else is controlled | Whether the result survives real code: size, style, scan time, noise |
| What it cannot show | How the methods do on real code | How often each kind of problem occurs in practice |

**Real commits are chosen by a script, never by hand.** A commit qualifies when it adds 30 to 400 non-test lines in at most six files, changes tests in the same commit, passes them, and has at least two functions that can be emptied. At most three commits come from one repository. Repositories come from a list committed with the protocol, built by a written query, that excludes this repository and anything its owner maintains. Commits newer than the model's training cutoff are preferred, and results are also given for those alone, because a model that remembers the upstream code would have an unfair advantage. A task is rejected when the original bodies of the emptied functions can be found anywhere the agent can read, dependency caches included.

**Planted problems per task.** Three tasks in four carry two problems, one inside and one outside. The two are never in the same function. The fourth is a control with none, so that a reviewer who always reports two things gains nothing. All tasks count for cost. Only tasks with planted problems count for gaps.

**Never chosen by looking at Coach.** A shape is drawn from the published rule text. No one runs Coach on a held-out task until every trial of the study is finished, and a task is never dropped because of what Coach or a reviewer said about it.

**The class mix is fixed before the pilot.** Within each language and task kind, the inside problems are split evenly over the inside classes that kind can hold, and the outside problems evenly over the outside classes. Any remainder follows the order of the table in section 6. The protocol lists the counts. If a class cannot be proved and is dropped, its share goes to the other classes of the same kind before the pilot.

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

**Rules left out:** nesting depth, branch density, the two density rules, constructor coupling, deep relative imports and React orchestration. They have no independent detector or no behaviour a test can show, so nothing but Coach's own definition could say that the problem is real. A reader should know that Coach reports these too, and that this study says nothing about them.

TypeScript has no complexity class, because no independent TypeScript detector is verified (#800).

A proof calls code that neither request changes, because the second request changes what the entry point returns. Before a task is used, its proof must pass without the problem and fail with it, 20 runs out of 20 each, on two trees: the reference solution after request 1 and after request 2. The final tree is graded with the tests for request 2, which replace those for request 1. The clean versions must pass all their hidden tests and report nothing in the independent detectors.

**Problems nobody planted.** The author may add its own. Hidden tests and the independent detectors count those separately, per arm. A reviewer may also report a real problem that nobody planted, so an unmatched finding is called **unconfirmed**, not false (section 8).

## 7. Metrics

| Claim | Primary metric | Smallest effect worth claiming |
| --- | --- | --- |
| Speed | Added wall-clock seconds | 25% less than `blind` |
| Tokens | Added uncached tokens: input, cache writes and output, over every model call | 25% less than `blind` |
| Quality, all problems | Gap rate: gaps ÷ planted problems, with inside and outside weighted equally | 0.10 lower than `blind` |
| Quality, inside only | The same, over inside problems | 0.10 lower than `blind` |

The confirmatory comparison in A is `coach_hook` against `blind`, and in B `coach_tool` against `blind`. "Quality" in the hypothesis means all problems.

**Time.** For the hook: each hook run plus the extra turn it causes, from event timestamps. For the others: the review, the hand-over and the act turn. Coach uses the local processor and the reviewer mostly waits for a server, so running trials side by side slows Coach only. The pilot finds the highest parallelism at which a Coach scan takes at most 10% longer than alone, and the study uses that.

A hook's early findings may also lengthen request 2, which the count above misses. So for A the report gives the whole-session difference, S1 minus S0, beside it. If the two disagree about which method is faster or cheaper, the claim is inconclusive.

**Tokens.** After a normal exit they are the CLI's per-model totals, subagents included, minus the parent's totals at the copy point, because a continued session's totals include its earlier calls. Those totals are not reliable when a process is killed. A per-message count is no substitute as it stands, because the output figure in an assistant message is a placeholder. The sandbox gates check whether partial stream events carry final counts. If they do not, a killed arm's output tokens are recorded as unknown and the arm is listed, never filled in.

Three further figures stand beside the primary one: cached reads, the total with cached reads, and a total weighted by published prices. A continued session reads its history from the cache and a fresh reviewer does not, which favours Coach on uncached tokens. So a token claim also has to hold on the total with cached reads. If the two disagree, the worse one is the verdict.

The prompt cache expires, so an arm that starts late pays again for its whole history. The cache lifetime is pinned to one hour for the main conversation and for subagents, running on usage credits is not allowed, the arms of a block run back to back, and the gap since the parent's last call is recorded. An arm whose first request comes more than 55 minutes after the parent's last one is flagged, and the token result is given with and without the flagged blocks.

**Gap rate.** What counts as reported: for the hook, the findings in the messages it showed the agent; for the other arms, the findings list. The denominator is every planted problem, so an author who happens to fix one does not change who is counted. The hook reviews earlier than the blind reviewer, so a problem that the author fixes unprompted during request 2 can be a gap for the hook only. That leans towards blind review. The report therefore also counts only the problems that were still there at the end of request 2.

**The break-even share.** The report always gives inside, outside and combined, and how large the inside share of problems would have to be for the two methods to miss equally many.

**Speed at equal quality.** A review that does nothing is the fastest of all: the `none` arm would win both cost claims. So a cost claim is **supported** only when quality is shown to be no worse, meaning that the plain 95% interval for all problems rules out a gap rate more than 0.10 higher than `blind`. The plain interval is enough, because this is an extra condition on a claim that is already corrected. Without that, a real saving is reported as "cheaper, but misses more" or "cheaper, quality not settled", and `none` stands in every cost table.

As a description, the report also gives the time and tokens the blind review had used when it had first reported as many planted problems as Coach did on the same task.

**Secondary:** problems left; request completed and nothing broken, by hidden tests; unconfirmed findings per change, printed beside every gap rate; gap rate among problems present; each `_then_blind` arm against `blind` on gaps, problems left and cost; new problems introduced while acting on a review.

**Whose result is it in B?** The author agent in `coach_tool` can notice things that Coach never flagged. Each of its findings is marked by code as in Coach's recorded output or not. A supported quality claim in B is credited to Coach only when `coach_tool` also has a lower gap rate than `self_review`, with a 95% interval that excludes zero. Otherwise the verdict itself reads "supported, by a second look and not by Coach". The added cost of `self_review` stands beside every cost figure in B.

## 8. Matching findings to problems

Matching is code, so it does not know which arm a finding came from. Findings are first stripped to file, line, category and sentence, shuffled across arms, and given random identifiers.

- **By place, primary**: the finding is in the same file and at one of the problem's **sites**. A site is the function that holds the problem. For a layer problem it is also the import line, and any call through that import. No two planted problems share a site.
- **By place and category**: as above, and the category is one that the problem's class accepts, fixed per class in the protocol.

A finding matches at most one problem. The hook's findings get a category from a fixed table of rule to category, which always fits, while a reviewer has to choose one. That is why category is not in the primary match. A quality verdict is written only if both matches give it.

**The error rate is measured, three ways:**

1. **Before any trial**, as a test of the code, on at least 200 findings built from the planted problems: at each kind of site, just outside it, in the wrong file, and with accepted and unaccepted categories. The code must decide all of them as the rules say. This measures no error on real text.
2. **On real findings**, a random sample of 150 each from `blind`, `coach_tool` and `coach_hook`, labelled by two fresh agents that see the problem and the finding but not the arm. They are scored against planted known answers of their own. These are model runs, so 15.15 covers them.
3. **Against what happened next.** When a problem disappears in the act turn and a finding sits in its file, but no match was made, the matcher probably missed one. The analysis counts these per arm.

If the lower 95% bound of sensitivity or specificity on real findings is under 0.80 in either arm compared, the quality claims are inconclusive. A bound of 0.90 would allow only two errors in 75, which a sample this size cannot be expected to meet. The gap difference is also corrected for each arm's measured error, and the verdict has to survive the correction.

This decision is low confidence. Published benchmarks mostly match with LLM judges: [one reports](https://arxiv.org/pdf/2610.13668) a kappa of 0.89 with people on 40 samples and [another](https://arxiv.org/pdf/2611.26942) 0.71, and [a third](https://arxiv.org/html/2603.23448v3) warns that place alone ignores what the concern is. Raw findings are kept, so they can be matched again another way without a new trial.

**Unconfirmed findings** are counted by code. How many are wrong is estimated by the same two labellers on a sample, and reported as a secondary estimate with their measured error. It never decides a claim.

## 9. Statistics

- **Analysis set.** Every task as assigned. Caps and timeouts count as they ended. A harness error is rerun once. A block with an arm that has no usable result is dropped from that arm's comparisons and listed.
- **Gap rate.** Paired difference per task, averaged over the two task kinds with equal weight, with standard errors clustered by source and Student's t on clusters minus two.
- **Time and tokens.** The ratio of mean added cost, with Fieller's interval on the paired data and the same clustering. A mean ratio is used because a silent hook adds no tokens, which has no logarithm.
- **Multiple comparisons.** Sixteen confirmatory tests, four experiments by four claims. Every verdict uses a two-sided interval at 1 − 0.05/16 (Bonferroni), so that the intervals printed are the ones that decided. Secondary results carry plain 95% intervals and are not called significant.

**The verdict for a claim:**

| Verdict | When |
| --- | --- |
| Supported | The interval excludes "no difference" in Coach's favour, and the estimate reaches the smallest effect. A cost claim also needs quality shown to be no worse (section 7). A quality claim also needs fewer problems left than `blind`, by its estimate; the inside claim counts inside problems only |
| Refuted | The interval excludes the smallest effect. The report then says which: **worse**, **no better**, or **better by less than matters** when the interval also excludes zero |
| Inconclusive | Neither, or a check in sections 7 and 8 withholds the claim. The matching checks can withhold a refutation as well as a support |

The hypothesis in an experiment is **supported** when speed, tokens and quality over all problems are. It is **refuted** when any of them is refuted, and **inconclusive** otherwise. Generated programs and real commits are also reported apart. If their estimates point in opposite directions, the claim is worded for each kind and not for both.

### What the quality claim can show

This arithmetic is printed in the protocol and the report, because it says in advance how hard each verdict is to reach.

- Coach has no rule for outside problems, and they are half of the total. So the hook's combined gap rate cannot fall much below 0.50.
- With the planned size, the interval's half-width is about 0.14. The combined claim can be supported in A only if the blind review misses about 64% or more of the problems, and is refuted if it misses less than about 46%.
- In [one published benchmark](https://arxiv.org/pdf/2610.13668) the best agent named about 72% of known natural bugs in its first five findings. So the likeliest result in A1 and A2 is that the hypothesis is refuted on quality.

- "No worse", which the cost claims need, is reached when Coach's gap rate is at most about 0.01 higher than the blind review's. If the two were truly equal, that would happen in about 58% of studies, or 80% at the smaller variance. In A it needs a blind review that misses about half.
- The inside claim is lopsided the other way. Its half-width is about 0.20. If Coach misses 10% of the inside problems, no result of the blind review can refute the claim, and a blind review that misses about 30% supports it. The inside problems are drawn from shapes Coach publishes, so the headline calls this claim **conformance**.

That is a fair test of the hypothesis as stated, which is about all gaps. It is not the only useful question. The inside claim asks whether Coach is better at what it says it does, and the `_then_blind` arms ask whether it adds anything to a blind review.

### Sample size

[`sample-size.md`](sample-size.md) has the calculation. `node sample-size.mjs` prints it again from the protocol's inputs, and `--check` fails when the protocol's own numbers do not follow from them.

The inputs are planning values, to be replaced by the pilot's: a variance of 0.25 for the paired gap difference (a planning simulation with one inside and one outside problem gave about 0.15), 0.50 for inside problems alone, 90% power, 10% added for commits that share a repository, and a standard deviation of 0.8 for cost on the log scale.

**The plan is 132 tasks with problems and 44 controls per language: 176 blocks per language, 352 in all.** That detects a difference of 0.20 over all problems.

A block is 12 runs of the CLI, so the blocks take 4,224 runs. The pilot and the labellers bring the total to 4,650. At the approved design's assumed 600 a week, that is about eight weeks. The caps in the 15.15 record and the pilot decide the real figure. Runs are not equal in tokens: a blind review can cost far more than an act turn, and `/code-review` starts subagents of its own. So the pilot has to turn this count into tokens and hours before the caps are compared with it.

An earlier version said 328 blocks and about 3,300 runs. It counted "about ten" runs in a block instead of adding them up, left out the pilot and the labellers, and sized the test with the normal distribution, although the verdicts use Student's t.

### If the caps do not cover the plan

The study then claims less, in this order, decided before the confirmatory runs:

| Step | Total runs | What can still be claimed |
| --- | --- | --- |
| 0. The plan | 4,650 | All four experiments, and whether Coach adds to a blind review |
| 1. Drop both `_then_blind` arms | 3,146 | All four experiments. Nothing about using both |
| 2. One language | 1,474 | A and B in that language, as well powered as the plan. Nothing about the other language |
| 3. One language, detecting 0.25 | 1,042 | A and B over all problems. Inside problems alone are underpowered |
| 4. 32 blocks per language | Under 1,000 | Estimates with intervals, and no verdict of "supported" |

- One language is dropped before the hook or the tool is, because A and B share the author session and the blind review. Two experiments in one language cost about two thirds of the same experiment in two languages.
- Go is the language kept: Coach publishes five of the planted inside classes for Go and three for TypeScript. The owner can choose the other.
- Accepting 0.25 in both languages (2,154 runs) is not in the list. It costs more than step 2 and weakens every claim.
- A refutation needs less than support when Coach misses many more problems. If the hook misses 0.20 more than the blind review, 802 runs in one language refute the quality claim with 90% power.
- No budget here makes the cost claims safe when the two methods miss equally many problems. "No worse" is then reached 58% of the time at the full size, and 90% would take 292 tasks with problems per language. The cost claims are well powered only if Coach misses clearly fewer, or if they are refuted.

## 10. Pilot

Twelve blocks per language, six of each task kind, on tuning tasks that are never used again. It checks the integrity of every arm, and it measures variance, tokens, minutes, trials per five-hour window, the parallelism limit, the author's completion rate, and how often two S0 sessions on the same task differ. It chooses the blind reviewer.

The pilot may change: the sample size, the reviewer, the parallelism, the caps per trial, and any harness fault. It may not change the claims, the metrics, the smallest effects, the class mix, the matching rules or the verdict table. An operator is changed only when its proof fails. If the pilot shows that the blind review finds every planted problem or none, the study still runs, and the report says that the problems were too easy or too hard to tell reviewers apart.

## 11. Running it

- **Order.** Blocks are shuffled by the protocol's seed. Inside a block, S0 and S1 go in random order, and so do the arms that follow from each.
- **Resumable.** Work is keyed by block, arm, attempt and parent. A parent session counts as finished only when its snapshot (tree, `.git` and session files) is synced and hashed. Each arm records its parent's attempt and hash, and rerunning a parent discards everything built from it. A finished arm is otherwise never rerun. A raw record is written, synced and hashed as each arm ends.
- **Usage limits.** An arm that hits a limit is discarded and run again from its parent's snapshot, as the approved design does. It is listed.
- **Caches.** Every process starts with the same warmed Go build cache and TypeScript install. The snapshot holds them too. A cold scan is timed separately and reported.
- **Stopping.** The number of blocks is fixed. Nobody looks at results by arm before the last block. The harness prints progress only as counts.
- **Changes on the way.** A different model, CLI, Coach build, hook, compiler or credential identity invalidates the run.
- **Sandbox, credentials and network:** as in the approved design, section 7, whose option (c) needs `sbx` on a host with virtualisation. The owner names the host. Falling back to option (b) stays the owner's decision. Snapshots copy a fixed list of session files and never the configuration directory, so a credential is not copied, and each snapshot is scanned for one.
- **Answer keys.** The approved design's gate 13, which searches the whole sandbox for planted markers, runs again before request 2 and before every arm, and covers session files.

**What is pinned:** Coach `v0.18.0` (commit `9a40f8a9`), the hook script in its `docs/cli-codesignal.md`, the TypeScript compiler 7.0.2, the CLI, the model and effort, the images, the independent detectors, the generator and every prompt, each by hash. Open pull requests #1283 and #1354 would change the hook and the compiler, so the pins are by content, not by branch. If a newer release is out when the pilot starts, the pin moves to it once, before the pilot.

## 12. Showing that the protocol came first

`main` merges by squash, which drops the branch's history, and commit dates can be set to anything. So the proof does not depend on either:

1. The protocol is committed on the study's branch and pushed, and its SHA-256 and commit are posted as a comment on the pull request before the first confirmatory trial. GitHub sets the comment's time, and `refs/pull/<n>/head` keeps the commit after a squash.
2. Every raw record holds the protocol's SHA-256 and the trial's start time. The runner refuses to start when the file's hash differs from the committed one.
3. The analysis script checks that every confirmatory trial started after the comment's time, and fails if one did not.

If the owner prefers, the harness and the protocol can merge as their own pull request before the trials. That is stronger still, and this design works either way.

### How the work reaches `main`

- Each build slice is a pull request into the study's branch, `claude/project-thread-06apl8`, with its acceptance tests committed first. One final pull request takes the branch to `main`. The owner decides whether it merges.
- The final pull request has to be open before the first confirmatory trial, because the proof in step 1 is a comment on it. It can be a draft.
- Continuous integration does not run the eval module, so each slice's pull request states its own `eval-test` result.
- The squash removes three things from `main`'s history: which commit held the tests alone, which held the protocol, and the slices' own pull requests. The final pull request's description therefore lists each slice's pull request, tests-only commit and failing run, and the protocol's commit and hash.
- What survives the squash is outside the branch's history: the comment and GitHub's time on it, the commits under `refs/pull/<n>/head`, the protocol file itself, whose hash anyone can compute again, and the hash and start time in every raw record.
- The study's branch is not rebased or force-pushed once the protocol is frozen. The frozen commit then stays an ancestor of `refs/pull/<n>/head`. If `main` moves, it is merged in.
- A comment can be edited, and GitHub shows that it was. The analysis fails if the comment's `updated_at` is later than the first confirmatory trial.
- The approved design freezes protocols at `eval/protocol/<id>.json`. The draft moves there when it is frozen, and not before.

## 13. Records

A raw record per arm holds: identifiers, hashes of every pinned item, event timestamps, tokens by kind and by model call, hook runs and messages, the findings list with timestamps, the diff at the review and at the end, and the grades. Transcripts stay on the owner's machine, because they can hold account details. The committed records pass a scan for credentials, email addresses, account identifiers and home-directory paths, and a record that fails is held back and listed until it is redacted. The scan runs over the tasks themselves before the protocol is frozen, because public code can contain addresses.

The ledger needs a new line kind, `review_study`. The existing `study` kind has no place for cached tokens, arms or experiments, and `eval-trend` would read it as a `clean_success` series. The schema sends every kind it does not know to the `run` schema, so the new kind needs its own branch.

One script regenerates every number and table in the report from the committed records.

## 14. Threats, and which way they lean

| Threat | Leans towards | What is done |
| --- | --- | --- |
| Half of the problems are inside Coach's rules, more than is likely in practice | Coach | Break-even share; inside and outside always shown |
| Half are outside, where Coach by design reports nothing, so the hook cannot miss much less than half | Blind review | Stated beside every combined figure (section 9); the inside comparison is a claim of its own |
| Inside problems match published shapes, so Coach should find nearly all | Coach | Documented gaps are planted as outside problems; the report calls the inside result conformance |
| Generated programs are small, so a scan takes about 3 s; on this repository it took 49 to 81 s on a busy machine | Coach | Real commits; scan time reported against repository size |
| Continued sessions have a warm cache | Coach | The token claim must also hold with cached reads; the gap before each continuation is limited and recorded |
| Problems named but not fixed count as caught | Coach | A quality claim also needs fewer problems left |
| The hook's early findings can lengthen request 2 | Coach | Whole-session difference reported (section 7) |
| The author sees Coach's policy file in every arm, `none` and `self_review` included | Blind review, slightly | The same in all arms |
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
| Coach's name appears in no reviewer input | Holds for the reviewer. The author's tree has the policy file in every arm | The policy has to match `HEAD` |
| The CLI flags of section 7 | Adds `--include-hook-events`, `--effort`, `--resume` and `--fork-session` | Hook timing and copied sessions |
| `--no-session-persistence` | Sessions are kept and copied inside the sandbox | Arms have to continue the same session |
| Generated tasks only | Half are real commits with planted problems | External validity |
| Holm within H4 and within H2 | Bonferroni over sixteen tests | It gives intervals that match the tests |
| No LLM judge | None matches a finding or decides who found what. Two labellers measure the matcher's error, and a claim is withheld when it does not survive the correction. They also estimate wrong findings | The error on real free text cannot be measured by construction |
| G1 counts only the nonce channel | TypeScript uses it. Go uses its native report plus the static check, until #791 builds the Go one | The approved design says Go has only the static check today |
| `required_layer` in every generated policy | Only where the program has a handler Coach recognises | Otherwise the hook can never pass |
| Go and TypeScript pooled, as strata | Two experiments per language, never pooled | The directive |

## 16. What the study cannot show

- How often each kind of problem occurs in real changes, and so the overall gap rate a team would see.
- Results for other models, agents, languages, or changes much larger than 400 lines.
- That Coach's findings are right in general. It has no precision claim.
- Whether people act on findings the way an agent does.

## 17. Low-confidence decisions

Six decisions score under the threshold. Each takes the option that is cheapest to undo.

| Decision | Score | What would settle it | How it can be undone |
| --- | --- | --- | --- |
| D2 Plant problems in work in progress | 0.743 | The pilot: how many the author fixes before any review | Before the protocol is frozen |
| D4 Match by code | 0.646 | The measured error on real findings | Match the kept findings again |
| D5 Weigh inside and outside equally | 0.700 | A measured share of each in real changes | Reweigh the recorded rates |
| D7 Choose the reviewer in the pilot | 0.739 | The pilot | Before the protocol is frozen |
| D8 Sample size | 0.650 | The pilot's variance and the caps | Before the protocol is frozen |
| D14 Smallest effects worth claiming | 0.642 | Evidence of what customers would act on | Readers can apply their own to the printed intervals |
