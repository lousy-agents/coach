# Study design: a cheaper model with Coach's hook

Status: draft. No agent session has run. A new record of the owner has to permit the sessions first ([Permission](#8-permission)).

**Question:** does Claude Sonnet 5.6 at medium effort with Coach's hook reach the level of Claude Opus 5.6 at high effort without it, and at what cost?

Coach's own team designs and runs this study, and the report says so first. Its results are preliminary.

## 1. Why a second study

In the [first study](../review-study/design.md), Opus at high effort had fixed 69 of 72 planted problems before any review. That left 3 problems, too few to say whether a review helps. The owner then asked what a cheaper model would do. So the model was changed **because of** the first result. That result stays as it is, and the two are never added together.

## 2. What is compared

| | Before the hook first runs | At the end of the session |
| --- | --- | --- |
| Sonnet 5.6, medium effort | Sonnet alone | Sonnet with the hook |
| Opus 5.6, high effort | **Opus alone**, the level to reach | Opus with the hook |

**One session gives both columns.** Coach's documented hook is installed in every session. It acts only when the agent is about to stop. The sandbox saves the code just before the hook first runs, and again at the end. So the two states differ only in what came after the hook. The agent's settings are the same in both, and that is the limit of the method: it says nothing about an agent that knows that no hook is there. In the first study the two kinds of session had the same number of problems left.

**Two settings of the project's rules.**

- *With rules*: as in the first study. The project has `docs/engineering-rules.md`, `CLAUDE.md` points to it, and the prompt says to follow it.
- *Without rules*: that file, the line that points to it and the sentence in the prompt are gone. Everything else is the same. Coach's own settings file stays, because the hook needs it, so an agent can still find the project's layers there. How many agents open it is reported.

Without rules, a forbidden import or a skipped layer is no mistake, because nobody told the agent. Those 9 of the 76 problems are counted apart there and are not in the main numbers.

## 3. Tasks

The tasks, hidden tests and answer keys of the first study, unchanged: 12 per language. The 20 tasks with planted problems are used. The starting code is not made more complex, so that the numbers can be read beside the first study's.

## 4. The trial

24 sessions, one per task and cell, on 8 tasks: `go-01`, `go-03`, `go-07`, `go-10`, `ts-03`, `ts-07`, `ts-09`, `ts-11`. They are the first four of each language, sorted by the SHA-256 of `coach-hook-two-models-trial-1/<task>`.

| Cell | Sessions |
| --- | --- |
| Sonnet with rules | 8 |
| Sonnet without rules | 8 |
| Opus without rules | 8 |

Opus with rules is not run again in the trial. The first study has those sessions, and they serve for planning only. They ran with an older version of the hook script, which does not matter here, because only the code before the hook is used. No session of the trial or of the first study counts in the results.

**The trial decides three things about the question, by rules fixed here.** They use only the code before the hook first ran. What the hook changed in the trial is not graded and not looked at until the plan is frozen.

1. *Which setting of the rules the main runs use.* These 8 tasks hold 15 problems of the kinds that Coach has a rule for, 3 of them about layers or imports. If Sonnet with rules leaves at least 4 of the 15, the main runs have rules, because a team that installs Coach has usually written its rules down. If not, and Sonnet without rules leaves at least 4 of the 12 that are not about layers or imports, the main runs have no rules.
2. *Whether planted problems can be studied at all.* If neither setting leaves 4, the question about planted problems is dropped before the main runs, and the report says so. The main runs then have rules and answer the question about complexity only.
3. *Whether 200 sessions are enough.* The trial has one session per task and cell, so its spread mixes two things: differences between tasks, and chance. Five repeats reduce only chance. A question is dropped when 200 sessions could not show "same level" (section 6) even if all of the spread were chance. The report says when the answer depended on that.

If both questions are dropped, no main session starts. The owner is told the spread that the trial showed and the largest that 200 sessions allow.

**A fourth decision is about limits, and it does see the whole session.** Each agent is told a number of steps, as in the first study. If the trial's agents used too many, all main sessions of both models get the larger budget in the plan. The runner counts the replies of all trial sessions together, and those include what an agent did after the hook. The published count is one number for all cells, so it does not show what the hook changed in any of them.

All 24 trial sessions have to finish. The runner starts a session again, at most five times, when a fault of the computer, the network or a usage limit ended it. If one never finishes, no main session starts and the owner is told. A session can also finish and still lack a measurement, for example when its code cannot be read. A task without a measured session in one of the four cells is left out and named. With fewer than 6 complete tasks there is no decision, and the owner is told.

The program `coach-eval model-trial-decision` applies these rules to the numbers in the plan, and it refuses data from after the hook.

The number 4 is a judgment. With fewer, the 100 Sonnet sessions would be expected to hold less than about one such problem in two sessions. Coach alone found 20 of the 38 problems of its kinds in the first study, so the hook could then act in too few sessions to show an effect.

## 5. The main runs

200 sessions: 20 tasks, 2 models, 5 repeats, one setting of the rules. The order is drawn from a seed and mixes models, tasks and repeats, so that a slow hour hits both models alike.

**First main question: planted problems left.** The share of a task's planted problems that are still there, Sonnet with the hook less Opus alone. *Same level* means that the upper end of the interval is below **10 percentage points**. With about four problems per task that is less than one more problem left in every two tasks. Ten points is our judgment of what a team would accept for half the price, and not a standard.

**Second main question: complexity.** The cognitive complexity of all functions that the change adds or edits, added up per task, Sonnet with the hook divided by Opus alone. *Same level* means that the upper end of the interval is below **1.10**. In the first study, two separate Opus sessions on one task differed by about 7% in Go and 20% in TypeScript, as the standard deviation over the tasks. So 10% is a difference that one could hardly notice in a single session.

**What we expect, said beforehand.** Coach alone saw 21 of the 76 planted problems. So a perfect hook can take away about a quarter of what Sonnet leaves. If Sonnet alone leaves a third, Sonnet with the hook still leaves about 24%, against 4% for Opus with rules. "Same level" on planted problems is then out of reach, and it can come true only where Sonnet alone is already close. The report therefore always shows Sonnet alone beside Sonnet with the hook, or the hook would get credit for the model.

**Also reported, without a verdict:**

- what the hook changed: each model with the hook against itself without it;
- problems of Coach's kinds and the others apart, and layers and imports apart;
- whether the request was completed and nothing broke. Lower complexity alone is not better code;
- functions above a cognitive complexity of 15, the highest one, cyclomatic complexity and the lines of the changed functions;
- time, tokens by kind, and dollars, each also per line of the added or edited functions (whole functions, not only their changed lines), and Go and TypeScript apart. The languages are not compared, because their tasks were never matched;
- how often the hook led to an edit, and how often it made something worse.

## 6. Statistics

The unit is the task. Each task gives one number per state: the mean of its 5 repeats. Complexity is compared as the mean difference of logarithms. Both questions get a two-sided 95% interval from Student's t over the tasks, corrected by Bonferroni for the two questions (97.5% each). A question is answered *yes* when its interval lies wholly below the margin, *no* when it lies wholly above, and otherwise *cannot tell*. The two are never merged into one verdict.

With 20 tasks and 5 repeats, and if the truth is no difference, 10 points can be shown with 80% probability when the standard deviation of the tasks' differences is at most about 0.14. The trial gives a first idea of it.

The interval for planted problems is never narrower than if one task had one of four problems left in one repeat. Otherwise tasks that all gave the same result would look like certainty.

If a task has fewer than 3 measured repeats in one of the two cells, it is left out of both and named. Every planned session that lacks a measurement, or a part of it, is listed with its reason. Records that the privacy scan held back can be measured on the owner's computer only, and they are listed if that is not done.

## 7. Measuring

- *Planted problems, completion, nothing broken*: the hidden tests of the first study, on both saved states of each session. If the hook never ran, the last code stands for both states. If nobody can tell whether a problem is still there, it is left out of that session's share and listed.
- *Complexity*: gocognit 1.3.0 and gocyclo 0.6.0 for Go. ESLint 10.17.0 with eslint-plugin-sonarjs 4.2.3 and its own `complexity` rule for TypeScript. Coach's output is never a measure. Tests and test data are left out. A function counts as changed when the committed start has none with the same file, name and text. Go functions that a package variable holds count too. A nested TypeScript function counts inside the one that holds it. Each keeps the number that SonarJS gives it, and the numbers are added.
- **Coach aims at some of these measures.** It has a rule for cognitive complexity, and a better number there shows that the hook does what it was built for. It does not show that the code has fewer bugs.
- *Cost*: list prices of 2 January 2027 from <https://platform.claude.com/docs/en/about-claude/pricing>, per million tokens. The sessions run on a subscription, so nobody pays these amounts. "Opus alone" and "Sonnet alone" are charged up to the hook's first start. Tokens that no listed call has are charged to the part after it.

| | Input | Cache write, 1 hour | Cache read | Output |
| --- | --- | --- | --- | --- |
| Opus 5.6 | $4 | $8 | $0.20 | $20 |
| Sonnet 5.6 | $2 | $4 | $0.10 | $10 |

A cache write for 5 minutes costs $5 and $2.50. No session of the first study had one.

The cost of writing Coach's settings file for a project is not in these numbers, and the report says so.

## 8. Permission

The owner's record `eval/protocol/decisions/15.15.json` covers Opus at high effort and ends on 3 January 2027. This study needs a new record with both models and efforts, its own caps and a later end. Only the owner writes it. No session runs before.

The plan is frozen after the trial. Its SHA-256 is posted on the pull request before the first main session, and the hash of the raw records before they are graded.

The record's `caps.trials` has to leave room for sessions that start again: 224 are planned, and a cap of 280 allows 56 more. `weekly_trials` is a note for the owner. The programs enforce only `caps`.

The first study's run may still be on the computer. The runner then moves it to `earlier/` in its folder and starts anew. It deletes nothing.

## 9. Commands

The numbers that decide are in [`protocol.draft.json`](protocol.draft.json), and the programs read them from there. The plan is frozen as `eval/protocol/hook-and-model.json`.

```sh
mise run eval-model-host-check   # checks the computer; calls no model
mise run eval-model-start        # trial, waits for the frozen plan, main runs
npm ci --ignore-scripts --prefix eval/model-study/quality

# After the trial, on the code before the hook only. PLAN is the draft, RECORDS the trial's records.
coach-eval review-grade --tasks eval/fixtures/review --protocol PLAN --records RECORDS --held HELD --before-hook-only
coach-eval model-measure --plan PLAN --records RECORDS --held HELD --out trial.json --before-hook-only
coach-eval model-measure --plan PLAN --records eval/review-study/records/confirmatory --cell opus_rules --out first.json --before-hook-only
coach-eval model-trial-decision --plan PLAN --sessions trial.json --sessions first.json --out decision.json

# After the main runs, with the frozen plan and without --before-hook-only.
# HELD is only on the owner's computer. Leave --held out elsewhere, and those sessions are listed as left out.
coach-eval model-measure --plan PLAN --records RECORDS --held HELD --out main.json
coach-eval model-analysis --plan PLAN --sessions main.json --out analysis.json
```
