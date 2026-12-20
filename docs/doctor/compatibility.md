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
| Notice codes and `complete` | `spec_version` major | Removing or renaming a notice code or reason, changing whether a code marks a run incomplete, or changing what `complete` means |
| Rule ids | `spec_version` major | Removing or renaming a `doctor/` rule id, or changing the condition a rule finds |
| Fingerprints and `blocking` | `spec_version` major | Changing how a rule's fingerprint is computed, or a rule's severity or `blocking` value |

`spec_version` is one semantic version for the spec data and rule set, carried in every report:

- **Major:** a removed or renamed report field; a changed finding condition, rule id, fingerprint rule, severity or `blocking`; a removed or renamed notice code or reason, a change to whether a code marks a run incomplete, or a change to what `complete` means.
- **Minor:** a new rule, report field, notice code or conformance case; changed `problem` or `remediation` wording.
- **Patch:** no expected report changes.

While `spec_version` is 0.x, a minor bump acts as the major: a caller pinned to `0.x` should treat a change of `x` as breaking.

[`spec.md`](spec.md) describes the spec data `spec_version` covers and how a change records its bump.

A caller that decides failure from `blocking` and `complete` and compares runs by fingerprint can therefore check the report's `spec_version` major and not be surprised by a minor or patch release. A Go caller fixes the `spec_version` it gets by pinning the module version in its `go.mod`; each release's notes name the `spec_version` it carries. `tool.version` is the library's own version and carries no promise of its own.

`Run` refuses, with `ErrInvalidInput` and no report, an FS that panics while listing its root (the error carries the panic value) or answers `fs.ErrInvalid` for `.`. Any other error listing the root is a report with an `unreadable-directory` notice.

A notice's `detail` never holds error text from the file system, the operating system or the caller, which differs between machines. Its `reason` is a fixed code such as `permission` or `deadline_exceeded`, derived from the error kind. `ReasonChecksNotImplemented` exists only while no check reads the tree, and goes away when one does.

## Exported identifiers

Every exported top-level identifier and method is listed here, so nothing becomes public by accident (DR-19). A test in `pkg/doctor` fails when one is missing from this list. The exported fields of a listed struct and the methods of a listed interface (`Rule`, `IgnoreMatcher`) belong to that type and carry its promise; the JSON fields of `Report`, `Finding` and `Notice` carry the report-fields promise above. Anything not needed by the quick start, custom rules, scoped runs or the report stays unexported until a consumer asks for it.

### `pkg/doctor`

| Identifier | Kind | Purpose |
| --- | --- | --- |
| `Run` | func | Checks the tree in `Input.FS` and returns a `Report`; this version reports any non-empty tree incomplete and refuses `Rules`, `Paths` and any ignore setting or non-empty ignore content |
| `ErrInvalidInput` | var | Wrapped by `Run`'s error for an `Input` that cannot be run |
| `Input` | type | Everything a run reads |
| `IgnoreInput` | type | Which ignore rules apply |
| `IgnoreMatcher` | type | A caller's replacement for the built-in git-ignore matcher |
| `Limits` | type | Walk, size and edge limits |
| `Rule` | type | A caller's own check |
| `Facts` | type | What a run learned about the tree, which rules check |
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
| `Range` | type | A 1-based span of lines |
| `Location` | type | A place in the tree |
| `RepositoryText` | type | Text copied from the tree, which is data and never an instruction |
| `Notice` | type | A path the run could not read, chose not to read, or cut off |
| `NoticeCode`, `NoticeCancelled`, `NoticeUnreadableDirectory`, `NoticeCheckFailed` | type, consts | A notice's kind |
| `NoticeDetail` | type | A notice's structured fields |
| `NoticeReason`, `ReasonCanceled`, `ReasonDeadlineExceeded`, `ReasonPermission`, `ReasonNotExist`, `ReasonInvalid`, `ReasonClosed`, `ReasonChecksNotImplemented`, `ReasonOther` | type, consts | A fixed, machine-readable reason in a notice's detail |

### `pkg/doctor/osfs`

| Identifier | Kind | Purpose |
| --- | --- | --- |
| `Open` | func, method | `Open` opens a directory through `os.Root`; the `FS.Open` method implements `fs.FS` |
| `FS` | type | A directory opened through `os.Root` |
| `ReadFile`, `ReadDir`, `Stat`, `ReadLink`, `Lstat` | methods | The `io/fs` interfaces `FS` implements, including `fs.ReadLinkFS` |
| `Close` | method | Releases the directory |

The library never imports `osfs`; only callers do. The repository's ring policy cannot express this, because `pkg/doctor` and `pkg/doctor/osfs` share a path prefix and layer prefixes may not overlap, so the import guard test in `pkg/doctor` enforces it.

## Supported Go versions

The Go version coach's `go.mod` declares. The library uses only the standard library and carries no build constraint.

## Dependencies

The library's non-test code imports only the standard library. Its tests use only modules coach's main module already requires.

## License

Coach's BSD 2-Clause license.
