# How often the intervals are right

Printed by `interval-check.mjs`, with 40,000 invented studies per row and a fixed seed. Nothing here comes from a run of an agent. The worlds are guesses about what the study could meet, not predictions.

| Invented world | Tasks | Corrected (aim 98.3%) | Plain (aim 95.0%) | Corrected range wholly too low, in Coach's favour | Wholly too high, against Coach |
| --- | --- | --- | --- | --- | --- |
| Missed problems: Coach finds 90% of its own kind and no others, blind about 70% of all | 10 | 98.0% | 95.0% | 0.5% | 1.5% |
| Missed problems: Coach finds 97% of its own kind and no others, blind about 90% of all | 10 | 98.3% | 92.1% | 0.2% | 1.5% |
| Missed problems: both find about two in three | 10 | 98.2% | 95.2% | 0.9% | 1.0% |
| Time or tokens: both vary alike, log spread 0.57 | 12 | 97.7% | 93.7% | 1.2% | 1.1% |
| Time or tokens: Coach steady at 0.1, blind review varies by 0.8 | 12 | 95.9% | 91.2% | 0.3% | 3.8% |
| Time or tokens: Coach steady at 0.1, blind review varies by 1.2 | 12 | 92.4% | 86.1% | 0.3% | 7.3% |
| Time or tokens: Coach varies by 0.8, blind review steady at 0.1 | 12 | 96.1% | 91.4% | 3.7% | 0.3% |
| Time or tokens: Coach costs much in one task in five and almost nothing otherwise | 12 | 92.1% | 89.9% | 6.9% | 0.9% |

With 10 to 12 tasks the intervals are approximate. They are weakest where the time or tokens of one method vary much more than the other's. Few tasks then seldom include a very expensive one, so that method looks cheaper than it is. The error favors whichever method varies more, and that can be Coach: a hook that is usually quiet and sometimes sets off a lot of work is such a case. The report therefore prints every task's values.
