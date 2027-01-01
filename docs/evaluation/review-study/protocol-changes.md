# Changes to the protocol after Coach was run on tasks

On 1 January 2027 at about 00:50 UTC, the agent that writes the protocol and the analysis ran Coach v0.18.0 on the twelve TypeScript tasks and saw the result. The last protocol before that is [`protocol.draft.json` at `ab8584a1`](https://github.com/lousy-agents/coach/blob/ab8584a1/docs/evaluation/review-study/protocol.draft.json). The coordinating agent knows that the scan happened, and not what it showed.

Every later change to classes, counts, weights, matching, labels or sample size is listed here until the protocol is frozen. Whoever checks the report compares the frozen protocol with `ab8584a1`, and looks for a change that is missing here or that the result could have prompted.

| Commit | Change | Reason | Could it favor Coach? |
| --- | --- | --- | --- |
| `e7bb61b2` | `problem_classes.counts.typescript`: inside 5, 8, 7 and outside 5, 4, 4, 4, 3, instead of 7, 7, 6 and 4 each | The old numbers were the plan. The new ones are what the finished tasks hold, as `tasks/typescript.md` had stated before the scan | No. No task changed, and no number is worked out from these counts |
| `e7bb61b2` | `problem_classes.not_planted`: a planted problem may fall into a documented gap of a Coach rule, and still counts as inside | The scan showed that the old words were untrue: the authors never read the rules' documentation, so they could not avoid the gaps | No. Leaving such problems out would have favored it |
| `e7bb61b2` | `deviations`: the scan itself | It happened | No |
