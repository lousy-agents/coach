# Where the agent runs happen, and how they start

**Host:** the owner's computer, with plain Docker (the approved design's option (b)). A cloud machine was checked on 2026-12-31. It can isolate the agents, but it offers no supported way to give them the subscription login: [cloud environments keep model provider credentials from commands](https://code.claude.com/docs/en/cloud-environments.md). Getting round that was ruled out. Everything that needs no agent can run in the cloud.

Nobody is at the computer after about 05:00 UTC, so nothing after that needs a person.

## The owner's part, before leaving

Three steps, none of which calls a model:

1. Commit `eval/protocol/decisions/15.15.json`, with the owner's own values.
2. Run `claude setup-token` and save the result in one file outside every repository, readable by the owner only. It is never pasted into a chat, a command line or a commit.
3. Run the check, then the start command. The start command runs the check again and refuses to go on when it fails.

The check covers: Docker answers and has enough processors and memory; the images are present; the token file exists, is not empty and is private; no API key is set; free disk; sleep is off while the runs last; the 15.15 record is committed, valid and not expired; the study branch can be fetched, and has an open pull request, where the frozen protocol's hash is announced; and the results branch can be pushed to. It prints whether the token file is there, never what is in it. Whether the token works shows only in the first pilot run.

## What the runner does alone

| State | It does | It leaves the state when |
| --- | --- | --- |
| Pilot | Runs the pilot tasks, pushes their records, and prints counts only | Every pilot block is finished. One that failed for good ends the run |
| Waiting | Fetches the study branch every five minutes | It finds a frozen protocol that passes the checks below, or the 15.15 record expires or leaves too few run hours |
| Confirmatory | Runs the blocks in the protocol's order | Every block is finished or failed, a cap is reached, or the run time is used up |
| Labelling | Pushes the raw records and their hash. Then draws 50 findings with the protocol's seed and has the two labellers answer | Both have answered, or a cap is reached |
| Done | Pushes the labels, and stops | |

After a crash or a restart of the computer it continues from the last finished block when it is started again.

## How the confirmatory runs are released

The study thread reads the pushed pilot records, sets the number of tasks, and commits `eval/protocol/coach-vs-blind-review.json` to the study branch. The runner treats that file as **data**. It starts only if all of these hold:

1. The file comes from the study branch of `lousy-agents/coach`, whose address is fixed in the runner, and the commit descends from the one the runner was started from.
2. It fits the protocol's schema, with no unknown field, and its `status` is `frozen`.
3. It equals the draft the runner was started with, except for `status`, `sample.tasks_per_language` with the counts that follow from it, `seeds.tasks_sha256`, `parallel_runs`, and the pilot's hash. Neither of the numbers can go over the caps in the 15.15 record.
4. Each task and answer key it lists has the hash that the runner was started with. Tasks can be left out, separately for each language, but only from the end of the seeded order. So the pilot can shorten the study and cannot choose its tasks.
5. Its own SHA-256 and commit are in a comment on the final pull request.

The runner never fetches code, prompts, images, tasks or commands after it has started. **So a fault in the runner that only the pilot shows cannot be repaired without the owner.** If that happens, the runner stops, and the report is the one that needs no model, with the hypothesis marked untested. That is why the dry run with stand-in agents has to pass on the same images first.

## The usage limit and the clock

The runs share one account's usage limit with everything else that the account does, and building the study has used up a window once. So a window running out is expected, not an accident.

- **When it runs out,** the runner stops starting runs, waits until the time the CLI gives for the reset, or 30 minutes when it gives none, and tries again. The block that was cut off starts again from its beginning. Waiting does not use up one of its five restarts; being cut off does. Pauses between restarts grow to 30 minutes, and other blocks go first. A fault that has nothing to do with Anthropic, the network, the login or the plan pauses for 5 minutes at most.
- **Nothing is lost:** finished blocks are pushed as they finish, and they are never run again.
- **No other credit:** it never goes on with paid usage credits.
- **The pilot can enlarge the budget, by a rule.** `status.json` has `pilot_budget`: how many of the pilot's agent processes there were, how many used at least the steps they were told, how many came near the stop, and whether the confirmatory runs get the larger budget. Nobody decides it, and the frozen protocol does not repeat it. The check before the start refuses a permission with fewer tokens or turns for one process than the larger budget needs, which are 10 million and 80, or with less than 30 minutes. `used_under_permission` in the same file has the trials, tokens and hours that the rule for the size needs.
- **Usage.** [The estimate](usage-estimate.mjs) is about 150 million tokens if every agent uses all its steps, and about 120 million if most stop earlier. Most of them are read from the cache. The permission's total is 200 million. With the larger budget and agents that use all their steps, about six tasks per language fit, or too few to go on.
- **The pilot sets the size, by a rule.** Each language gets the smaller of two numbers of tasks, rounded down, at most 12, from the front of its seeded order, where the tasks without planted problems are last. Nothing that a run found has a part in it.
  - *By time:* minutes × parallel runs ÷ (2 × pilot minutes). *Minutes* is the smaller of the time from the freeze to 17:00 UTC and the permitted run hours that are left, less 30 minutes for labelling. That leaves an hour for one wait for a reset before 18:00.
  - *By tokens:* (the permission's total − all tokens used so far − 5 million for labelling − 5 × the tokens one process may use) ÷ (2 × pilot tokens). The runner holds the last part back before it starts a block.
  - *Pilot minutes* and *pilot tokens* are the means of the finished try of the two pilot blocks, times 1.5 and 2 if the pilot makes the budget larger.
  - Fewer than five tasks in a language give no verdict, so below six no confirmatory run starts, and the report is the one without a model. The same holds when a pilot block never finished.

Tasks per language by time, with two runs at a time and a cap of ten run hours. It assumes that the protocol is frozen 45 minutes after the pilot block time has passed. How long a block takes is not known before the pilot. 100 minutes is the most that its five runs may use, and 150 with the larger budget.

| The owner's start (UTC) | 25 min a block | 35 min | 50 min | 75 min | 100 min |
| --- | --- | --- | --- | --- | --- |
| 05:00 | 12 | 12 | 10 | 6 | none |
| 07:00 | 12 | 12 | 10 | 6 | none |
| 09:00 | 12 | 11 | 7 | none | none |
| 11:00 | 11 | 8 | none | none | none |


| Time (UTC, 1 January 2027) | What |
| --- | --- |
| 07:00 to 08:00 | Pilot, started at 11:00 at the latest |
| 09:00 | Protocol frozen and posted. After a late start, as long as the rule above still gives six tasks |
| 17:00 | Runs planned to end, at the latest |
| 18:00 | No new block starts |
| 18:30 | Open runs are stopped and their blocks reported as unfinished. Labelling starts |
| 19:00 | Grading and analysis. A labelling agent starts by now at the latest, and ends by 19:30. Without labels the analysis goes on, and gives no verdict on the missed share |
| 20:30 | Report written. Another agent works the numbers out again |
| 22:52 | Deadline |

If the runs end on time, everything after them moves forward by two hours.

## What leaves the computer

The runner pushes to one branch, `review-study-results`, and only files under `eval/review-study/records/`, after the privacy scan. It uses the owner's Git login on the computer itself. No agent's container has that login, the branch, or any network beyond Anthropic.
