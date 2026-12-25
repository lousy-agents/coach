# `pkg/doctor` compatibility policy

This page says what you can rely on when you use `github.com/lousy-agents/coach/pkg/doctor` and its adapter `github.com/lousy-agents/coach/pkg/doctor/osfs`, and what a new version may change.

No release of coach includes this package yet. The newest one that `go get` finds does not have it.

## Before 1.0

The package is pre-1.0 until the maintainer declares otherwise. On this page, 1.0 means version 1.0 of the Go module that holds the package, and not of `spec_version`. Until then, any release may change anything on this page, and that release's notes name each change. The promises below take effect at 1.0. They are written down now so that you can judge them, and so that changes before 1.0 are made with them in mind.

The package is part of coach's main Go module today. Before 1.0 it moves to a module of its own, with its own version tags, which changes the module that your `go.mod` names. The import path in your code is meant to stay the same.

## Due to change before the first release

Doctor is meant to read instruction files as the coding agents themselves do. In these places it does not yet. Each one is due to change before the first release that includes this package, and `spec_version` goes up with it. So nothing on this page promises what doctor does here today.

| Behavior | Today | What will change |
| --- | --- | --- |
| Imports in list items and sentences | A missing file is reported only when the path starts with `./` or `../` | It is reported, and blocks, wherever the import stands, when its path ends in a file extension or starts with `./` or `../` ([#1422](https://github.com/lousy-agents/coach/issues/1422)) |
| Imports after four spaces or a tab | Read like an import in the middle of a line | Read by Markdown's rules: an import when the line continues a list item or a paragraph, and none in an indented code block ([#1460](https://github.com/lousy-agents/coach/issues/1460)) |
| Imports in HTML comments | Read like any other import | Not read ([#1460](https://github.com/lousy-agents/coach/issues/1460)) |
| Imports in other HTML | Read like any other import, for example in a `<details>` or `<pre>` block, so a missing file there can block | Not read ([#1460](https://github.com/lousy-agents/coach/issues/1460)) |
| Imports with a `#section` | `@./docs/a.md#setup` is read as a file of that whole name, so an import that works gets a blocking finding | The `#section` is left out, as Claude Code does ([#1422](https://github.com/lousy-agents/coach/issues/1422)) |
| Imports with a comma or full stop after them | `@docs/a.md,` loads nothing in Claude Code, and is reported only when the path starts with `./` or `../` | It is reported, and blocks, wherever it is clearly a path ([#1422](https://github.com/lousy-agents/coach/issues/1422)) |
| Imports of a file outside the repository | A finding that does not block, and the report can be complete | The report is incomplete, because doctor cannot read the file ([#1462](https://github.com/lousy-agents/coach/issues/1462)) |
| An `AGENTS.md` with nothing else for Claude Code | Its imports are not checked, and the report is incomplete | Checked wherever Claude Code reads the file ([#1462](https://github.com/lousy-agents/coach/issues/1462)) |
| Files that git ignores | Not read, with an `ignored-agent-file` notice | Files that an agent loads by name, such as `CLAUDE.local.md`, are read and checked. Git's rules still decide everything else ([#1462](https://github.com/lousy-agents/coach/issues/1462)) |
| An instruction file that is a link out of the repository | Not read, and the report can still be complete | The report is incomplete ([#1462](https://github.com/lousy-agents/coach/issues/1462)) |
| `claudeMdExcludes` | Not applied | Applied when the repository's own `.claude/settings.json` sets it ([#1462](https://github.com/lousy-agents/coach/issues/1462)) |
| Imports past the fourth level | A finding that does not block | The finding blocks ([#1422](https://github.com/lousy-agents/coach/issues/1422)) |
| Frontmatter | One strict reader for every file, which leaves a report incomplete over some valid YAML | Read as each agent reads it, with a finding where agents would disagree ([#1463](https://github.com/lousy-agents/coach/issues/1463)) |

## Two version numbers

- **The module's version** is what your `go.mod` pins. It covers the Go API.
- **`spec_version`**, a field of every report, covers what a report says: its fields, the rules, and how findings are identified.

Each version of the module writes reports of one `spec_version`, and its release notes name it. So a program that calls the library picks both when it picks the module version. A program that only reads reports should look at `spec_version`.

`tool.version` in a report is for people who look into a problem. Do not make decisions on it.

## What stays stable

| What | Stable across | What counts as a breaking change |
| --- | --- | --- |
| Go API | The module's major version | Removing or renaming an exported identifier, changing a signature, or changing the documented behavior of `Run` |
| Report fields | `spec_version` major | Removing or renaming a JSON field, or changing its type or meaning |
| Notice codes, reasons and `complete` | `spec_version` major | Removing or renaming a code, a reason or a name that `detail.fields` uses, changing whether a code makes a run incomplete, or changing what `complete` means |
| Rule ids | `spec_version` major | Removing or renaming a `doctor/` rule, or changing what one finds |
| Fingerprints and ids of findings | `spec_version` major | Changing how `fingerprint` or `id` is computed, for any finding, a custom rule's included |
| `severity` and `blocking` | `spec_version` major | Changing either for a `doctor/` rule |
| The report's JSON Schema | One `spec_version` | Refusing a report with that `spec_version`, or any other edit to a schema that was released |

`rule_version`, on every finding, goes up when that rule's condition changes. For a `doctor/` rule that is a breaking change, so `spec_version` changes with it. A custom rule's id, `rule_version`, severity and condition belong to whoever wrote the rule.

## Rules and schemas for your version

Each rule has [a page of its own](rules/). These pages describe the newest rules on `main`. A report's `spec_version` names the rules it was made with; for those, open the page at that release's tag. The release notes say which `spec_version` a release has.

Each `spec_version` has a JSON Schema of its own, in `pkg/doctor/schemas/<spec_version>/report.schema.json`. Validate a report with the schema for its own `spec_version`; an older schema refuses newer reports by design. A schema refuses fields and values that it does not know, and names the one `spec_version` that it accepts. A schema is never edited after a release that includes it.

## When `spec_version` changes

- **Major:** any breaking change in the table above, other than one to the Go API.
- **Minor:** a new rule, report field, notice code, reason or conformance case; new wording of `problem` or `remediation`; or a new default for a limit, which can cut a run short that was complete before, or the other way round.
- **Patch:** a change after which every report stays the same apart from `spec_version` itself, such as a newer date in a rule's source.

While `spec_version` starts with `0.`, a minor change can break you like a major one. Treat `0.8` and `0.9` as you would treat 8 and 9.

[`spec.md`](spec.md#versioning) says how a change to the rules records its version.

## How to write code that keeps working

- **Decide with data.** Fail on findings where `blocking` is true, and check `complete` before you say that all is well. Both keep their meaning within a `spec_version` major.
- **Compare runs by `fingerprint`.** It stays the same when a finding moves to another line or its wording changes. `id` holds the line, so it changes when the finding moves.
- **Do not parse `problem` or `remediation`.** Show them to a person or an agent. Their words may change in a minor version.
- **Expect new values.** A minor version can add a rule, a notice code or a reason, so give a `switch` over them a default. `incomplete` on each notice tells you what an unknown code means for the run.
- **Name the fields** when you build an `Input`, a `Limits`, a `RuleInput` or a `Finding`. A minor version can add fields.
- **Compare notices with `reflect.DeepEqual`** or go-cmp. `==` does not compile for `Notice`, `Finding` or `Report`, and none of them can be a map key.

A `Rule` or a `FileReader` that you write keeps compiling: neither interface gains a method. A new ability arrives as a new field of `RuleInput`, or as an optional interface such as `FileLocal`.

## What `Run` promises

- **Errors.** `Run` returns an error in two cases. An input it cannot run gives `ErrInvalidInput` and no report. Examples are a missing file system, a file system or a matcher that panics, settings that contradict each other, and a custom rule that it cannot run. A context that ends gives the context's own error, together with the report built so far. Everything about the repository itself is in the report. Test for `ErrInvalidInput` with `errors.Is`: the text after `invalid input:` is not part of the promise.
- **No text from your machine.** No error of `Run`, and nothing in a report, holds a path outside the repository that the library learned from the file system, an owner, a local time, or the text of an operating system error. The exception is what a custom rule writes into its findings. `problem`, `remediation`, `subject` and `evidence` are the rule's, and the library cannot promise what they hold.
- **The same input gives the same report.** The report depends only on `Input`, byte for byte. This needs your `FS`, `Matcher` and rules to answer the same way each time.

[`spec.md`](spec.md) says exactly which inputs `Run` refuses, and [what the tests check about host data](spec.md#host-data).

## What has no promise

- What the unexported parts do, and every package below `pkg/doctor` other than `osfs`.
- How long a run takes, and how much memory it needs. Budgets come with the latency checks ([#1376](https://github.com/lousy-agents/coach/issues/1376)).
- `ReasonChecksNotImplemented`. It marks files that no rule reads yet, and goes away before the first release that includes this package ([#1427](https://github.com/lousy-agents/coach/issues/1427)).
- `Input.Paths` and `FileLocal`. `Run` refuses `Input.Paths` today, and asks no rule whether it is file-local.
- Windows. The code compiles for it, and the handling of its file names is tested against a simulation, but no test has run on Windows ([#1396](https://github.com/lousy-agents/coach/issues/1396)).

## Supported Go versions

The version that coach's `go.mod` declares, and later ones. The library has no build constraints.

## Dependencies

The library imports only the standard library today. Before the first release, its frontmatter reader will also import `go.yaml.in/yaml/v4`, which coach's main module already requires, and nothing else in the library will ([#1463](https://github.com/lousy-agents/coach/issues/1463)). The library's tests use only modules that coach's main module already requires.

## License

Coach's BSD 2-Clause license.

## Exported identifiers

This is the whole Go API that the policy covers. A test fails when an exported identifier is missing here, so nothing becomes public by accident. A struct's exported fields and an interface's methods belong to their type and carry its promise, and the JSON fields below `Report` carry the promise for report fields. What the quick start, custom rules, scoped runs and the report do not need stays unexported until someone asks for it.

### `pkg/doctor`

| Identifier | Kind | Purpose |
| --- | --- | --- |
| `Run` | func | Walks the tree in `Input.FS`, leaving out what git-ignore rules ignore, and returns a `Report`; this version follows the Claude @imports of Claude Code's memory files and the `AGENTS.md` files it reads by default, runs the import and presence rules, reads each agent file for the text and frontmatter rules and each instruction file for broken references, runs the caller's custom rules after the built-in ones, reports a tree holding an agent file the import checks do not read incomplete, and refuses custom rules it cannot run, `Paths` and ignore settings that contradict each other |
| `ErrInvalidInput` | var | Wrapped by `Run`'s error for an `Input` that cannot be run |
| `Input` | type | Everything a run reads |
| `IgnoreInput` | type | Which ignore rules apply: the tree's own `.gitignore` files by default, exclude content the caller passes (nil is not given; any other slice, an empty one included, is), a caller's matcher, or none |
| `IgnoreMatcher` | type | A caller's replacement for the built-in git-ignore matcher; it must be pure, so that equal questions get equal answers, is asked about paths through links too, and is told a link is not a folder. `doctor/broken-reference` also asks it about paths that need not exist, and nothing in the call says whether one does: the path a missing link or frontmatter target names, without its fragment, query or line number, with `isDir` false and then true, and each folder above it. When that path runs through a link to a folder, it asks about the real path and the folders above it too. A yes to any question excuses the reference, and a yes for a folder excuses everything below it. The test for a folder whose whole content is ignored (`logs/*`) uses only the built-in rules, so a link to a missing `logs` is excused only if the matcher says yes to `logs` itself, with either `isDir`, or to a folder above it. A matcher that panics ends the run with `ErrInvalidInput`. Answer from the path's text and the patterns, not from the disk, do not fail on a missing path, and keep the call cheap: a path n folders deep takes up to n+2 questions for each folder its reference is looked for from, which `max_references` counts |
| `Limits` | type | Walk, size and edge limits, including `MaxLinkCopies` (`max_link_copies`), the cap on copies through links, `MaxApplyToBytes` (`max_apply_to_bytes`), the cap on `facts.apply_to`, `MaxRelatedLocations` (`max_related_locations`), the cap on a finding's `related_locations`, and `MaxFindingsPerRule` (`max_findings_per_rule`), the cap on one custom rule's findings, and on those of `doctor/broken-reference`, and `MaxReferences` (`max_references`), the cap on that rule's reference lookups, one for each folder a reference is looked for from |
| `Rule` | type | A caller's own check: a namespaced id outside `doctor/` and a `Check` that returns findings under the custom-finding contract |
| `RuleInput` | type | What a custom rule is given: the run's facts, its own copy, and `Reader`, a `FileReader` of the admitted files; fields may be added |
| `FileReader` | type | Reads files by repo-relative path; the one `Run` gives a rule reads only admitted files, at most `max_file_bytes` each, with constant-text errors that keep their `io/fs` kind; it never gains a method |
| `FileLocal` | type | The optional method that lets a custom rule run in a scoped run; this version runs none |
| `ReadFile`, `Error`, `Is` | methods | Of the values `Run` hands a custom rule: the `FileReader`'s `ReadFile`, and `Error` and `Is` of the errors it returns, whose text is constant and which match the `io/fs` kind they stand for |
| `Facts` | type | What a run learned about the tree, which rules check |
| `Edge` | type | One Claude @import the run followed: where it is, its target as repository data, how many hops below an import root, and what it leads to |
| `EdgeStatus`, `EdgeOK`, `EdgeMissingTarget`, `EdgeNotRegular`, `EdgeTooLarge`, `EdgeUnreadable`, `EdgeHome`, `EdgeAbsolute`, `EdgePathTraversal`, `EdgeSymlinkOutside`, `EdgeTooDeep` | type, consts | What an import's target is |
| `ApplyToFact` | type | One agent path's `applyTo` frontmatter values, copied as repository data, cut to documented lengths and bounded across the run by `Limits.MaxApplyToBytes` |
| `Report` | type | The result of a run |
| `Tool` | type | The library's name and version, in a report |
| `IncompleteCause` | type | The notices of one code that made a run incomplete |
| `ScopeMode`, `ScopeFull` | type, const | Whether a run covered the whole tree |
| `Scope` | type | What a run covered |
| `Inputs` | type | What a run applied |
| `Finding` | type | One thing to fix, in one place |
| `Severity`, `SeverityCritical`, `SeverityHigh`, `SeverityMedium`, `SeverityLow`, `SeverityInfo` | type, consts | A finding's severity |
| `Confidence`, `ConfidenceHigh`, `ConfidenceMedium`, `ConfidenceLow` | type, consts | How sure a rule is |
| `Basis`, `BasisDeterministic`, `BasisHeuristic` | type, consts | How a rule reached its finding |
| `Range` | type | A 1-based span of lines, with 1-based byte columns when it places text within them |
| `Location` | type | A place in the tree |
| `RepositoryText` | type | Text copied from the tree, which is data and never an instruction |
| `Notice` | type | A path the run could not read, chose not to read, or cut off |
| `NoticeCode`, `NoticeCancelled`, `NoticeUnreadableDirectory`, `NoticeUnreadableFile`, `NoticeSymlinkOutsideRoot`, `NoticeSymlinkUnresolved`, `NoticeSymlinkDangling`, `NoticeSymlinkCycle`, `NoticeSpecialFile`, `NoticeNameNotUTF8`, `NoticeIgnoredAgentFile`, `NoticeIgnoreFileNotApplied`, `NoticeLimitReached`, `NoticeCheckFailed`, `NoticeInvalidUTF8`, `NoticeFrontmatterUnparsed` | type, consts | A notice's kind |
| `NoticeDetail` | type | A notice's structured fields |
| `NoticeReason`, `ReasonCanceled`, `ReasonDeadlineExceeded`, `ReasonPermission`, `ReasonNotExist`, `ReasonInvalid`, `ReasonClosed`, `ReasonChecksNotImplemented`, `ReasonRuleError`, `ReasonRulePanicked`, `ReasonInvalidFinding`, `ReasonOther`, `ReasonNoLinkFacts`, `ReasonLoop`, `ReasonAbsolute`, `ReasonAboveRoot`, `ReasonNotRegular`, `ReasonNamedPipe`, `ReasonSocket`, `ReasonDevice`, `ReasonIrregular`, `ReasonNonUTF8Name`, `ReasonSymlink`, `ReasonTooLong`, `ReasonNotAMapping`, `ReasonIndentation`, `ReasonDuplicateKey`, `ReasonUnsupportedKey`, `ReasonDocumentMarker`, `ReasonAnchor`, `ReasonAlias`, `ReasonTag`, `ReasonNotAString`, `ReasonMultilineValue`, `ReasonInvalidScalar`, `ReasonControlCharacter` | type, consts | A fixed, machine-readable reason in a notice's detail |

### `pkg/doctor/osfs`

| Identifier | Kind | Purpose |
| --- | --- | --- |
| `Open` | func, method | `Open` opens a directory through `os.Root`; the `FS.Open` method implements `fs.FS` |
| `FS` | type | A directory opened through `os.Root` |
| `ReadFile`, `ReadDir`, `Stat`, `ReadLink`, `Lstat` | methods | The `io/fs` interfaces `FS` implements, including `fs.ReadLinkFS` |
| `Close` | method | Releases the directory |
| `Read` | method | Of the files `FS.Open` returns, which hide the `*os.File` and its host path; they also have `Stat`, `Close` and `ReadDir` |
| `ModTime`, `Sys`, `Info` | methods | Of the `fs.FileInfo` and `fs.DirEntry` values `FS` and its files hand out: `ModTime` returns the zero time and `Sys` returns nil, so they hold no local time and no owner, and an entry's `Info` returns such a `FileInfo` |
