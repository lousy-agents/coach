# Size, run counts and expected intervals

Printed by `sample-size.mjs` from `protocol.draft.json`. Do not edit it by hand. A run is one `claude -p` process.

## Runs

| Part | Calculation | Runs |
| --- | --- | --- |
| Runs in a block | none 1, blind 2, coach_hook 1, coach_hook_then_blind 2, coach_tool 1, coach_tool_then_blind 2 | 9 |
| Each of A1 and A2 | 50 × 6 | 300 |
| Each of B1 and B2 | 50 × 6 | 300 |
| Shared by A and B in one language | 50 × 3, counted once | 150 |
| All blocks | 2 × 50 × 9 | 900 |
| Repeats | 2 × 10 tasks × 2 × 5 | 200 |
| Pilot | 2 × 5 × 10 | 100 |
| Labelling | 100 findings, 10 a run, 2 labellers | 20 |
| **Total** | 2.0 weeks at an assumed 600 a week | **1,220** |

Runs repeated after a usage limit or a fault come on top and are not estimated.

## Expected half-widths, per experiment

The labels use the corrected intervals: 3 primary claims in an experiment, each at 1 − 0.05/3. The plain 95% intervals are for description. All of them come from variation between tasks. The repeated runs are not in them.

| Comparison | Tasks | Corrected, for the label | Plain 95% |
| --- | --- | --- | --- |
| Gap rate, all problems | 40 | ±0.12 to ±0.18 | ±0.10 to ±0.14 |
| Time or tokens, as a ratio | 50 | ×/÷ 1.32 | ×/÷ 1.26 |
| Gap rate, inside or outside only | 40 | no label | ±0.13 to ±0.18 |
| Gap rate, synthetic tasks only | 24 | no label | ±0.13 to ±0.19 |
| Gap rate, real commits only | 16 | no label | ±0.17 to ±0.24 |

Correcting over all 12 primary claims at once would give ±0.15 to ±0.22 on the gap rate and ×/÷ 1.41 on time and tokens.

The labels come from bootstrap-t intervals on the ratio of means. These widths use Student's t on paired differences, and on the log scale for cost, so they are close but not the same.

How often a true difference in gap rate gets a label, at the high and at the low planning variance:

| True difference | Labelled |
| --- | --- |
| 0.17 | 47% to 82% |
| 0.22 | 73% to 97% |
| 0.30 | 95% to 100% |

## Other budgets

| Tasks per language | Total runs | Gap rate, corrected | Time or tokens, corrected |
| --- | --- | --- | --- |
| 20 | 680 | ±0.21 to ±0.30 | ×/÷ 1.60 |
| 30 | 860 | ±0.17 to ±0.24 | ×/÷ 1.45 |
| 40 | 1,040 | ±0.14 to ±0.20 | ×/÷ 1.37 |
| **50** | 1,220 | ±0.12 to ±0.18 | ×/÷ 1.32 |
| 75 | 1,670 | ±0.10 to ±0.14 | ×/÷ 1.25 |
| 100 | 2,120 | ±0.09 to ±0.12 | ×/÷ 1.22 |

Three runs of every main arm on all 50 tasks would take 2,020 runs in all.

## Where the widths come from

They are planning values, and the pilot replaces them. For one planted problem, the variance of the difference between two methods is taken as 0.3 to 0.5 (0.5 is what two unrelated methods that each miss half would give), and the correlation between problems in one task as 0.1 to 0.2. The standard deviation of the paired difference in cost is taken as 0.8 on the log scale, which is a guess.
