# `pkg/doctor` compatibility policy (draft)

**Status:** draft for review. This policy covers `github.com/lousy-agents/coach/pkg/doctor` and its opt-in adapter `github.com/lousy-agents/coach/pkg/doctor/osfs`. The maintainer approves the final text before the first release that includes the package.

## Pre-1.0

The package is pre-1.0 until the maintainer declares otherwise. Until then, any release may change anything below, and each such change is named in that release's notes. The package lives in coach's main module today and moves to a module of its own, with its own version tags, before 1.0.

## What the policy covers

Five surfaces carry a stability promise once the package reaches 1.0, and this draft states the promise each will carry.

| Surface | Stable across | What counts as a breaking change |
| --- | --- | --- |
| Go API | The package's major version (semantic import versioning) | Removing or renaming an exported identifier, changing a signature, or changing documented behavior of `Run` |
| Report fields | `spec_version` major | Removing or renaming a JSON field, or changing its meaning |
| Notice codes and `complete` | `spec_version` major | Removing or renaming a notice code or reason, or a field name `detail.fields` uses (a new one is minor), changing whether a code marks a run incomplete, or changing what `complete` means |
| Rule ids | `spec_version` major | Removing or renaming a `doctor/` rule id, or changing the condition a `doctor/` rule finds; a custom rule's id and condition belong to its author |
| Fingerprints and `blocking` | `spec_version` major | Changing how the library computes a finding's `fingerprint` or `id`, for every finding, custom ones included, since callers baseline by fingerprint; or a `doctor/` rule's severity or `blocking` value. Fingerprints leave `rule_version` out on purpose, so a wording-only change keeps baselines; a rule whose condition changes and should reset baselines changes its id |

`spec_version` is one semantic version for the spec data and rule set, carried in every report:

- **Major:** a removed or renamed report field; a changed finding condition, rule id, severity or `blocking` of a `doctor/` rule; a changed fingerprint or `id` rule, for any finding; a removed or renamed notice code or reason, or a removed or renamed field name that `detail.fields` uses, a change to whether a code marks a run incomplete, or a change to what `complete` means.
- **Minor:** a new rule, report field, notice code or conformance case; changed `problem` or `remediation` wording; a changed limit default in `spec/limits.json`, which can cut a run that was complete or complete one that was cut, so while `spec_version` is 0.x it is breaking like any minor bump.
- **Patch:** no expected report changes.

While `spec_version` is 0.x, a minor bump acts as the major: a caller pinned to `0.x` should treat a change of `x` as breaking.

[`spec.md`](spec.md) describes the spec data `spec_version` covers and how a change records its bump.

A caller that decides failure from `blocking` and `complete` and compares runs by fingerprint can therefore check the report's `spec_version` major and not be surprised by a minor or patch release. A Go caller fixes the `spec_version` it gets by pinning the module version in its `go.mod`; each release's notes name the `spec_version` it carries. `tool.version` is the library's own version and carries no promise of its own.

`Run` refuses, with `ErrInvalidInput` and no report, an FS that panics while listing its root or answers `fs.ErrInvalid` for `.`. The error's text is one of a fixed set of reasons, such as `doctor: invalid input: FS panicked`, and never holds the panic value, an FS error's text or a path; any other error `Run` returns is the context's own `ctx.Err()` (consensus panel Q18b). Any other error listing the root is a report with an `unreadable-directory` notice.

A notice's `detail` never holds error text from the file system, the operating system or the caller, which differs between machines, nor a symbolic link's text, which can name a host path. Its `reason` is a fixed code such as `permission` or `deadline_exceeded`, derived from the error kind. `ReasonChecksNotImplemented` exists only until `check-failed` is given only where a check applies and could not decide (#1427), and goes away then.

`Input.ListFiles` is promised surface like any other field: with it set, `facts.files` lists every admitted file; without it, the field is left out of the JSON, which means "not requested", while `facts.agent_files`, `facts.file_count` and `facts.apply_to` are always present.

`Run` also refuses, the same way, an FS that panics while the walk lists a directory below the root or reads a link: the panic is a bug in the caller's FS, and a report built around it could read as all clear.

`Run` refuses, the same way, custom rules it cannot run: a nil rule, an id that is not two or more `/`-separated segments of ASCII letters, digits, `.`, `_` and `-`, each starting with a letter or digit, within 128 bytes, an id whose first segment is `doctor` in any case, two rules with one id, and a rule that panics in `ID`, stopping at the first rule in index order it cannot run, each with a reason that names the rule by its 0-based index in `Input.Rules`, such as `doctor: invalid input: Input.Rules[3]: its id is in the doctor namespace`; [`spec.md`](spec.md) ("Custom rules") lists the forms, which are not promised as API. It also ends a run with the constant reason `doctor: invalid input: FS panicked` when the FS panics in a rule's read while that rule's `Check` runs; a panic in a read still running after `Check` returns gives that error to the read alone. A rule's `Check` that returns an error or panics, a finding that breaks the custom-finding contract in [`spec.md`](spec.md) ("Custom rules"), and findings past `max_findings_per_rule` are not refused: the run reports each with a notice naming the rule and is incomplete. A custom finding's `problem` and `remediation` are the rule's own words, which the library cleans of invalid UTF-8 and cuts to 4,096 bytes; its `subject` and `evidence` are cut and cleaned as repository data. A rule that leaves reads running after `Check` returns can make calls into the caller's FS that finish after `Run` has returned; `Run` never waits for them. The `FileReader` a rule is given never hands it host data: its errors hold only constant text, so a finding that quotes one holds none either.

Library code never reads host data that an FS can carry: a file's host path (an `*os.File`'s `Name`, the `Path` of a `*fs.PathError`, an error's text), its owner (`FileInfo.Sys`) or its time in the machine's zone (`FileInfo.ModTime`). The guarantee rests on behaviour, not on reading the code: an acceptance spec runs `Run` over `os.DirFS` and `fstest.MapFS` through an FS that puts a canary string into every error's text, every `*fs.PathError`'s `Path`, every wrapped error, every `FileInfo`'s `Sys` and `ModTime` zone, link texts of every kind and a panic value, and checks that neither the report's JSON nor `Run`'s error holds it; every tree of the differential spec runs through that FS too; a reflect spec fails on any field below `Report` of interface, func or chan kind, of `time.Time` or of an `io/fs` type; and `Run` returns only error reasons from a fixed set, which name a custom rule only by its index in `Input.Rules` (consensus panel Q18b). The import guard in `pkg/doctor` is a lint that catches common mistakes by name, not a guarantee, in every library file outside `osfs`: it refuses `.Sys`, `.ModTime`, `.Error` and `.Unwrap` on any value; `errors.As`, `errors.AsType` and `fs.PathError`; `fs.FormatFileInfo` and `fs.FormatDirEntry`; `encoding/json`'s `Marshal`, `MarshalIndent` and `NewEncoder`; a dot import of `errors`, `io/fs` or `encoding/json`; and any type assertion or type switch case outside `io` and the interfaces of `io/fs`. Outside the spec decoders, whose files start with `spec_` and read only the spec data compiled into the binary, it also refuses a `fmt` function that formats a value into a string or an error (`Sprint`, `Sprintf`, `Sprintln`, `Errorf`, `Append`, `Appendf`, `Appendln`) unless every argument is a constant or a library sentinel. Library code passes FS errors only to `errors.Is`. `osfs` closes the gap at its own boundary: every error an `osfs.FS`, or a file it opened, returns is a `*fs.PathError` that names the path as the caller gave it, relative to the directory, and keeps only its kind for `errors.Is` (`fs.ErrNotExist`, `fs.ErrPermission`, `fs.ErrExist`, `fs.ErrInvalid`, `fs.ErrClosed`, and `io.EOF` from a read), so even printed in full it never holds the directory's host path. A `FileInfo` it, a file it opened or a listed entry hands out has a nil `Sys` and a zero `ModTime`, so it holds no owner and no local time, and `ReadLink` returns `/` for link text that names the host path. `os.DirFS` gives no such promise.

Two promises about the Go API's shape:

- `Rule` and `FileReader` never gain methods. A new ability arrives as a new `RuleInput` field, which a keyed literal survives, or as an optional interface the library looks for, as it looks for `FileLocal`, so a rule, a hand-written fake reader and `fstest.MapFS` keep compiling.
- `Notice`, like `Finding` and `Report`, is a type `==` cannot compare: `detail.fields` is a slice, which keeps room for the type to grow (consensus panel round 16, Q1). It could be compared before spec 0.7.0, so code that used `==` on a `Notice` stops compiling there. Compare notices with `reflect.DeepEqual`, `slices.ContainsFunc` or go-cmp, and do not use one as a map key.

## Exported identifiers

Every exported top-level identifier and method is listed here, so nothing becomes public by accident (DR-19). A test in `pkg/doctor` fails when one is missing from this list. The exported fields of a listed struct and the methods of a listed interface (`Rule`, `FileReader`, `FileLocal`, `IgnoreMatcher`) belong to that type and carry its promise; the JSON fields of `Report`, `Finding` and `Notice` carry the report-fields promise above. Anything not needed by the quick start, custom rules, scoped runs or the report stays unexported until a consumer asks for it.

### `pkg/doctor`

| Identifier | Kind | Purpose |
| --- | --- | --- |
| `Run` | func | Walks the tree in `Input.FS`, leaving out what git-ignore rules ignore, and returns a `Report`; this version follows the Claude @imports of Claude Code's memory files and the `AGENTS.md` files it reads by default, runs the import and presence rules, reads each agent file for the text and frontmatter rules and each instruction file for broken references, runs the caller's custom rules after the built-in ones, reports a tree holding an agent file the import checks do not read incomplete, and refuses custom rules it cannot run, `Paths` and ignore settings that contradict each other |
| `ErrInvalidInput` | var | Wrapped by `Run`'s error for an `Input` that cannot be run |
| `Input` | type | Everything a run reads |
| `IgnoreInput` | type | Which ignore rules apply: the tree's own `.gitignore` files by default, exclude content the caller passes (nil is not given; any other slice, an empty one included, is), a caller's matcher, or none |
| `IgnoreMatcher` | type | A caller's replacement for the built-in git-ignore matcher; it must be pure (DR-3), is asked about paths through links too, and is told a link is not a folder. `doctor/broken-reference` also asks it about paths that need not exist, and nothing in the call says whether one does: the path a missing link or frontmatter target names, without its fragment, query or line number, with `isDir` false and then true, and each folder above it. When that path runs through a link to a folder, it asks about the real path and the folders above it too. A yes to any question excuses the reference, and a yes for a folder excuses everything below it. The test for a folder whose whole content is ignored (`logs/*`) uses only the built-in rules, so a link to a missing `logs` is excused only if the matcher says yes to `logs` itself, with either `isDir`, or to a folder above it. A matcher that panics ends the run with `ErrInvalidInput`. Answer from the path's text and the patterns, not from the disk, do not fail on a missing path, and keep the call cheap: a path n folders deep takes up to n+2 questions for each folder its reference is looked for from, which `max_references` counts |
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

The library reads link text literally, as `fs.ReadLinkFS` returns it: `/` is the only separator and only a leading `/` is absolute (consensus panel Q17). On Windows, `osfs.ReadLink` turns a relative text's `\` into `/` and text with a volume or a root into `/`; on every other platform it changes only text that names the host path, to `/`. `os.DirFS` and `os.Root.FS` return Windows link text raw, so on Windows a link they show whose text holds `\` or a drive letter reports `invalid` and the run is incomplete, while text that uses only `/` resolves as on any other platform; use `osfs` there.

A name in a link or an `@` import can be one that Windows programs cannot normally create: one that holds `\`, `<`, `>`, `:`, `"`, `|`, `?`, `*` or a control byte, or ends in a dot or a space. On Windows `osfs` answers `fs.ErrNotExist` for a path with such a name, without asking the system, so `docs\a.md` or `docs/gone.png?raw=true` in a link gives the same `doctor/broken-reference` finding there as on Linux. An import does too: `@docs\a.md` gives the blocking `doctor/malformed-claude-import` on Windows as on Linux, not the non-blocking `doctor/unread-claude-import`. A folder or an instruction file that was given such a name all the same, through a `\\?\` path, gets a notice when the walk meets it, and the run is incomplete. `os.DirFS` and `os.Root.FS` answer in other ways. Through them, a link with a reserved character gives no finding, an `unreadable-file` notice and an incomplete run on Windows; one whose name ends in a dot or a space, such as `docs/a.md.`, finds `docs/a.md`, because Windows drops the ending, and gives nothing at all. Use `osfs` there. Go's `os.Root` refuses a name Windows reserves for a device, such as `CON`, so through `osfs` too a link to `docs/aux` gives an `unreadable-file` notice and an incomplete run. The specs of this run on every platform over a file system that answers as Go's Windows code does; no test runs on Windows itself yet.

The import rules start from Claude Code's memory files and from an `AGENTS.md` only where Claude Code's default precedence reads it, decided at the root and in the `AGENTS.md`'s own folder by the files the walk admitted and the paths its notices name, a git-ignored `CLAUDE.local.md` included, and only under that exact spelling, as bytes (DR-5): `AGENTS.MD` and `agents.md` are not. A caller whose Claude Code setting is `claude-md-and-agents-md` cannot say so yet. Commands, subagents, skills, output styles and settings files are not import roots, unlike the TypeScript doctor, which parses edges in every file a harness owns, so in a Claude-heavy repository they keep `check-failed` and the run reports incomplete. A Windows drive path, `@C:/...`, is absolute on every OS.

`doctor/broken-reference` reads a line nested deeper than 32 lists and quotes as code, so a link there is skipped: it gives no finding and no notice, and the run stays complete.

The library never imports `osfs`; only callers do. The repository's ring policy cannot express this, because `pkg/doctor` and `pkg/doctor/osfs` share a path prefix and layer prefixes may not overlap, so the import guard test in `pkg/doctor` enforces it.

## Supported Go versions

The Go version coach's `go.mod` declares. The library uses only the standard library and carries no build constraint.

## Dependencies

The library's non-test code imports only the standard library. Its tests use only modules coach's main module already requires.

## License

Coach's BSD 2-Clause license.
