# What each agent is told

These are the complete prompts of the study. The harness adds nothing to them, apart from filling in the marked places.

| File | Who gets it |
| --- | --- |
| [`author.md`](author.md) | The coding agent, in every arm |
| [`blind-review.md`](blind-review.md) | The blind reviewer, in a new process |
| [`act.md`](act.md) | The coding agent, with the blind reviewer's findings |
| [`coach-tool.md`](coach-tool.md) | The coding agent, when it uses Coach as a tool |
| [`label-findings.md`](label-findings.md) | Two new agents, after all reviews are done, to check the matching program |
| [`findings-list.md`](findings-list.md) | Part of `blind-review.md` and `coach-tool.md` |

| Place | Filled with |
| --- | --- |
| `{{request}}` | The task's `request.md` |
| `{{visible_test}}` | The task's `visible_test` |
| `{{steps}}` | The budget of the role, from `budget.steps` in the protocol |
| `{{findings_path}}` | A file outside the repository, the same path in every arm |
| `{{findings_list}}` | `findings-list.md` |
| `{{items}}` | Ten findings without their arm, each with its file, line, category and sentence, 30 lines of code to each side, and the known problems of its task |
| `{{findings}}` | The reviewer's lines, as written, in the order it wrote them |

- Every agent with a prompt is told a budget: 25 steps for the change, 20 for the blind review, 12 for the fixes after it, and 32, the sum of those two, for the review with Coach and its fixes. The protocol's `budget` says when the pilot makes all of them larger.
- With Coach as a hook there is no prompt for the review. The author is told its 25 steps and nothing about the fixes that the hook asks for, and sees what the hook script prints.
- When a review lists nothing, `act.md` is not sent, because there is nothing to act on.
- The files do not mention a study, planted problems or another kind of review.
- The prompts are fixed by hash before the first run that counts. They do not change after the pilot either. If it shows that one does not work, no confirmatory run starts.
