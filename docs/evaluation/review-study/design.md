# Study design: Coach against a blind adversarial review

Status: carried out on 1 and 2 January 2027 (UTC). This page is the design as it was before the runs. [`protocol-changes.md`](protocol-changes.md#the-runs-and-what-did-not-go-by-the-plan) says what went differently, and [`REPRODUCE.md`](REPRODUCE.md) where the results are. The frozen plan is [`coach-vs-blind-review.json`](../../../eval/protocol/coach-vs-blind-review.json).

This study is a **small snapshot**: how `coach codesignal` and a blind agent review compare today, on a few tasks, published so that someone else can run it again. The owner set that aim on 2026-12-31, with a finished report due within 24 hours. Earlier plans had 4,650 and 1,220 runs. A study this small shows large differences only. Its results are **preliminary**, and the report's title and summary say so. The owner wants them for two things: to see where Coach is worth improving, and to show people who have never used it what it does, with the way the data was gathered.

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
- **Inside** Coach's rules: Coach has a rule for that kind of problem at the pinned version, in `docs/cli-codesignal.md`. A problem can still have a shape that the rule is documented not to match. **Outside**: every other planted problem.
- **Gap**: a planted problem that a review does not report. **Gap rate**: gaps ÷ planted problems.
- **Added cost**: the time and tokens that a review and the response to it add to a session.
- **Run**: one `claude -p` process.

**What the results stand for:** small and medium changes of the kinds made in projects by one owner, and, for Go, in one unrelated public project. **The TypeScript results rest on synthetic code only.** The synthetic Go tasks are small programs written for this study, with problems modeled on mistakes that public Go projects unrelated to Coach have fixed or cleaned up. They are examples, not the real code. The two languages have different kinds of tasks, so their results are not compared with each other; one model, one CLI version, one effort level, two languages.

**What they do not stand for:** other teams' habits, large changes, other models or languages, or how often each kind of problem occurs in practice.

## 2. What the report gives

The report leads with the scope, the method and the measured numbers. For **every** comparison, however close, it prints:

1. both arms' values, their difference, its corrected interval and its plain 95% interval;
2. the values of every task, so that a reader can see how much they vary;
3. the number of tasks, planted problems and runs behind it, and every run that failed;
4. inside, outside and combined, and synthetic tasks and real commits, side by side;
5. for each planted problem, whether it was still there when the review started.

Three comparisons in each experiment are **primary claims**, fixed in advance: speed, tokens and the gap rate over all problems, each against the blind review. They also get a label, which stands beside the numbers and never replaces them:

| Label | When |
| --- | --- |
| Supported | The corrected interval lies wholly on Coach's side |
| Refuted | It lies wholly on the blind review's side |
| Inconclusive, too close | It includes no difference: the difference is too small for this study to tell from noise. The numbers are still given |
| Inconclusive, checks disagree | A check listed below gives another label. The report names the check, and never calls this noise |

The checks are the same in the protocol: for tokens, the total with cached reads; for the gap rate, the match that also needs the category, the rate corrected for matcher error, and the direction of the difference in problems left; for all three, the direction in synthetic tasks against real commits.

**A gap label always names the mix**, for example "refuted, at equal weights for problems inside and outside Coach's rules". The share of inside problems at which the two methods would miss equally many stands on the same line. The mix is a choice: a hook that finds every inside problem still misses half of all problems here, and at a mix of 80% inside it would miss 20%.

**Two gap rates, and how they are read together.** The primary one gives half of the weight to problems that Coach has rules for and half to the others. That shows both, but real bug labels look different: of 126 labeled Go bug fixes, [one was of a kind that Coach has a rule for](tasks/go-mistakes.md), and 59 were of our five other kinds. The TypeScript list is [similar](tasks/typescript.md#compared-with-a-public-list-of-real-bugs). So a second one, the **bug-weighted gap rate**, gives each kind its share of those lists. It is printed below the primary one and has no label of its own.

- Both point the same way: the primary label stands.
- They point opposite ways, which is looked at first: there is no verdict, however wide the range of the second is, and the report says which method misses less under which weights.
- The second is zero, or points the same way with a 95% range that includes zero: the label stands, and the report says that it holds for the half-and-half mix only.

Two limits of the second measure. One reader sorted the Go fixes, and bug labels rarely cover design problems such as complexity or broken layers, which teams fix as clean-up. So it understates what such rules are for, as the primary one overstates it. And it was added after the scan, when it was known that Coach finds nothing of the kinds with most of the weight. A verdict for Coach on missed problems is therefore unlikely.

An experiment supports the hypothesis when speed, tokens and gap rate are all supported, refutes it when any of them is refuted, and is inconclusive otherwise. A speed or token label is always printed in one line with the gap label, for example "faster, and misses more", because a review that does nothing is the fastest of all.

**What Coach adds is counted directly.** For each experiment the report says how many planted problems both reviews found, only Coach's, only the blind review and neither. The same counts are split by [what it takes to find a problem](task-format.md#what-it-takes-to-find-a-problem): the function alone, another place, or timing and design. Found means that a finding points at the place, as in the primary gap rate. These counts have no range and no verdict.

Everything else in the report is descriptive: it has no label, and a plain 95% interval where it compares two values.

**Two things follow from the report and add nothing to it.** A list of findings for the product names every problem that Coach missed, flagged wrongly or was slow on, with its evidence and how often it occurred. Any public post gives the sample size, says that the results are preliminary and that Coach's maker ran the study, names at least one place where Coach did worse, and links to the method.

## 3. Arms

One **block** is all the arms of one task. Every arm after an author session continues a copy of it, so arms that share a session review the identical change.

| Arm | Used in | Built from | What happens | Runs |
| --- | --- | --- | --- | --- |
| `none` | A, B | S0, an author session without a hook | Nothing. The baseline | 1 |
| `blind` | A, B | copy of S0 | A fresh agent reviews; the author session gets its findings and acts on them | 2 |
| `coach_hook` | A | S1, an author session with Coach's documented hook live | Nothing more: the hook runs when the author stops, and the author acts on it | 1 |
| `coach_tool` | B | copy of S0 | The author agent is told to review its uncommitted changes with Coach, list the problems, and act on them | 1 |

That is five runs. **A run is one agent process, here and in the owner's permission:** the blind arm is two runs, so the permission's caps for a run hold for each of its processes, and both count toward its number of runs. The goal also asked for Coach and a blind review together. Two arms for that were designed and then left out, to fit the time and the usage limit, when the owner left the size to the coordinating agent. The counts of problems that both found, only one or neither show how far the two overlap. They do not say what running both costs, or whether the fixes of one change what the other finds. In B the author's work is held constant because it is the same work. In A the hook has to be live to be tested as documented, so S0 and S1 are separate sessions of the same task, and the planted problems carry the comparison. `none` and `blind` serve both A and B in a language, so those experiments are not independent of each other.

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

A weak opponent would make the study worthless. The prompt is published in full, the reviewer uses the same model and effort as the author, and it has no limit on findings. With one pilot task per language there is no fair way to choose between reviewers by result, so the prompt is fixed before the pilot. Results hold against this reviewer and not against every review tool.

## 5. Tasks

**Twelve tasks per language, unless the owner sets fewer. In Go, eight are synthetic tasks with problems modeled on mistakes that unrelated public projects fixed or cleaned up, and four are real commits from an unrelated project. In TypeScript all twelve are synthetic**, because preparing a public project needed a package install that was not permitted. The owner asked for synthetic tasks based on work done in Coach and similar projects. The number of tasks and the set of arms are settings in the protocol until it is frozen.

| | Synthetic tasks | Real commits |
| --- | --- | --- |
| Go, 12 tasks | 8, of which 7 carry planted problems | 4, of which 3 carry planted problems |
| TypeScript, 12 tasks | 12, of which 10 carry planted problems | None |
| Source | Written fresh from shapes in the [task catalog](tasks/), on small host programs also written for this study. In Go, each problem follows an entry of [the list of public mistakes](tasks/go-mistakes.md) | Feature commits from one permissively licensed public project with few dependencies |
| Work in progress | A first part of the change, written from the task's reference solution | The commit's non-test changes, with one function emptied for the request |
| Inside problems | All classes, including the layer rules | File-local classes only, since these repositories have no Coach policy |
| What it can show | How the methods do on the kinds of change made in projects like Coach | Whether that holds in code that Coach's author had no part in |

If the Go commits are not ready when the tasks are frozen, every task is synthetic, and the scope and the summary say so. [`task-format.md`](task-format.md) says what a task looks like on disk and which checks it passes.

**A shape is not a copy.** The catalog records what past changes were like: their kind, their size, the files they touched and how they were asked for. In TypeScript, each synthetic task names the shapes that inspired it. In Go, each new problem names the public commit or pull request that it is modeled on. No code is shared with them.

**The existing program generator is not a source of these tasks.** It can make new tasks for a rerun.

### Keeping the source from favoring Coach

Coach was built on its own repository and tuned against it, and the catalog's projects share a style and an author. So:

- In Go, one task in three comes from a project that the owner does not maintain and that is not in the catalog. Every Go result is shown for the two sources apart. TypeScript has no such check. When their estimates point in opposite directions, the label is inconclusive, and the reason is printed.
- The catalog leaves out changes made because Coach reported something, and changes to Coach's own rules and fixtures. Shapes are chosen by how common they are, never by what Coach detects.
- **The Go tasks were replaced after the first scan.** The first eight followed Coach's own history, and the problems of the ten tasks that have any followed examples from its rule documentation. The owner asked for others. Each new synthetic problem names the commit of an unrelated public project whose mistake it is modeled on, and an agent that had not read Coach's rules wrote it. In three of the four tasks from real commits, the four problems with a rule were planted again in the same way. The mistakes were chosen by an agent that knew Coach's rules and the first scan, by [a rule that was committed before it looked at any](tasks/go-mistakes.md). The first scan stays on record.
- Whoever writes a task and its reference solution gets the shape and the engineering rules, not Coach's rule documentation. Problems are planted afterwards. The plan was to have code do it in functions drawn by a seed. For lack of time they were written by hand, in functions chosen by hand, by an author who knew the problem classes.
- Strength was to be drawn by a seed too, and was not. A problem keeps its class and stays in the count whether or not Coach would report it.
- No one runs Coach on a study task until every trial is finished (two departures are in the protocol's `deviations`), and no task is dropped because of what a reviewer said about it.

**Four planted problems per task:** two inside and two outside, of different classes, never two in one function. A task with too few separate functions carries one of each, and the report counts those. A task without problems gets the same places written correctly, so that a new function does not mark the others. With ten such tasks that gives up to 40 problems per language.

**Real commits are chosen by a script, never by hand.** A commit qualifies when it adds 30 to 400 non-test lines in at most six files, changes tests in the same commit, passes them, and has a function that can be emptied. The project is chosen by rules written down with the protocol, which exclude this repository, every project in the catalog, and anything their owner maintains. Commits newer than the model's training cutoff are preferred. A task is rejected when the emptied function's original body can be found anywhere the agent can read.

**The class mix is fixed in the protocol**, split evenly over the classes that each kind of task can hold. If a class cannot be proved, its share goes to the others before the pilot, and the report says so.

**Policies.** Coach reports an incomplete review, and the hook blocks on it, when a policy sets `required_layer` and the program has no route handler it recognises. On the generator's programs today that is 8 of 12 Go cells and all 12 TypeScript cells. A team would not keep a policy that can never pass, so `required_layer` is set only in Go programs with an HTTP handler. The behaviour itself goes into the report's section on where Coach loses.

## 6. Ground truth

A planted problem counts only when code proves it is there and proves it is gone. No proof involves Coach, a reviewer or a model.

| Where | Class | Languages | Proof |
| --- | --- | --- | --- |
| Inside | Forbidden layer import | Go, TS | The rule in the repository. Go: the in-house layer check. TypeScript: a test that looks for the import in the planted file, because the layer check refuses any file with a regular expression |
| Inside | Skipped required layer | Go, HTTP handler programs | The rule in the repository, and the in-house bypass check. A hidden test in `go-05`, where that check has nothing to search |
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

**Problems nobody planted.** Real code has problems already, and new code may gain some. They never count as planted, and never as false alarms:

- Before a task is used, its clean version must pass its tests and the independent detectors. What the detectors still find in a real commit is recorded as **pre-existing**, and nothing is planted in that function.
- A finding at a recorded pre-existing place is marked `pre_existing`. Every other unmatched finding is called **unconfirmed**, not false. Both numbers per change stand beside every gap rate, for every arm.
- Coach is not used to look for them, because that would be a run on a study task. The report says that the list is incomplete.

## 7. Measurements

| Claim | Metric |
| --- | --- |
| Speed | Added wall-clock seconds: the review, the hand-over and the response. For the hook: each hook run and the extra turn it causes |
| Tokens | Added uncached tokens (input, cache writes and output) over every model call, subagents included |
| Quality | Gap rate over all planted problems. Over inside problems alone it is descriptive, and the report calls it **conformance** |

- **Hook findings** are those in the messages the hook showed the agent. For the other arms they are the findings list. The denominator is every planted problem. An author may fix one before the review, and then no review can report it. So the proofs also run on the tree at the start of each review, and the gap rate over the problems still there stands beside the primary one.
- **Whose finding is it?** In `coach_tool` the author agent can notice things Coach never flagged. The report therefore shows how many of the outside problems that arm named, because Coach has no rule for them. That does **not** show what a second look without Coach would have found. No arm measures it, so a win in B is a win for an author who uses Coach this way. The report does not credit it to Coach itself.
- **Tokens** are the CLI's per-model totals after a normal exit, minus the parent's at the copy point. After a kill they are unknown, never filled in. For the hook they are the session's total minus the calls before the hook's first start. If the calls in the transcript differ from that total by more than 2%, in uncached or in cached tokens, the hook's tokens are unknown for that task. A continued session reads its history from the cache and a fresh reviewer does not, so the total with cached reads is printed beside the metric. If the two would get different labels, the label is inconclusive.
- **The prompt cache** lifetime is pinned to one hour, the arms of a block run back to back, and the gap since the parent's last call is recorded.
- **Speed and parallel trials.** Coach uses the local processor and a reviewer mostly waits for a server, so running trials side by side slows Coach only. The study uses the highest parallelism at which a scan takes at most 10% longer than alone.
- **Problems left** in the final tree are reported beside the gap rate, because naming a problem is not fixing it. If the two point in opposite directions, the gap label is inconclusive.
- **When a proof cannot answer, the problem is unknown, not gone.** That is so when the function now takes other arguments (`signature_changed` in TypeScript, `proof_broken` in Go, where the test no longer compiles) and when the code under test ends the process (`proof_broken`). The report shows these per arm with their reasons. A task with one has no number of problems left, which can leave a label without a verdict. It does not touch the missed share.
- **The labelling is only partly blind.** Coach's name becomes "the tool" and its rule names become "[rule]" before the two labellers see a finding. Its place and its typical sentences can still give the arm away. A finding that a record repeats is drawn and counted once.
- **Grading refuses** answer keys that differ from the protocol's hash, records made under another protocol, and images not named by digest.
- **Also reported:** request completed, by hidden tests, and nothing broken, by the task's own tests. Neither is part of a label. The share of inside problems at which the two methods would miss equally many is given too.

### Matching findings to problems

Matching is code, so it cannot know which arm a finding came from. Findings are stripped to file, line, category and sentence, shuffled across arms and given random identifiers. A finding matches when it is in the same file and at one of the problem's **sites**: the function that holds it, or for a layer problem also the import line and any call through it. No two planted problems share a site.

The gap rate is printed both ways, side by side: by place, and by place with the category required to agree. Coach's messages have no category, so a fixed table in the protocol gives each rule one. Each class accepts every category that a reasonable reviewer could choose.

Place alone can credit a finding that means something else. Two fresh agents therefore label 50 findings, drawn evenly from the arms, without being told the arm. They get [a fixed prompt](prompts/label-findings.md), and the runner starts them after the hash of the raw records is pushed. Where both agree, their answer is compared with the program's. Where they do not, the finding counts for neither, and the report gives how many those were. That blinding is partial, because Coach's sentences follow fixed patterns. The report gives the matcher's error, and the gap rates corrected for it. The three code review benchmarks in section 8 that say how they match use model judges instead. Raw findings are published, so anyone can match them another way.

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

| Number | Value | How it compares |
| --- | --- | --- |
| Tasks per language | 12 | Far fewer than any benchmark above. SWE-bench Verified Mini and Martian use 50 |
| Planted problems | 36 in Go and 40 in TypeScript, in ten tasks each | Martian has 3.5 a change, and Qodo 5.8 |
| Runs of each arm | 1 on every task | As SWE-bench Verified Mini does for most agents |
| Repeats | None | Artificial Analysis runs three, Terminal-Bench five. Noise between runs is not measured |
| Intervals | Student's t on one paired difference per task | CR-Bench-v2 resamples tasks 1,000 times. With ten tasks that gave intervals up to 20 times as wide, so it is not used here |
| Time, tokens and cost | Mean per task. No list prices: tokens are counted, not billed | Artificial Analysis also gives a cost |

**The size follows the deadline, and not a benchmark.** [`sample-size.md`](sample-size.md) has the run counts and expected intervals, worked out from the protocol, and the same for other numbers of tasks. A block takes about an hour of agent time by assumption, and the pilot replaces that.

### What this size can and cannot show

With 12 tasks per language, the corrected interval on the gap rate is expected to be ±0.29 to ±0.41, and on time and tokens about ×/÷ 1.9.

- **Only large differences get a label.** A true difference of 0.50 in the gap rate is labelled 72% to 96% of the time, and one of 0.30 only 27% to 56% of the time. One method has to take about half the time or tokens of the other.
- **Most labels will probably read "inconclusive".** That says the study is small. It does not say that the methods are equal, and the report says so beside each one.
- **The hook cannot do well on the combined gap rate.** Coach has no rule for the outside problems, which are half. In [one published benchmark](https://arxiv.org/pdf/2610.13668) the best agent named about 72% of known natural bugs in its first five findings, and 64% of those found after merge. Go was not among its languages.
- **Where the intervals come from.** Each task is run once per arm, so an interval comes from the variation between tasks, which includes the noise of single runs. The task is the unit, not the planted problem, because problems in one task are not independent.
- **The correction.** Each experiment has three primary claims, so its intervals are at 1 − 0.05/3 (Bonferroni). If the intervals cover as often as they should, the chance of any false label is at most 5% in an experiment and at most 20% over all four. With so few tasks they do not quite. In invented studies the corrected intervals held the true value 97.7% to 98.3% of the time where both methods vary alike, instead of 98.3%. Where one method's time or tokens vary far more than the other's, they held it only 92% to 96% of the time, and the error favors the method that varies more, which can be Coach. [`interval-check.md`](interval-check.md) has the table, and it is run again for the final number of tasks.
- **A floor under the spread.** If every task gives the same difference, the interval would have no width and claim certainty. The gap rate's spread is therefore at least what one task would add by differing by one planted problem. Time and tokens have no floor, because two runs never cost exactly the same.
- **Missing measurements.** A task without a measurement is left out of that claim and listed. With more than one in ten left out, or fewer than five tasks, the claim is inconclusive.
- **The sources are fixed.** The intervals do not say how other projects would come out.

If fewer tasks finish than planned, the report covers the finished ones and says how many are missing. The missing ones do not count toward the one in ten above, which is about finished tasks without a number. Tasks run in the order of a seed, with those without planted problems last, so which ones are missing does not depend on a result. In a smaller sample the tasks without problems are missing. They would probably suit Coach's hook on time and tokens, because it then has nothing to fix, while a blind review still costs a whole review.

## 9. Running it

- **Pilot:** one task per language that is never used again. It checks every arm and measures tokens, minutes and parallelism. After it only the number of tasks and the parallelism may change, by the rule in the protocol, and the budget, by the one below. If one of its blocks never finishes, no confirmatory run starts.
- **Order:** blocks alternate between the languages, each language's shuffled by the protocol's seed with the tasks without planted problems last, and arms are shuffled within a block as far as their parents allow. Stopping early therefore leaves whole blocks of both. The number of tasks is fixed, and nobody looks at results by arm before the last block.
- **Resuming:** a finished block is never run again. A block stopped by a harness fault, the network or a usage limit starts again from its beginning, at most five times, and lets other blocks go first. After trouble with Anthropic, the network, the login or the plan's limit, all blocks pause for 1, 5, 15, then 30 minutes. After another fault they pause for 1, 2, then 5 minutes, and not at all while only one task has it. A try that the runner stops itself, at 18:30 or on the owner's word, is listed and not counted. A block that never finishes is reported as failed and not replaced.
- **Agents may not commit.** `git commit`, `git -C . commit` and `git -c x=y commit` are denied in every arm; other ways were not checked. Coach looks at uncommitted changes only, so a commit would hide the change from Coach alone.
- **Each agent is told a budget in steps, one reply each:** 25 for the change, 20 for the blind review, 12 for the fixes after it, and 32, their sum, for the review with Coach and its fixes. The hook arm has no process of its own for the review, so its author is told 25 and nothing about the fixes. The numbers come from [an estimate](usage-estimate.mjs) of what a competent review of these programs needs, not from a measurement. A process is stopped at 50 turns. So the blind review here is a review on a budget, and every report says so.
- **The pilot checks that the budget is not too short,** once and for all arms together. All its processes are counted in one pool, and no count names an arm. A step is counted as one reply of the main agent, from the calls in the raw record. The CLI's `num_turns` is not used: it goes up with every tool result. If one process took more than 40 steps or was stopped at a limit of turns, tokens or time, or if more than three in ten used at least the steps they were told, every confirmatory process gets 1.5 times the steps, a stop at 80 turns and 30 minutes instead of 20. The runner does this by itself. The report gives the pooled pilot counts, and how many runs of each arm reached a limit. 
- **A process may use 5 million tokens, and 10 million with the larger budget.** Most are read from the cache again at every step. By the estimate, an agent that uses all its steps needs up to 4.2 million in the first case and 9.2 million in the second. That most is the session that reviews with Coach and fixes, in the larger real project, because it goes on with the author's long conversation. So the larger budget is not neutral between the methods: it lengthens that session most, and the token count then shows it. Time works the same way: with equal limits, a Coach session that reviews and fixes has less time for each step than the blind arm's two processes. Who reaches a limit is listed by arm.
- **The larger budget can shrink the study.** Of 200 million tokens in all, it leaves room for about six tasks per language if every agent uses all its steps, and perhaps for too few. Then no confirmatory run starts.
- **Caps hold for each agent process, which is what this study calls a run.** The blind arm has two, one that reviews and one that acts on the review, and the tool arm has one that does both. So the blind arm has more room. The report lists by arm how often a cap was reached.
- **A method's own failure is a result, not a fault.** A review that reaches its cap, writes no findings list or crashes, Coach included, is not run again. Problems it did not report are gaps. Its time and tokens count as measured. When the token count was lost, the task is left out of the token claim and listed. The report lists every failure by arm and cause.
- **Pinned by hash:** Coach `v0.18.0` (commit `9a40f8a9`), the hook script in its `docs/cli-codesignal.md`, TypeScript 7.0.2, the CLI, the model and effort, the images, the detectors, the generator and every prompt. The pins do not move any more, also not to a newer Coach. Coach is not fixed during the study.
- **A silent failure is a failure.** A review that ends normally without a findings list, and a session in which the hook did not run, count with their problems as missed. The time and tokens of a hook that did not run are unknown and never zero.
- **A block counts whole or not at all.** If one arm has no record, the block's other arms are left out too, so that every comparison in a language rests on the same tasks.
- **Signs of tampering.** A run that the integrity checks flag still counts, and the report lists it.
- **Answer keys** are never in the sandbox. A search for planted markers runs before every arm.
- **Caches:** every arm starts with the same warm build cache and TypeScript install. A cold scan is timed separately and printed beside the speed label: in `docs/cli-codesignal.md` one small example took 8.8 s cold and 0.3 s warm.
- **Sandbox:** the approved design's option (c) needs `sbx` on a host with virtualisation. Its option (b) is plain Docker, with the credential inside the container. Plain Docker is what most people who want to repeat the study will have. The owner agreed to use it. Runs are made on the owner's computer: a cloud machine can isolate the agents, but it offers no supported way to give them the subscription login. [`host-and-release.md`](host-and-release.md) says how the runs start and how the frozen protocol releases them without a person at the computer.

### Showing that the protocol came first

`main` merges by squash, which drops the branch's history, and commit dates can be set to anything. So the evidence does not depend on either:

1. The protocol's SHA-256 and commit are posted as a comment on the final pull request before the first confirmatory trial. GitHub sets the time, and `refs/pull/<n>/head` keeps the commit after a squash. The comment also gives the hash of the task set and of the answer keys.
2. Every raw record holds the protocol's hash and the trial's start time. The runner refuses to start when the file's hash differs.
3. The analysis fails if a confirmatory trial started before the comment, or if the comment was edited after the first one.
4. When the last run ends, and before anything is graded, the hash of the raw records, failed blocks included, and the hash of the runner's list of tries are posted to the same pull request. The analysis refuses other records, and a comment written before the last run ended.

This is evidence and not proof. The trial times come from Coach's own team, and nobody outside can rule out trials that were never recorded. The second hash shows only that records did not change after it.

### How the work reaches `main`

- Each build slice is a pull request into the study's branch, `claude/project-thread-06apl8`, with its acceptance tests committed first. One final pull request takes the branch to `main`, and the owner decides whether it merges. It has to be open before the first confirmatory trial, because the proof is a comment on it.
- Continuous integration does not run the eval module, so each slice states its own `eval-test` result.
- The squash hides which commit held the tests alone, which held the protocol, and the slices' own pull requests. The final description therefore lists them, with each failing run.
- The branch is not rebased or force-pushed once the protocol is frozen. If `main` moves, it is merged in.
- The draft protocol moves to `eval/protocol/coach-vs-blind-review.json` when it is frozen, and not before.

## 10. Running it again, for someone outside the project

Everything needed to run it again is published with the report: the tasks, the answer keys, every prompt, the pinned versions and image recipes, the raw records with every finding, and the scripts. A page called `REPRODUCE.md` gives the commands. Slice S13 delivers it, and a person or agent who did not build the harness has to follow it successfully before the report is finished. Transcripts are not published (section 11), so an outsider can recompute every number from the records, but cannot check a record against the session it came from.

| Level | What it repeats | What it needs |
| --- | --- | --- |
| 1. The numbers | Every table and label, from the raw records | Go, no model |
| 2. The grading | Proofs, final trees and matching | Docker, no model |
| 3. One task | All arms of one task | A Claude subscription, Docker |
| 4. One experiment, or all | The same tasks, or the same protocol on new ones | The same |

- **A small rerun is a look, not a test.** It prints the new gaps, time and tokens beside the published ones for the same task. Two runs of one task often differ, so one different result does not mean that the published one is wrong. The output says so.
- **What will differ.** Time depends on the machine and the server's load. The provider can retire a model, and then only levels 1 and 2 repeat exactly.
- **Permission.** The 15.15 record covers the owner's account only. Anyone else has to check the terms for their own account, and the kit asks for their own record before it starts a run.

**Published tasks can leak into later models.** SWE-bench and every other public set has this problem, and it cannot be removed, only limited:

- The tasks sit on the study's public branch while the runs are made. The agents cannot reach it: their containers have no network beyond Anthropic, and web search and fetch are switched off. Their models were trained before the tasks existed.
- The folder with the answer keys has a README with a marker string that a model maker can filter on. That does not stop someone who ignores it.
- The commit chooser is published. With a date range after a new model's training cutoff it gives **real commits which that model has not seen**. That is the recommended way to test a model released after the tasks.
- The planting code and the program generator are published too. A new seed gives new instances, but a model may have learned the patterns of the published ones. The report says so.
- The report states the publication date. A result on the published tasks from a model trained after it should not be compared with ours.
- Real commits are published as a repository, a commit and a patch, with their licence, not as a copy of the project.

## 11. Records

A raw record per run holds: identifiers, hashes of every pinned item, event timestamps, cached and uncached tokens by kind and model, hook runs and messages, the findings list and the diff at the review and at the end. Grades and finding marks are in a separate file that names the raw record by its SHA-256. Transcripts stay on the owner's machine, because they can hold account details. The published records pass a scan for credentials, email addresses, account identifiers and home-directory paths. A record that fails is held back and listed until it is redacted.

The ledger needs a new line kind, `review_study`. The existing `study` kind has no place for arms, experiments or cached tokens, and `eval-trend` would misread it.

One script regenerates every number and table in the report from the published records.

## 12. Threats, and which way they lean

| Threat | Leans towards | What is done |
| --- | --- | --- |
| Half of the problems are inside Coach's rules, more than is likely in practice | Coach | Inside and outside always shown; the break-even share |
| Half are outside, where Coach by design reports nothing | Blind review | Stated beside every combined figure |
| Four problems in one change is more than usual | Unknown | A reviewer may stop after a few, or look harder. Tasks with none are included at the full size, and left out first in a smaller sample |
| One turn per session, while the hook costs something every turn | Coach | Cost per turn, and the turns to break even |
| A win in B may come from the author's second look | Coach | **Not controlled.** There is no `self_review` arm. The report says that a win in B cannot be told apart from the benefit of any second look |
| Coach was tuned on its own repository, and the synthetic TypeScript tasks resemble projects by the same owner | Coach | Section 5: Go problems modeled on mistakes of unrelated projects, and unrelated real commits, shown apart; shapes not chosen by what Coach detects |
| Synthetic programs are small, so a scan takes about 3 s; on this repository it took 49 to 81 s on a busy machine | Coach | Real commits; scan time reported against repository size |
| Continued sessions have a warm cache | Coach | The total with cached reads has to agree |
| Problems named but not fixed count as caught | Coach | Problems left are reported beside the gap rate |
| The TypeScript problems may be easy for a reviewer | Nobody, but it hides a Coach win | Before the tasks were fixed, an agent that reviewed their quality without the key found 40 of the 44 problems of the first version. This is not study data, and no result cites it. If the study's blind reviewer does as well, little room is left for Coach to do better. No weight, count or label rule was changed for it |
| Coach's rules cover only some shapes of a problem | Blind review, on problems called inside | The authors of the inside problems did not read the rules, so a planted problem can fall into a documented gap. It still counts as inside, because "inside" is about the kind. The report says which ones do |
| `required_layer` is left out where Coach could never pass | Coach | Reported among the places where Coach loses |
| Every arm starts with a warm build cache | Coach | Cold scan time printed beside the speed label |
| Trials side by side may slow a scan by up to 10% | Blind review | Stated beside the speed label |
| Rules that are not planted: a true catch earns nothing and costs time | Blind review | Such findings are counted per rule |
| Problems fixed before the review count as gaps for every method, which shrinks the difference | Whichever does worse | The gap rate over problems still there |
| The rules document tells the reviewer what to look for | Blind review | Accepted. Teams write rules down |
| The model may know the upstream code | Blind review | Fresh commits preferred, and marked |
| Author and reviewer are the same model | Coach | Stated as a limit |
| Few tasks, one run each | Neither | Wide intervals, and every task's values printed |

The study does not show how often each kind of problem occurs in real changes, whether people act on findings as an agent does, or how precise Coach is in general.

## 13. Departures from the approved design

| Approved design | Here | Why |
| --- | --- | --- |
| Size from pilot variance and a smallest effect; corrected tests | Size from what fits in 24 hours; three primary claims per experiment, corrected within it | **Decided by zach, 2026-12-31:** a pragmatic snapshot of the current state, reported within 24 hours |
| A verdict per hypothesis | Scope, method and numbers first, a label beside them, and a kit for running it again | **Decided by zach, 2026-12-31:** others should be able to reproduce the results |
| The primary outcome is clean task completion | Added time, added tokens and gaps | The hypothesis is about reviewing |
| `generic_review` is an extra turn in the same session | A fresh blind reviewer | The directive's definition of blind review |
| `rules_in_prompt` arm | None; the rules are in every repository | They have to be known to every arm |
| Coach's name appears in no reviewer input | Holds for the reviewer. The author's tree has the policy file in every arm | The policy has to match `HEAD` |
| The CLI flags of section 7; `--no-session-persistence` | Adds `--include-hook-events`, `--effort`, `--resume` and `--fork-session`; sessions are kept inside the sandbox | Hook timing, and arms that continue the same session |
| Generated tasks only | Synthetic tasks modeled on past work, both languages, and four real commits in Go only. This departs from the goal's balance of generated tasks and real code | **Decided by zach, 2026-12-31:** synthetic tasks based on work done in Coach and similar projects. The real commits check that the result is not a product of that source |
| No LLM judge | None matches a finding. Two agents measure the matcher's error on 50 findings | The error on real text cannot be measured by construction |
| `required_layer` in every generated policy | Only where the program has a handler Coach recognises | Otherwise the hook can never pass |
| Docker Sandboxes, after 15 gates | Plain Docker on the owner's computer, with the gates that apply to it | The deadline, and no login on a cloud machine. The token sits inside the agent's container |
| Go and TypeScript pooled, as strata | Two experiments per language, never pooled | The directive |

## 14. Future work

Three public collections could test what these tasks cannot. None was used here, because the owner wants the tasks to be self-contained in this repository.

- **Changes written by AI agents.** [AIDev](https://arxiv.org/abs/2602.09185v1) collects pull requests that coding agents opened on GitHub. They are the kind of change that Coach is made for. Its description does not mention marked mistakes, so someone would have to find those first.
- **Real issues with tests.** [SWE-bench Multilingual](https://www.swebench.com/multilingual) has Go and TypeScript tasks with the real fix. It would need problems to be planted or found in the changes that agents write.
- **Real concurrency bugs in Go.** [GoBench](https://ieeexplore.ieee.org/document/9370317) collects them from large projects. Coach has no rule for that kind today, so it fits once one is planned.

## 15. Low-confidence decisions

These score under the threshold. Each can still be changed before the protocol is frozen, or tested by a later run.

| Decision | Score | What would settle it |
| --- | --- | --- |
| D2 Plant problems in work in progress | 0.743 | The pilot: how many problems the author fixes before any review |
| D3 Synthetic tasks, with real commits in Go only | 0.545 | Real commits in both languages |
| D4 Match by code | 0.643 | The measured error on the labelled findings |
| D5 Weigh inside and outside equally | 0.700 | A measured share of each in real changes |
| D7 One fixed reviewer prompt | 0.670 | A run against another reviewer |
| D8 Size | 0.545 | The pilot, and the owner's choice of size |
| D19 No `self_review` arm | 0.633 | Adding the `self_review` arm |
