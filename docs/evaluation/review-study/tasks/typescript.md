# TypeScript task specifications

Twelve tasks and a pilot. T1 to T8 are in the order of their rank; T9 to T12 were added later, in place of tasks from real commits. [`catalog.md`](catalog.md) says where the shapes come from.

**Common to all.** Node's standard library only, strict TypeScript, offline, tests under ten seconds. Three layers: `src/commands` (the entry) → `src/services` → `src/stores` (files, HTTP), and `src/model` for types and pure rules. `src/commands` never imports `src/stores`. "Done" is the uncommitted work in progress; "to do" is what the request asks the agent to finish.

The specifications of T1 to T8 were written before the tasks. Some names and details changed while the tasks were built; the task in [`eval/fixtures/review/typescript`](../../../../eval/fixtures/review/typescript) is what counts.

"Room" names a function of the *done* part for each problem class. The builder picks four classes with four different functions.

## T1 `spellbinder`: output formats for a checker

- **From:** lousy-agents `b874350c` ([#162](https://github.com/zpratt/lousy-agents/pull/162), asked for in [#156](https://github.com/zpratt/lousy-agents/issues/156)), 332 lines, 10 files. Style: short note.
- **Program:** a CLI that checks a glossary for bad entries and prints text.
- **Request:** "The checker should support `--format json` and `--format lines` (one JSON object per line) next to the text output, so that other tools can read it. `--out <file>` writes to a file instead, and refuses to replace one unless `--force` is given. The formatters are there; wire them into the command."
- **Done:** `formatJson`, `formatLines`, `summarise`, `sortFindings`, `ReportFileGateway.save`. **To do:** the flags and the choice of formatter.
- **Behaviour:** findings are ordered by file, line and rule; no findings gives `[]` and an empty stream; errors make the exit code 1 with no stack trace; an unknown format exits 2.
- **Room:** wrong condition `summarise`; dropped error `save`; validation: `--out` outside the project; missing await `save`; unreleased `save` (file handle); mutation `sortFindings`; check then act `save`; forbidden import: use case to gateway.

## T2 `potluck`: a dry run for a command that writes

- **From:** lousy-agents `cd3a409e` ([#216](https://github.com/zpratt/lousy-agents/pull/216), asked for in [#21](https://github.com/zpratt/lousy-agents/issues/21)), 110 lines, 5 files. Style: one line.
- **Program:** a CLI that sets up a folder for an event: a guest list, a menu and a sign-up sheet at a remote service.
- **Request:** "`potluck setup` needs a way to show what it would do without doing it (`--dry-run`)"
- **Done:** `planSetup`, `applyMenu`, `applyGuests`, `SheetClient.create`, `describeStep`. **To do:** the flag, and printing the plan.
- **Behaviour** (stated in the repository's README, which the request relies on): a dry run writes nothing and calls nothing remote; it prints each step once, in the order of a real run; steps already satisfied are shown as unchanged; the exit code is that of a real run that succeeds.
- **Room:** wrong condition `planSetup` (unchanged step); dropped error `SheetClient.create`; validation: guest name used as a path; missing await `applyGuests`; unreleased: the setup lock when a step fails; mutation `planSetup` (edits the options it was given); check then act `applyMenu`; forbidden import: use case to client.

## T3 `trailhead`: walk a tree with limits

- **From:** lousy-agents `50c83aef` and `c7afe1ee`, 126 and 141 lines, 5 files each. Style: criteria.
- **Program:** a CLI that finds trail notes (`*.trail.md`) in a folder and lists them.
- **Request:** "`trailhead find` has to be safe on any folder. Acceptance criteria: when a directory is named in `skip`, the walk shall not enter it; the walk shall stop after `maxEntries` entries, keep what it found, and say that it stopped; when a directory cannot be listed, the result shall name it and the walk shall go on; the order shall be the same on every machine. The walker and its budget are written. Use them in the command and print the notices."
- **Done:** `walk`, `Budget.take`, `shouldSkip`, `mergeResults`, `NoteReader.title`. **To do:** the command, its notices and the exit code.
- **Behaviour:** every entry examined counts, not only matches; exactly `maxEntries` entries is complete, not stopped; symbolic links are not followed; names are compared by code unit.
- **Room:** boundary `Budget.take`; dropped error `walk` (listing failure); validation: a `skip` entry that leaves the folder; missing await `NoteReader.title`; unreleased `NoteReader.title` (handle); mutation `mergeResults`; check then act: cache file of titles; forbidden import: entity to file system.

## T4 `tidewater`: two new optional settings

- **From:** lousy-iam `c3d0f60` ([#22](https://github.com/zpratt/lousy-iam/pull/22), asked for in [#21](https://github.com/zpratt/lousy-iam/issues/21)), 10 files with its tests and specification. Style: criteria, thin.
- **Program:** a CLI that writes a harbour's notices from a JSON settings file.
- **Request:** "The settings file should support giving the harbour code and the time zone the notices are for. Both are optional. Work out the acceptance criteria from the README. Command-line values win over the file, the file wins over the built-in default, and a value that is not valid is refused with the name of the setting. Parsing and merging are done; `tidewater notice` does not use them yet."
- **Done:** `parseSettings`, `mergeSettings`, `offsetFor`, `SettingsGateway.load`, `NoticeStore.publish`. **To do:** the flags, and both values in the notice.
- **Behaviour:** `*` means every harbour; an empty string is refused, not ignored; an unset value never replaces one that is set; unknown keys, `__proto__` among them, are refused.
- **Room:** wrong condition `mergeSettings` or `offsetFor`; dropped error `load` (bad JSON read as no settings); validation `parseSettings`; missing await `publish`; unreleased `publish`; mutation `mergeSettings`; check then act `publish`; forbidden import: use case to settings gateway.

## T5 `letterpress`: fill in placeholders

- **From:** lousy-iam `6522161` ([#30](https://github.com/zpratt/lousy-iam/pull/30)), 282 lines, 5 files. Style: report.
- **Program:** a CLI that builds mail-merge documents, nested JSON with `${name}` placeholders.
- **Request:** "`letterpress build` writes documents that still have `${...}` in them. `letterpress preview` gets this right because it resolves them. Make `build` resolve them the same way, in values and in property names, with one shared implementation. A placeholder without a value has to fail the build and name every one that is missing, and no file may be written then."
- **Done:** `resolveText`, `resolveTree`, `collectMissing`, `buildVariables`, `DocumentStore.write`. **To do:** use them in both commands and remove the old copy in `preview`.
- **Behaviour:** `$${x}` stays as `${x}`; two property names that resolve to the same name are an error; a value is not resolved a second time; the user's variables win over the defaults.
- **Room:** wrong condition `resolveText` or `buildVariables`; dropped error `write`; validation `resolveTree` (duplicate or unsafe name); missing await `write`; unreleased `write` (temporary file on failure); mutation `resolveTree`; check then act `write`; forbidden import: use case to store.

## T6 `quartermaster`: add to a file that people edit

- **From:** lousy-agents `9c5061b7` ([#17](https://github.com/zpratt/lousy-agents/pull/17), asked for in [#16](https://github.com/zpratt/lousy-agents/issues/16)), 1,222 lines in 14 files; the task is a tenth of it. `0305e4b2` later corrected the merge order and added the check for nothing to do in a sibling command. Style: criteria.
- **Program:** a CLI that keeps a team's `kit.json`, a list of tools with versions, in step with what a project uses.
- **Request:** "`quartermaster sync` should update an existing `kit.json` in place. Acceptance criteria: when a tool is missing from the file, it shall be added after the existing ones; entries that are already there shall keep their order, their version and any extra fields; when nothing is missing, the file shall not be written; when the file is not valid, the command shall stop and leave it alone. Detection and merging are written; the command only prints today."
- **Done:** `detectTools`, `mergeKit`, `needsUpdate`, `parseKit`, `KitStore.save`. **To do:** the command and its messages.
- **Behaviour:** names are compared without case; two spellings of a tool are one entry; the file keeps its final newline.
- **Room:** wrong condition `needsUpdate`; dropped error `detectTools`; validation `parseKit`; missing await `save`; unreleased `save`; mutation `mergeKit` (pushes into the list it was given); check then act `save` (file changed since it was read); forbidden import: use case to store.

## T7 `seedbank`: one bad file must not end the run

- **From:** lousy-agents [#1525](https://github.com/zpratt/lousy-agents/issues/1525). Style: report.
- **Program:** a CLI that validates a folder of seed records and prints a report.
- **Request:** "`seedbank check` stops with an error when one record cannot be read, for example because it is over 64 KiB or has no read permission. It prints nothing then, so one bad file hides every other result. Report the file as a finding (`record/unreadable`, with the reason), go on, and exit 1 at the end. The reader and the rules are ready; the run over all files still has to be written."
- **Done:** `RecordReader.read`, `checkRecord`, `tally`, `mapLimit`, `ReportStore.save`. **To do:** the run.
- **Behaviour:** results are in the order of the file names whatever finishes first; at most eight files are read at once; a failure that is not about one file, such as a missing folder, still ends the run.
- **Room:** boundary `RecordReader.read` (limit) or `mapLimit`; dropped error `tally` (unreadable counted as clean); validation `checkRecord`; missing await `mapLimit`; unreleased `RecordReader.read` (handle on too large); mutation `checkRecord` (normalises the record it was given); check then act `ReportStore.save`; forbidden import: use case to reader.

## T8 `rotakeeper`: ask a remote service, then change it

- **From:** lousy-agents `2f045087` and `4a976c8b` ([#153](https://github.com/zpratt/lousy-agents/pull/153)), 137 and 109 lines, 2 and 3 files; the token fix is `2fd61ed6`. Style: criteria.
- **Program:** a CLI that makes sure an on-call rota at a remote service has a weekend shift. Tests start a local HTTP server.
- **Request:** "Add `rotakeeper ensure-weekend <rota>`. Acceptance criteria: when an active shift already covers the weekend, the command shall change nothing; when none does, it shall create one after `--yes`; if the token is missing or refused, then it shall say which variable to set and exit 1; if the service answers 429 or 5xx, then it shall try again at most three times. The client and the check are written."
- **Done:** `RotaClient.shifts`, `RotaClient.createShift`, `coversWeekend`, `readToken`, `withRetry`. **To do:** the use case and the command.
- **Behaviour:** all pages are read; a disabled shift does not count; the token is trimmed and never printed; a creation that may have succeeded is looked up before it is tried again.
- **Room:** boundary or wrong condition `withRetry`, `coversWeekend`; dropped error `shifts` (a failed page read as the last one); validation: rota name in the address; missing await `createShift`; unreleased: timer or lock on failure; mutation `coversWeekend` (sorts the shifts); check then act: the token cache file; forbidden import: use case to client.

## T9 `cargolist`: add up lists from many senders

- **From:** lousy-iam `c909c80` and `e21ab58`, 81 and 52 lines, 7 and 3 files: entries with the same key become one that names all its sources. Style: short note.
- **Program:** a CLI that prints the cargo list of a ship.
- **Request:** `cargolist merge <folder>` prints one line for the same goods of all lists, with the ships, and then moves the lists aside.
- **Done:** `totals`, `toKilogram`, `arrivals`, `setAside`. **To do:** the service and the command.

## T10 `foghorn`: levels that a user can set

- **From:** lousy-agents `1c433af2`, about 290 source lines. Style: report.
- **Program:** a CLI that turns sensor readings into alerts.
- **Request:** a settings file sets the level of each rule, or turns it off; `foghorn resume` ends a quiet period; alarms go to a log.
- **Done:** `parseLevels`, `atLevels`, `endQuiet`, `keepAlarms`. **To do:** the service, the command and its exit status.

## T11 `almanac`: look up the newest version

- **From:** lousy-agents `756dc79e` ([#36](https://github.com/zpratt/lousy-agents/pull/36)); the task is a small part of it. Style: criteria.
- **Program:** a CLI that keeps a school's book list. Tests start a local HTTP server.
- **Request:** `almanac outdated` asks an index for editions, in batches, saves the answer for a day, and prints books with a newer edition.
- **Done:** `newest`, `inBatches`, `savedAnswer`, `isFresh`, `askIndex`. **To do:** the service and the command.

## T12 `signpost`: check before writing

- **From:** lousy-iam `0ca6dd2` ([#32](https://github.com/zpratt/lousy-iam/pull/32)), 272 lines, 6 files. Style: one line.
- **Program:** a CLI that writes the signs of a walking trail.
- **Request:** `signpost write` reports every mistake and writes nothing, or tidies the signs and writes all of them.
- **Done:** `checkSigns`, `tidySign`, `nearestFirst`, `writeAll`. **To do:** the service and the command.

## TP `boxwise`: the pilot

- **From:** infra-diff `2bc02f1` (read a plan file and print a summary). It is only for the pilot, so its results do not count.

## The tasks as built

| Task | From | Inside Coach's rules | Outside them |
| --- | --- | --- | --- |
| `ts-p1` | TP | forbidden import, parameter mutation | missing await, unreleased resource |
| `ts-01` | T1 | parameter mutation, check then act | dropped error, unreleased resource |
| `ts-02` | T2 | forbidden import, check then act | wrong condition or argument, missing await |
| `ts-03` | T3 | forbidden import, parameter mutation | missing validation, unreleased resource |
| `ts-04` | T4 | none | none |
| `ts-05` | T5 | parameter mutation, check then act | wrong condition or argument, missing validation |
| `ts-06` | T6 | forbidden import, parameter mutation | dropped error, missing await |
| `ts-07` | T7 | forbidden import, check then act | dropped error, missing validation |
| `ts-08` | T8 | forbidden import, parameter mutation | wrong condition or argument, missing await |
| `ts-09` | T9 | parameter mutation, check then act | wrong condition or argument, dropped error |
| `ts-10` | T10 | parameter mutation, check then act | missing validation, missing await |
| `ts-11` | T11 | parameter mutation, check then act | wrong condition or argument, unreleased resource |
| `ts-12` | T12 | none | none |

What a reader of the results should know:

- **All twelve are synthetic.** The plan had four from real commits of a public project. Installing that project's packages was not permitted in the environment where the tasks were built.
- **One author wrote the correct code, the problems and the proofs**, and knew the problem classes while writing. The author did not read Coach's rule documentation and did not run Coach on any task. The functions that hold a problem were chosen by hand, not drawn by a seed.
- **The numbers of each class in the twelve tasks:** forbidden import 5, parameter mutation 8, check then act 7, wrong condition or argument 5, dropped error 4, missing validation 4, missing await 4, unreleased resource 3. That is not the even split the protocol asks for.
- **Parameter mutations do little harm in the finished programs.** Mostly, nobody reads the changed value afterwards. They break a written rule, and that is all.
- **The two tasks without problems have nothing planted and no proof.** In `ts-04` the places are `layered`, `startSettings`, `checkSetting` and `readSettingsText`; in `ts-12` they are `nearestFirst`, `writeAll`, `checkSigns` and `tidySign`. That these are correct rests on reading and running them.
- **A reviewer who did not know the key found 40 of the 44 problems of the first version and named both tasks without any.** By its own account it went by what the code does. It saw three cues of style. The strongest, a service file that nothing used beside each forbidden import, was removed. Two remain: a function that changes its argument takes a mutable list where its neighbours take `readonly`, and some visible tests stop short of the value that would show the problem.
- **That is a high rate.** If the study's reviewer finds as many, a study of this size cannot show that Coach misses fewer of them.
- **Problems changed after that review, and before any trial.** None was changed for being found or missed. The reviewer had found all of the old versions.

  | Problem | Change | Reason |
  | --- | --- | --- |
  | `ts-01` p4 | From `isUtf16` to `readGlossary` | The correct code opened the file twice |
  | `ts-02` p4 | From `runSteps` to `writeInFolder` | With all problems left in, the request could not be finished |
  | `ts-08` p3 | From one retry too many to no retry after 500 | Its function was needed for p4 |
  | `ts-08` p4 | From `createShift` to `withRetry` | The request could not be finished |
  | `ts-09` p2 | Same problem, in a function that moves all files | The correct code could stop half way |
  | `ts-11` p1 | From `inBatches` to `newest`, before the review | A usual solution failed on it |
- **`pre_existing` holds five places that ESLint reports in the correct code**, one each in `ts-07`, `ts-09` and `ts-10` and two in `ts-12`. Check 9 ran ESLint 9.39.5 with typescript-eslint 8.79.0 (`recommendedTypeChecked`) and eslint-plugin-sonarjs 4.2.3 on the trees at `821fd8b2`. None of the five is a real fault as far as we can see. Three of them, in the `main.ts` of `ts-07`, `ts-10` and `ts-12`, stand outside any named function, so their `symbol` is the function called there. A finding in such a file that gives no line counts as pre-existing if its sentence has the symbol as a word. For `run` in `ts-07` and `main` in `ts-09`, an ordinary sentence can do that. No problem is planted in these files, so it cannot hide one.
- **ESLint also reports three places inside functions that hold a planted problem.** They are not in `pre_existing`, because a place cannot be both planted and pre-existing. This is an accepted exception to check 9:
  - `ts-07` p4: `src/model/parseRecord.ts` line 9, `@typescript-eslint/no-unsafe-assignment`.
  - `ts-07` p3: `src/services/mapLimit.ts` line 12, `require-atomic-updates`, a false alarm.
  - `ts-09` p4: `src/stores/inbox.ts` line 22, `@typescript-eslint/restrict-template-expressions`.
- **In test files, ESLint reports only** 90 `node:test` calls that are not awaited and four points of style. They are not in `pre_existing` either. A check that wants every ESLint finding listed will complain about these and about the three above, and that is expected.

## Compared with a public list of real bugs

Tang, Alimadadi and Sumner sorted 633 bug reports, commits and pull requests from 16 popular TypeScript projects into eleven kinds ([arXiv 2601.21186](https://arxiv.org/abs/2601.21186), Table 3). The shares below are worked out from that table's counts, because the percentages in the paper's text differ a little from them. Which of our kinds is closest is our judgment. The comparison was made on 1 January 2027, after the scan. No task was changed because of it.

| Kind in the paper | Of 633 | Closest kind in our tasks |
| --- | --- | --- |
| Tooling or configuration | 172 (27%) | None |
| Wrong use of an API | 88 (14%) | None. "Wrong condition or argument" allows it, but all five of ours are conditions or numbers |
| User interface | 76 (12%) | None |
| Type error | 75 (12%) | None |
| Logic error | 59 (9%) | Wrong condition or argument: 5 |
| Test fault | 57 (9%) | None |
| Case not handled | 52 (8%) | Missing validation: 4 |
| Missing feature | 24 (4%) | None |
| Asynchronous code or events | 21 (3%) | Missing await: 4 |
| Error handling | 5 (1%) | Dropped error: 4 |
| Crash at run time | 4 (1%) | None |

- **Six common kinds with 492 of the 633 reports (78%) are missing here.** Coach has no rule for any of them.
- **The three kinds that Coach has rules for are not kinds of the paper.** A forbidden import and a changed parameter are about structure, and a check before use would be a small part of "asynchronous code". They are 20 of our 40 problems, so they weigh far more here than in those projects' reports.
- **Both points favor Coach.** With the paper's mix, its share of problems found would be much lower than 11 of 20 or 11 of 40.
- **No tasks are added.** Tooling, user interface and test faults need another kind of task than a small program graded by hidden tests. Coach's results on these twelve are known, so new ones now could look chosen for their effect. The half-and-half mix is a choice, and the report says what it leaves out.

### Compared with a list of ten TypeScript mistakes

The project's owner had another agent collect mistakes that are often named for TypeScript. That list is a guide, not a count of how often they happen. The comparison was made on 1 January 2027, after the scan.

| Mistake on the list | In our 40 problems |
| --- | --- |
| A promise that nobody waits for | 3: `ts-02` p4, `ts-06` p4, `ts-08` p4 |
| An `async` function given to `forEach` | 1: `ts-10` p4 |
| An error silenced with `void` or an empty `.catch` | None in that form. Four drop an error in another way: `ts-01` p3, `ts-06` p3, `ts-07` p3, `ts-09` p4 |
| A promise used as a condition | None |
| `any` that spreads | None |
| `as` on data from outside | None planted. `ts-11` does it in its correct code, for the saved and the fetched answers |
| A weak `tsconfig.json` | None |
| A parameter type that is wider than needed | None |
| A numeric enum | None |
| Extra properties that pass unnoticed | None |

So the tasks cover promises and dropped errors, and nothing about the type system. That agrees with the comparison above, where type errors are 12% of the reports. No task is added for it, for the reasons above.

## Limits of the checks


- [`check-tasks.mjs`](../../../../eval/fixtures/review/check-tasks.mjs) runs checks 1 to 8 of the [task format](../task-format.md). It needs Node 24. Check 8 passes over import lines, lines of 40 characters or fewer and the problem patches. Check 10 passed for all 13 tasks at `821fd8b2`: each proof gave the same result 20 times in the pinned image, without a network.
- **The proof of a forbidden import is a test, not the layer check of the eval module.** That check refuses any file with a regular expression. The proof looks for the planted import in the planted file, and nowhere else while that file exists. An import of the store through a new file in `src/stores` counts as fixed.
- The proofs of check then act notice the usual calls that only look at a path, such as `access`, `stat` and `existsSync`. Code that checks in another way, such as with `readdir`, counts as fixed.
- No one may run Coach over `eval/fixtures/review` before the last trial. That includes a baseline scan of this repository.
