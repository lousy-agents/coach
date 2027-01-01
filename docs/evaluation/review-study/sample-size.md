# Size, run counts and expected intervals

Printed by `sample-size.mjs` from `protocol.draft.json`. Do not edit it by hand. A run is one `claude -p` process.

## Runs

| Part | Calculation | Runs |
| --- | --- | --- |
| Runs in a block | none 1, blind 2, coach_hook 1, coach_tool 1 | 5 |
| Each of A1 and A2 | 12 × 4 | 48 |
| Each of B1 and B2 | 12 × 4 | 48 |
| Shared by A and B in one language | 12 × 3, counted once | 36 |
| All blocks | 2 × 12 × 5 | 120 |
| Pilot | 2 × 1 × 5 | 10 |
| Labelling | 50 findings, 10 a run, 2 labellers | 10 |
| **Total** | 0.2 weeks at an assumed 600 a week | **140** |

Runs repeated after a usage limit or a fault come on top and are not estimated.

## Expected half-widths, per experiment

The labels use the corrected intervals: 3 primary claims in an experiment, each at 1 − 0.05/3. The plain 95% intervals are for description. All of them come from variation between tasks.

| Comparison | Tasks | Corrected, for the label | Plain 95% |
| --- | --- | --- | --- |
| Gap rate, all problems | 10 | ±0.29 to ±0.41 | ±0.22 to ±0.32 |
| Time or tokens, as a ratio | 12 | ×/÷ 1.92 | ×/÷ 1.66 |
| Gap rate, inside or outside only | 10 | no label | ±0.29 to ±0.39 |
| Gap rate, Go, synthetic tasks only | 7 | no label | ±0.29 to ±0.41 |
| Gap rate, Go, real commits only | 3 | no label | ±0.78 to ±1.11 |

Correcting over all 12 primary claims at once would give ±0.38 to ±0.54 on the gap rate and ×/÷ 2.30 on time and tokens.

How often a true difference in gap rate gets a label, at the high and at the low planning variance:

| True difference | Labelled |
| --- | --- |
| 0.30 | 27% to 56% |
| 0.40 | 49% to 84% |
| 0.50 | 72% to 96% |

## Other budgets

| Tasks per language | Total runs | Gap rate, corrected | Time or tokens, corrected |
| --- | --- | --- | --- |
| 6 | 80 | ±0.45 to ±0.65 | ×/÷ 3.17 |
| 8 | 100 | ±0.35 to ±0.49 | ×/÷ 2.42 |
| **12** | 140 | ±0.29 to ±0.41 | ×/÷ 1.92 |
| 16 | 180 | ±0.24 to ±0.34 | ×/÷ 1.71 |
| 20 | 220 | ±0.20 to ±0.29 | ×/÷ 1.60 |
| 30 | 320 | ±0.16 to ±0.23 | ×/÷ 1.45 |
| 50 | 520 | ±0.12 to ±0.17 | ×/÷ 1.32 |

## Where the widths come from

They are planning values, and the pilot replaces them. For one planted problem, the variance of the difference between two methods is taken as 0.3 to 0.5 (0.5 is what two unrelated methods that each miss half would give), and the correlation between problems in one task as 0.1 to 0.2. The standard deviation of the paired difference in cost is taken as 0.8 on the log scale, which is a guess.
