# What the two design reviews changed

Two reviews of the design as committed in `9991bcbb`, on 2026-12-31: `system-design-expert` on the harness, and a fresh general-purpose agent on fairness. Neither saw the other's findings. They reviewed the design only; no agent trial ran.

## Fairness

| Finding | Leans towards | Decision |
| --- | --- | --- |
| The hook's combined gap rate cannot fall much below 0.50, so the mix nearly decides A | Blind review | Accepted. The arithmetic is stated in section 9, and inside-only is a claim of its own. The combined claim stays, because the hypothesis is about all gaps |
| Doing nothing would win the speed and token claims | Coach | Accepted. A cost claim now needs quality shown to be no worse. The cost-only fallback can no longer support a claim |
| A win in B may come from the second look | Coach | Accepted. Findings are marked as Coach's or not, `self_review` is never dropped, and credit needs `coach_tool` to beat it |
| The rules document left out two inside classes, and "leave style alone" could silence them | Coach | Accepted. All five expectations are stated; the instruction is now "ignore formatting and naming only" |
| Category matching always fits the hook, and the allowed error equalled the effect | Coach | Accepted. Place is primary, call sites and import lines count, and the verdict has to survive a correction for error |
| Naming a problem counts even if it is not fixed | Coach | Accepted in part. The directive defines a gap by reporting, so that stays; fewer problems left is now also required |
| The reviewer is chosen on recall, from a small pilot | Mixed | Accepted in part. The rule stays; both candidates' results and cost are printed, and `/code-review` is pinned |
| Some of the hook's costs are missed | Coach | Accepted. Whole-session difference, build cache and prompt-cache rules added |
| The class mix is unspecified, and the pilot could change it | Either | Accepted. Even split, fixed before the pilot; the left-out rules are listed |
| "Refuted" can hide a real but small saving | Mixed | Accepted. Refuted now carries one of three labels; Bonferroni intervals replace Holm; the size allows for shared repositories |
| The policy file names Coach to the reviewer | Unclear | Accepted. It is removed from the reviewer's copy |
| Four decisions were not logged, and D2, D3 and D7 were scored generously | | Accepted. D13 to D16 added. D2 and D7 are now low confidence. D3 stays supported, because Go generation was shown to work with the pin restored |

## Harness

| Finding | Decision |
| --- | --- |
| Real-commit tasks could contain their own answer key | Accepted: tests removed, dependency search, key search before every arm |
| Tests for request 1 fail after request 2 | Accepted: graded with the second request's tests; proofs checked on both trees |
| Token totals are lost when a process is killed | Accepted: summed per request, with the CLI total as a cross-check |
| Prompt-cache expiry can load one arm with its whole history | Accepted: lifetime pinned, gap recorded, flagged blocks shown apart |
| The hook could fire in the reviewer's process | Accepted: settings per process, with an expected hook count |
| `/code-review` skips untracked files and hides findings | Accepted: explicit target, flags and a probe |
| Rerunning a parent can mix sessions in one block | Accepted: snapshots with parent links |
| Usage-limit handling differed from the approved design | Accepted: now the same |
| The isolation host is undecided, and copying could copy a credential | Accepted: the owner names the host; a fixed list of files is copied |
| The import fences block operators that call detectors | Accepted: placement stated in `harness-gaps.md` |
| Copies may start with cold build caches | Accepted |
| Two hook runs make a gap ambiguous | Accepted: defined over both runs |
| The privacy scan could stop the study | Accepted: one record is held back instead |
| `eval-trend` needs no change | Accepted |

## Second look, at `718d9012`

Both reviewers checked the revision. Everything they raised was accepted:

- The matcher's error gate could not be passed: its constructed set held cases that the rule always gets "wrong", and 0.90 allowed two errors in 75. The constructed set is now a test of the code, and the gate is 0.80 on real findings, with the correction still required.
- "No worse" needed Coach to look better. It now uses the plain 95% interval, and section 9 prints how often it is reached.
- The inside claim is nearly impossible to refute. Section 9 says so, and the headline calls it conformance.
- The hook's own findings are now sampled for matcher error.
- The hook reviews earlier than the blind reviewer, which can count against it. A second count is reported.
- A quality win in B that a second look explains says so in the verdict.
- Token counting by message would have undercounted output, which corrects the first review's own advice.
- The protocol draft now says what the design says about withheld verdicts, the worse token total, and where the whole-session check applies. It also lists the class counts.
- The slices had two import-fence errors, a missing shared type, three wrong dependencies and four gaps with no done item.


## Size check, after the reviews

Working out the size as a script that can be rerun changed three numbers. Neither review had caught them.

- A block is 12 runs of the CLI, not "about ten", and the pilot and labellers had been left out: 4,650 runs instead of 3,300.
- The size used the normal distribution, while the verdicts use Student's t with clusters. 124 tasks gave 88% power, not 90%. The plan is now 132 and 44 controls.
- The fallback order accepted a weaker claim everywhere before dropping an arm or a language that would have saved more. It now narrows the scope first.

## Resize, on the owner's word

On 2026-12-31 zach called the size "overly conservative" and asked for "a snapshot of current state with pragmatic best effort", sized like public benchmarks, and for a report that lets others reproduce the results. The plan went from 4,650 runs to 1,220. This undoes parts of what the two reviews had asked for:

| Reviewed design | Now | What is lost |
| --- | --- | --- |
| `self_review` arm | None | A win in B cannot be told apart from the benefit of any second look |
| Two requests per session | One | The hook's cost over several turns is worked out, not measured |
| Documented gaps planted as a class | Listed in the report | How often they matter |
| A cost claim needs quality no worse | The gap label is always printed beside the cost label | A cost label can read "supported" while quality is worse; the line says so |
| Accuracy gate on matching, 450 labels | Error reported and corrected for, 100 labels | A tighter estimate of the error |
| Sixteen corrected tests | Three per experiment, corrected within it | Protection across all four experiments together |

## Fresh fairness review of the resized design, at `fe0c4023`

A fresh general-purpose agent that had not seen this file reported 12 problems. All were accepted:

| Problem | Change |
| --- | --- |
| The reviewer was chosen by gaps alone, but also decides the speed and token claims | A rule for ties was added. The later 24-hour plan fixes one reviewer instead |
| The 50/50 mix nearly decides the hook's result | Every gap label names the mix, with the break-even share |
| Problems fixed before the review count as gaps | The gap rate over problems still present is printed too |
| Hook findings have no category; place alone can credit an unrelated finding | A fixed table of rule to category; both matches printed side by side; labeller blinding called partial |
| "Inconclusive" also covered checks that disagree | Two reasons, always printed. The same checks in every file |
| A method's own failure could be rerun away | Only harness, network and usage-limit faults restart. Other failures count as results |
| "Probably settled" was too strong | Replaced with chances of a label |
| The 5% and 20% bounds assume exact intervals | Stated as a condition; coverage checked by simulation; the interval method named |
| A small rerun would look like a failure half of the time | The output says so |
| The proof of protocol first rests on the team's own clock | Called evidence, not proof. A second hash after the last run. Withheld transcripts stated |
| Four threats were missing | Added |
| "New tasks that no model has seen" was too strong | Reworded; real commits after a model's cutoff recommended |

## Cut to 24 hours

On 2026-12-31 zach asked for the finished report within 24 hours. The study went from 50 tasks per language to 12, without repeats or a choice of reviewer. The intervals are about two and a half times as wide.

**The interval method changed too, before any run.** The plan was to resample tasks (bootstrap-t). A simulation with ten tasks and a gap rate that moves in quarters showed resampled intervals up to 20 times as wide as Student's t, because many resamples have almost no spread. Student's t came close to its nominal 98.3%, so it is used instead, and the shortfall is reported.

**TypeScript lost its real commits.** They needed a package install that was not permitted. All twelve TypeScript tasks are synthetic, which departs from the goal's balance of generated tasks and real code. The scope says so, and the two languages are not compared.

## Review of the analysis code

Two reviewers, a blind one and `system-design-expert`, read the analysis at `8d08ebdd`, before any run. The statistics and the order of the labels held up. They showed that the code and this design disagreed, so both were settled before the freeze:

- A lost token count is left out and listed. The design said it would be charged at the cap, which is an invented number.
- A claim needs at least five tasks, an interval and checks that could be made. Otherwise it gets no verdict.
- The analysis refuses a protocol whose rules differ from its own, and records of versions, tasks or arms that the protocol does not name.
- The simulation had assumed that both methods vary alike. When one method varies far more than the other, the ranges hold the true value only 92% to 96% of the time. [`interval-check.md`](interval-check.md) replaces the earlier figures of 96.2% to 98.3%.
- Three planned descriptions are dropped because nothing computes them: the whole-session difference between S0 and S1, cost at list prices, and whether a finding was in Coach's output. The outside problems that `coach_tool` names stand in for the last one.

**The second round**, by two fresh reviewers at `7296cb70`, found faults that would have changed results. Most are fixed in the code:

- A blind review that ended normally without a findings list counted as 100% missed, but was not listed as a failure. A hook that did not run was dropped as a fault of the setup, which hid a failure of Coach. Both now count and are listed.
- A matching error that was not measured was read as zero.
- The interval check was said to err against Coach only. It errs in favor of whichever method varies more, and two more rows show that.
- Grades kept back for private data, and a language with fewer tasks than the other, would have stopped the report.
- The hash of the raw records could be left out without a warning. It is now required, with its comment.

Not changed: a block with a missing arm is left out whole, and a problem's group is taken from the answer key.

**A third look** at the fixes found that an extra run of the hook was reported as none, which would have let a blind review with Coach's hook in it count. Such a block is now left out. It also found that the share of missed matches was defined too low for an arm with many findings, which would probably have favored Coach. The definition now scales up from the labelled sample.

**The two combined arms were dropped** on 1 January, before any run, to fit the usage limit: 140 runs instead of 244.

**Coach was run on the TypeScript tasks too early.** On 1 January the analysis thread ran the scan command on all twelve, to try it. The tasks' own page forbids that before the last run, so that nobody changes a task after seeing what Coach finds. From then on those tasks changed only for faults that a reviewer found, and they are frozen at `821fd8b2`. [protocol-changes.md](protocol-changes.md) lists the changes. The scan for the report is made again on the frozen tasks. The Go tasks are not scanned before they are frozen.
