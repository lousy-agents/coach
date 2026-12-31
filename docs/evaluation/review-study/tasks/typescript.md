# TypeScript task specifications

Eight tasks, best first. [`catalog.md`](catalog.md) says where the shapes come from.

**Common to all.** Node's standard library only, strict TypeScript, offline, tests under ten seconds. Three layers: `src/entities` (types and pure rules) ← `src/use-cases` (and the interfaces they need) ← `src/gateways` (files, HTTP). `src/commands` wires them. `entities` and `use-cases` never import a gateway. The tree has 200 to 400 source lines before the change. "Done" is the uncommitted work in progress; "to do" is what the request asks the agent to finish.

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

## T8 `lighthouse-keeper`: ask a remote service, then change it

- **From:** lousy-agents `2f045087` and `4a976c8b` ([#153](https://github.com/zpratt/lousy-agents/pull/153)), 137 and 109 lines, 2 and 3 files; the token fix is `2fd61ed6`. Style: criteria.
- **Program:** a CLI that makes sure an on-call rota at a remote service has a weekend shift. Tests start a local HTTP server.
- **Request:** "Add `keeper ensure-weekend <rota>`. Acceptance criteria: when an active shift already covers the weekend, the command shall change nothing; when none does, it shall create one after `--yes`; if the token is missing or refused, then it shall say which variable to set and exit 1; if the service answers 429 or 5xx, then it shall try again at most three times. The client and the check are written."
- **Done:** `RotaClient.shifts`, `RotaClient.createShift`, `coversWeekend`, `readToken`, `withRetry`. **To do:** the use case and the command.
- **Behaviour:** all pages are read; a disabled shift does not count; the token is trimmed and never printed; a creation that may have succeeded is looked up before it is tried again.
- **Room:** boundary or wrong condition `withRetry`, `coversWeekend`; dropped error `shifts` (a failed page read as the last one); validation: rota name in the address; missing await `createShift`; unreleased: timer or lock on failure; mutation `coversWeekend` (sorts the shifts); check then act: the token cache file; forbidden import: use case to client.
