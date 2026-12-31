# Sample size and run budgets

Printed by `sample-size.mjs` from `protocol.draft.json`. Do not edit it by hand. A run is one `claude -p` process.

## Does the planned size follow from the inputs?

| Step | Value |
| --- | --- |
| Tests | 16, so each interval is at 1 − 0.05/16 |
| Clusters, at least | 88 (66 generated programs and 22 repositories), so t = 3.041 on 86 degrees of freedom |
| Tasks with problems for 90% power at a difference of 0.20 | 132 per language |
| Controls, one task in four | 44 per language |
| Blocks | 176 per language, 352 in all |
| Runs in a block | 12: S0 2, S1 2, blind 2, coach_hook_then_blind 2, coach_tool 1, coach_tool_then_blind 2, self_review 1 |
| Confirmatory runs | 352 × 12 = 4,224 |
| Pilot | 336 runs |
| Labellers | 90 runs |
| **Total** | **4,650 runs**, 7.8 weeks at an assumed 600 a week |

Reruns after a usage limit or a harness error come on top. They are not estimated.

At this size:

- Power for a difference of 0.20 is 91%. If one block in ten gives no usable pair, it is 86%.
- Power for inside problems alone, at a difference of 0.30, is 94%.
- "No worse", which a cost claim also needs, is reached 58% of the time when the two methods are truly equal, and 99% when Coach misses 0.10 less. To reach it 90% of the time at equality takes 292 tasks with problems per language.

## Runs needed for each scope

Pilot and labellers included. In brackets: tasks with problems plus controls, per language.

| Scope | Tests | Runs in a block | Detects 0.20 | Detects 0.25 | Detects 0.30 |
| --- | --- | --- | --- | --- | --- |
| Everything | 16 | 12 | 4,650 (132 + 44) | 3,162 (86 + 28) | 2,394 (62 + 20) |
| All four experiments, no `_then_blind` arms | 16 | 8 | 3,146 (132 + 44) | 2,154 (86 + 28) | 1,642 (62 + 20) |
| One language, hook and tool, no `_then_blind` arms | 8 | 8 | 1,474 (118 + 40) | 1,042 (78 + 26) | 802 (56 + 18) |
| Tool only, both languages, no `_then_blind` arm | 8 | 6 | 2,148 (118 + 40) | 1,500 (78 + 26) | 1,140 (56 + 18) |
| Hook only, both languages, no `_then_blind` arm | 8 | 6 | 2,148 (118 + 40) | 1,500 (78 + 26) | 1,140 (56 + 18) |
| One experiment (tool, one language), no `_then_blind` arm | 4 | 6 | 984 (104 + 34) | 696 (68 + 22) | 552 (50 + 16) |

The same columns size a refutation. The claim is refuted when the interval excludes a gap rate 0.10 lower than the blind review's, so a true gap rate 0.10, 0.15 or 0.20 *higher* than the blind review's needs the runs under 0.20, 0.25 and 0.30.

## What a total budget can detect

The smallest true difference in gap rate, over all problems, that is found with 90% power. **Bold** is as good as the plan. Plain is good enough for the fallback of 0.25. In brackets is underpowered, so that scope gets estimates and no verdict of "supported".

| Scope | 500 runs | 1,000 runs | 1,500 runs | 2,000 runs | 3,000 runs | 5,000 runs |
| --- | --- | --- | --- | --- | --- | --- |
| Everything | too few | too few | (0.44) | (0.35) | (0.26) | **0.19** |
| All four experiments, no `_then_blind` arms | too few | (0.46) | (0.32) | (0.26) | 0.21 | **0.15** |
| One language, hook and tool, no `_then_blind` arms | (0.47) | 0.25 | **0.20** | **0.17** | **0.13** | **0.10** |
| Tool only, both languages, no `_then_blind` arm | too few | (0.33) | 0.25 | 0.21 | **0.16** | **0.12** |
| Hook only, both languages, no `_then_blind` arm | too few | (0.33) | 0.25 | 0.21 | **0.16** | **0.12** |
| One experiment (tool, one language), no `_then_blind` arm | (0.33) | **0.20** | **0.16** | **0.13** | **0.11** | **0.08** |

## The other claims, at those budgets

For the best scope that each budget can carry at 0.25 or better, keeping as many experiments as possible.

| Total runs | Scope | Tasks per language | All problems | Inside only (needs 0.30) | Cost ratio detected (needs 0.50) | No worse, if truly equal |
| --- | --- | --- | --- | --- | --- | --- |
| 500 | None: estimates only |  |  |  |  |  |
| 1,000 | One language, hook and tool, no `_then_blind` arms | 74 + 24 | 0.25 | 0.36, underpowered | 0.67 | 36% |
| 1,500 | One language, hook and tool, no `_then_blind` arms | 120 + 40 | 0.20 | 0.28 | 0.69 | 54% |
| 2,000 | One language, hook and tool, no `_then_blind` arms | 166 + 56 | 0.17 | 0.24 | 0.70 | 68% |
| 3,000 | All four experiments, no `_then_blind` arms | 124 + 42 | 0.21 | 0.29 | 0.69 | 55% |
| 5,000 | Everything | 142 + 48 | 0.19 | 0.27 | 0.69 | 61% |

The cost figures rest on a guess, a standard deviation of 0.8 on the log scale. The variances are planning values. The pilot replaces all three.
