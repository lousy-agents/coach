# Were the other findings right?

Exploratory: this check was added after the results were known.

Most findings of the reviews match no planted problem. Two AI agents, one per language, checked all 97 findings of the 22 tasks that count. They got the code as it was when the review started, the findings in random order, and [these instructions](checker-brief.md), without the source of a finding. The word "coach" was replaced in the sentences. Their style can still give a source away.

| Source | Findings | Right, and worth a change | True, but better left alone | Wrong | Undecided |
| --- | --- | --- | --- | --- | --- |
| Blind review, Go | 14 | 10 | 4 | 0 | 0 |
| Agent with Coach as a tool, Go | 17 | 7 | 10 | 0 | 0 |
| Coach's hook, Go | 36 | 0 | 36 | 0 | 0 |
| Blind review, TypeScript | 14 | 5 | 9 | 0 | 0 |
| Agent with Coach as a tool, TypeScript | 15 | 4 | 11 | 0 | 0 |
| Coach's hook, TypeScript | 1 | 0 | 1 | 0 | 0 |

The instructions told them to count a mere measurement of code that reads well as not worth a change, and most findings of the hook are such measurements. So the gap between the hook and the others comes partly from that rule.

They ran the code for 53 of the 97. One finding of the blind review and one of the agent with Coach name the same planted problem, `ts-05` p4. The others are not about planted problems. In `go-04` the blind review and the agent with Coach name the same mistake, a lock taken from a live writer. The checker called the first worth a change and the second not, because only the first also names computers whose clocks differ. Judged alike, the counts would be 15 and 12, or 14 and 11.

None of the 11 findings in the third column of the agent with Coach as a tool came from a rule of Coach. The agent saw them while reading the code again. We have no run in which an agent reads its code again without Coach, so we cannot say whether Coach helped.

`findings-checked.jsonl` has each finding with its record, verdict, whether the code was run (`how`), and a note.
