# Size, run counts and expected intervals

Printed by `sample-size.mjs` from `protocol.draft.json`. Do not edit it by hand. A run is one `claude -p` process.

## Runs

| Part | Calculation | Runs |
| --- | --- | --- |
| Runs in a block | none 1, blind 2, coach_hook 1, coach_hook_then_blind 2, coach_tool 1, coach_tool_then_blind 2 | 9 |
| Each of A1 and A2 | 12 × 6 | 72 |
| Each of B1 and B2 | 12 × 6 | 72 |
| Shared by A and B in one language | 12 × 3, counted once | 36 |
| All blocks | 2 × 12 × 9 | 216 |
| Pilot | 2 × 1 × 9 | 18 |
| Labelling | 50 findings, 10 a run, 2 labellers | 10 |
| **Total** | 0.4 weeks at an assumed 600 a week | **244** |

Runs repeated after a usage limit or a fault come on top and are not estimated.

## Expected half-widths, per experiment

The labels use the corrected intervals: 3 primary claims in an experiment, each at 1 − 0.05/3. The plain 95% intervals are for description. All of them come from variation between tasks.

| Comparison | Tasks | Corrected, for the label | Plain 95% |
| --- | --- | --- | --- |
| Gap rate, all problems | 10 | ±0.30 to ±0.43 | ±0.23 to ±0.33 |
| Time or tokens, as a ratio | 12 | ×/÷ 1.94 | ×/÷ 1.67 |
| Gap rate, inside or outside only | 10 | no label | ±0.30 to ±0.40 |
| Gap rate, synthetic tasks only | 7 | no label | ±0.29 to ±0.41 |
| Gap rate, real commits only | 3 | no label | ±0.78 to ±1.11 |

Correcting over all 12 primary claims at once would give ±0.39 to ±0.56 on the gap rate and ×/÷ 2.35 on time and tokens.

The labels come from bootstrap-t intervals on the ratio of means. These widths use Student's t on paired differences, and on the log scale for cost, so they are close but not the same.

How often a true difference in gap rate gets a label, at the high and at the low planning variance:

| True difference | Labelled |
| --- | --- |
| 0.30 | 26% to 54% |
| 0.40 | 47% to 82% |
| 0.50 | 69% to 96% |

## Other budgets

| Tasks per language | Total runs | Gap rate, corrected | Time or tokens, corrected |
| --- | --- | --- | --- |
| 6 | 136 | ±0.68 to ±0.97 | ×/÷ 3.65 |
| 8 | 172 | ±0.44 to ±0.63 | ×/÷ 2.53 |
| **12** | 244 | ±0.30 to ±0.43 | ×/÷ 1.94 |
| 16 | 316 | ±0.24 to ±0.34 | ×/÷ 1.72 |
| 20 | 388 | ±0.21 to ±0.30 | ×/÷ 1.60 |
| 30 | 568 | ±0.16 to ±0.23 | ×/÷ 1.45 |
| 50 | 928 | ±0.12 to ±0.17 | ×/÷ 1.32 |

## Where the widths come from

They are planning values, and the pilot replaces them. For one planted problem, the variance of the difference between two methods is taken as 0.3 to 0.5 (0.5 is what two unrelated methods that each miss half would give), and the correlation between problems in one task as 0.1 to 0.2. The standard deviation of the paired difference in cost is taken as 0.8 on the log scale, which is a guess.
