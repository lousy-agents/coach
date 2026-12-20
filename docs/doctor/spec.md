# `pkg/doctor` spec data

**Status:** Phase 1, Tasks 2 and 4 (lousy-agents/coach#1365, #1367). The data is embedded in the library and decoded once per process, at first use.

`pkg/doctor/spec/` holds the data that decides what doctor checks: where agent files live, which harness a file belongs to, which directories the walk skips, the default limits, and the built-in rules. It is ported from the TypeScript doctor in zpratt/lousy-agents (`packages/core` and `packages/doctor`), with the changes listed under [Differences from the TypeScript doctor](#differences-from-the-typescript-doctor).

The library embeds every file under `spec/` with `//go:embed all:spec`, so a name that starts with `.` or `_` is kept (AC-8.8). It decodes only the files listed below and ignores anything else there, so a stray file in a local build (an editor's swap file, `.DS_Store`) cannot break `Run`; a test in `pkg/doctor` fails on any such file instead, and on a missing one.

Decoding is strict (AC-8.1): a field the Go type does not have, a key given twice in one object, a key outside lower-case ASCII `[a-z0-9_]` (which `encoding/json` would fold onto a field, so `ſeverity` would set `severity`), data after the top-level value, or a missing file each fail decoding, and the error names the file and the field. A test decodes the embedded files, so a release cannot ship spec data that fails; `Run` panics if it ever did.

## Files

| File | Holds |
| --- | --- |
| `version.json` | `spec_version`, the one semantic version of the spec data and rule set. Every report carries it. |
| `harnesses.json` | Each harness's name and `primary_indicators`: the paths that show a file belongs to it. An indicator ending in `/` names a directory. A path two or more harnesses claim belongs to `shared`. |
| `catalog.json` | The location catalog (`locations`) and the file names that are instructions in any directory (`nested_instruction_files`). |
| `skips.json` | Directories the walk does not enter: `directory_names` at any depth, and `parent_child_directories`, skipped only below a parent of that name. |
| `limits.json` | `defaults` for each `Limits` field a caller leaves zero, and `max_import_hops`, the depth at which Claude Code stops expanding imports. |
| `check-methods.json` | The check methods the built-in rules use, each with what it finds. It lists exactly the methods some rule uses (AC-8.4). |
| `criteria.json` | The built-in rules. |

The record of each released `spec_version` and the digest of its files is `pkg/doctor/spec-digests.json`. It sits outside `spec/`, so it is neither embedded nor part of the digest.

## Catalog matching

These rules follow the TypeScript doctor (`packages/core/src/lib/agentic-location-matchers.ts`) except where [Differences from the TypeScript doctor](#differences-from-the-typescript-doctor) says otherwise.

Every comparison is on a repo-relative path as reports spell it (DR-4):

- `/` is the only separator. `\` is an ordinary character in a name, never a separator, so `docs\CLAUDE.md` is one file name at the root.
- Matching is case-sensitive and compares bytes, with no Unicode normalization (DR-5). `AGENTS.MD` and `agents.md` match only because `nested_instruction_files` lists each spelling.
- A location's `path` has no leading or trailing `/`, no empty, `.` or `..` segment, and no `\`. Decoding refuses any other path.

### Which location a file belongs to

`match` takes one of two values:

- `exact`: the path equals the location's `path`.
- `directory-prefix`: the path equals the location's `path`, or starts with `path` followed by `/`, at any depth. With `file_suffix`, only a name that ends with the suffix belongs, so `.github/instructions/a.instructions.md` belongs to `instruction-copilot-scoped` and `.github/instructions/a.md` belongs to no location.

When more than one location matches, the most specific wins: an `exact` location before any `directory-prefix` one, then the longer `path`. The winner gives the file its `primary_construct` and `secondary_constructs`.

### Which files are instructions

A location with an `instruction_format` loads instructions:

- An `exact` location loads the file at its `path`.
- A `directory-prefix` location loads files whose name ends with its `file_suffix`, which defaults to `.md`, so `.claude/rules/notes.txt` is not a rule. Without `include_subdirectories` it loads only the files directly in the directory; with `include_subdirectories: true` it loads them at every depth below it. `file_suffix` and `include_subdirectories` have no meaning on an `exact` location, and decoding refuses them there.

Outside the catalog's own locations, three more kinds of file are instructions:

- A `.md` file below a subdirectory's own `.claude/rules/` (such as `packages/a/.claude/rules/team.md`, not the root's `.claude/rules/`) is a `claude-md` instruction.
- `CLAUDE.md` or `CLAUDE.local.md` in any directory is a `claude-md` instruction, also inside a skill, command, hook or agent directory, because Claude Code loads it on demand from any directory it reads in.
- Any other name in `nested_instruction_files` (`AGENTS.md`, `AGENTS.MD`, `agents.md`, `AGENTS.override.md`) is an instruction of its listed format in a subdirectory, unless the location the file belongs to is `exact`, or is a `directory-prefix` location with no `file_suffix`. In those it stays that location's construct: `.github/agents/AGENTS.md` is a Copilot agent and `.claude/skills/x/AGENTS.md` is part of a skill. Inside `.github/instructions/`, whose location takes only `*.instructions.md`, it is still an instruction.

Any of these three that a catalog location already loads stays with that location, so `.github/agents/CLAUDE.md` stays a Copilot agent.

### Which harness a file belongs to

A file's harness is decided in this order, the order the TypeScript doctor uses:

1. A Claude memory file belongs to `claude`, whatever indicators claim it. That is a `claude-md` instruction that "Which files are instructions" adds outside the catalog's own locations: a `.md` file below a subdirectory's own `.claude/rules/`, or a `CLAUDE.md` or `CLAUDE.local.md` that no instruction location loads. So `.github/skills/x/CLAUDE.md` belongs to `claude`, as do `.agents/skills/x/CLAUDE.local.md` and `packages/a/.claude/rules/team.md`, while `.github/agents/CLAUDE.md`, which the Copilot agent location loads, does not take this step.
2. Otherwise a harness claims a path that equals one of its `primary_indicators`, or, for an indicator ending in `/`, starts with it. A path two or more harnesses claim belongs to `shared`. A directory indicator of a location with a `file_suffix` (`.github/instructions/`) does not claim a name in `nested_instruction_files`, since that harness does not load it.
3. When no indicator claims a path, a file in a subdirectory whose name is in `nested_instruction_files` belongs to each harness that lists that name as an indicator (`AGENTS.md` to `shared`, `AGENTS.override.md` to `codex`), or to `shared` when two do. The harness comes from the file's name, not its `instruction_format`.
4. A file that steps 2 and 3 gave a harness belongs to no harness after all when it sits below a `directory-prefix` location with a `file_suffix`, lacks that suffix, belongs to no other location, and is not a name in `nested_instruction_files`: the harness that owns the directory does not load it. So `.github/instructions/README.md` belongs to no harness, while `.github/instructions/a.instructions.md` belongs to `copilot` and `.github/instructions/AGENTS.md` to `shared`.

A file none of these steps gives a harness belongs to no harness.

### When a harness is in use

A harness is in use in a tree when at least one file the walk keeps belongs to it. A file that belongs to `shared` or to no harness puts no harness in use, so a shared path alone (`AGENTS.md`, `.agents/skills/`) never puts Copilot or Codex in use, and a stray file such as `.github/instructions/README.md` puts nothing in use. A rule with an `applies_to_harness` other than `all` runs only when that harness is in use.

## Walk

`Run` walks the tree in `Input.FS` from its root, depth first, listing each directory in byte order of its entry names, whatever order the FS gives them. It never asks the FS about a path outside the tree, and it reads no file's content.

The notice codes below, which ones mark a run incomplete, `facts.agent_files`, `facts.file_count`, `Input.ListFiles` and the reasons on `symlink-outside-root` were decided by the consensus panel in round 4 (2026-12-20), on one principle: a notice marks the run incomplete only when it can leave a path some check applies to (an agent file) undecided, and each code has one fixed `incomplete` value, so a case that is not a real gap gets a code of its own.

- **Paths.** Every path in a report is repo-relative and `/`-separated, with no `./` prefix, and holds exactly the bytes the FS named, with no Unicode normalization (DR-4, DR-5). Lists of paths are in UTF-8 byte order of the whole path, which is not the order a depth-first walk meets them (`a-c` sorts before `a/b`) and not UTF-16 order (U+FF41 sorts before U+1F600).
- **Facts.** `facts.agent_files` lists the admitted agent files and `facts.file_count` counts every admitted file, links to files included. `facts.files`, every admitted file, is present only when the caller sets `Input.ListFiles`, because the list of a large repository costs an agent reading the report many tokens; when present, it is `[]` if nothing was admitted, its length equals `file_count`, and it holds every entry of `agent_files`. An absent `files` means "not requested".
- **Skips.** A directory named in `directory_names` is not entered at any depth, and a `child` of `parent_child_directories` is not entered only when the directory that holds it inside the tree is named `parent`. The root has no name here, so a scan rooted in a directory named `tests` walks its `fixtures` child (DR-6). Skip-listed directories are exempt from DR-8's rule that every path not read gets a notice: skipping them is the spec's published decision, the same for every tree, and a notice for every `node_modules` or `.git` would bury the notices that matter. A link whose name is skip-listed is skipped the same way, by its name and before it is resolved, whatever it leads to, so a `node_modules` link costs nothing and gets no notice. The skips apply to names as a harness sees them, so files copied through a link to a directory (below) are left out under a `child` whose `parent` is the link's own name, and kept under one whose real parent was skipped but whose path through the link is not.
- **Names.** A name that is not valid UTF-8 is never admitted, as a file, a directory or a link, and its bytes never appear in a report: `fs.FS` cannot open such a path, and a JSON string cannot hold it (consensus panel, Q14, 2026-12-20). Where no check applies, the names in one directory get one `name-not-utf8` notice with their number in `detail.count`, which does not mark the run incomplete. A directory or a link with such a name, which the walk cannot follow and which may lead to a folder (review round 2, R2-M4), or such a name at an agent file's path, such as `.claude/rules/<0xFF>.md`, gets `unreadable-directory` with reason `non_utf8_name` on the directory that lists it, which does. Each such name still counts toward `max_entries`. A listing that names one entry twice, or names an entry that is not one path segment, gets `unreadable-directory` with reason `invalid`, and neither copy of a repeated name is admitted, so the result never depends on the order the FS lists them. The walk, the copies through links and the search that decides whether a copy follows a link all go on with the entries such a listing kept, so a link inside a copy is followed to an agent file in such a folder as it is to one in any other (review round 6, R6-M2).
- **Special files.** A named pipe, socket, device or other irregular file, or a link to one, is never opened: no harness loads one, and opening a pipe can block. At an agent file's path, such as a pipe named `CLAUDE.md`, it gets `unreadable-file` with reason `not_regular`; anywhere else, `special-file` with its kind, from the mode bits only.
- **`max_entries`** counts every entry the walk examines, directories and links included, in walk order, each directory, followed link and file a copy through a link reaches, and each entry the walk examines to decide whether a link it meets inside a copy is followed (review round 2, R2-M1). A folder the walk did not list at its own path has its entries counted once, all together, when a copy or that search first examines it and before any of its links is read, so a search stops at the cut without reading the rest (review round 3, R3-M3). When the next one would pass the limit, the walk stops, with one `limit-reached` notice at the directory whose listing it cut, or at the link whose copy it cut. A tree with exactly `max_entries` entries is walked whole.
- **`max_depth`** counts directories below the root, which is depth 0, along the path a harness sees, so a link to a directory adds one. A directory at depth `max_depth` is listed, and each subdirectory of it the walk would enter gets its own `limit-reached` notice instead. A directory left out this way is copied where a link shows it within `max_depth`.
- **`max_link_copies`** (default 5,000) counts each directory, followed link and file a copy through a link reaches, in the same byte order as `max_entries` counts them, and copies still also count against `max_entries`. A link to a folder of F files reached at L paths counts L×F, so the limit keeps a small tree full of links from costing what a large repository does (consensus panel Q16, 2026-12-20). Each link a copy records as a cycle counts against it too, though not against `max_entries`, so a folder full of links back to itself, reached at many paths, costs no more than the limit (consensus panel Q18). When the next copy would pass it, the copies stop, with one `limit-reached` notice at the link being copied and `detail.limit` `max_link_copies`. The walk at real paths has finished by then, so every real file is still admitted; only paths through links are dropped. Hooks and other callers on a tight budget may lower `max_link_copies` and `max_entries`; a caller that needs every path through its links may raise it.
- **`max_file_bytes` and `max_edges`** are applied by the checks that read files and follow imports, which come later in Phase 1.

### Symbolic links

When the FS implements `fs.ReadLinkFS`, the walk resolves each link it meets the way the kernel does: one segment at a time from the directory that holds the link, looking at each segment without following it and replacing a link found along the way by its text before the next segment. So `sub/..` leaves the directory `sub` leads to, not the one `sub` sits in, and the walk never asks even an FS that follows links anywhere, such as `os.DirFS`, about a path outside the tree. It looks at each path, and reads each link's text, at most once in a run.

Link text is read literally, as `fs.ReadLinkFS` returns it and as the kernel on Linux and macOS reads it (DR-4, AC-5.2, consensus panel Q17): `/` is the only separator and only text that starts with `/` is absolute, so `\` and `:` are name characters and `docs\shared.md` names the file of that name. `osfs` turns Windows link text into this form: on Windows it turns a relative text's `\` into `/`, and text with a volume or a root, such as `C:\x`, `C:x`, `\x` or `\\server\share`, into `/`, which reads as absolute. `os.DirFS` and `os.Root.FS` return Windows link text raw, so on Windows a link through them whose text holds `\` or a drive letter reports `invalid`, which fails closed, while text that uses only `/` resolves as on any other platform; use `osfs` there. `osfs` also returns `/` for any link text that names the host path, so no host path leaves it. A segment that is not valid UTF-8 ends the resolution with `symlink-unresolved` and reason `non_utf8_name` before any cache or FS is asked, so the answer never depends on the order links are met in or on the FS (consensus panel Q14, review round 2, R2-M6). One resolution reads at most 4096 bytes of link text, the first link's included, as Linux's `PATH_MAX` bounds a path, so text padded with `d/../` cannot make it cost more, and the part of a link's own text before its last `/` is read once per folder that holds such links, so many links sharing that padding cost no more than their last segments (review round 3, R3-M4). A resolution that goes down more than 256 directories below the root stops there with `too_long`, whatever `max_depth` is, so no path a link's resolution asks an FS about is longer than that and an FS that walks every path from its root, such as `os.Root`, costs no more for a deep target. A caller that sets `max_depth` above 256 still gets `too_long` for a link whose target lies more than 256 directories down, though the walk lists folders that deep at their own paths. `max_depth` does not apply to a link's target, which a harness loads wherever it lies: it counts along the path a harness sees, as above (review rounds 3 and 4, R3-H2, R4-M1).

- A target that rises above the root, or is absolute, is outside the tree, even when it would come back in: the library never knows the root's own place on the host. The walk never reads it and emits `symlink-outside-root` with reason `above_root` or `absolute`, which does not mark the run incomplete, because Claude Code documents shared files linked from outside a project as supported. An absolute link breaks on every other clone, so the reason tells an agent to make it relative.
- A target inside the tree is admitted at the link's path, where a harness would load it. A link to a directory admits the directory's files below the link's path as well, so `.claude/skills -> ../.agents/skills` lists each skill under both paths. The walk lists each real directory once, and after the walk copies what it found there to each link's path, never listing it again, so its work grows with the tree and the copies, not with the paths through the links (DR-20). A directory the walk did not list at its own path, because a skip or `max_depth` left it out, is listed when a copy first reaches it, and what the walk would have reported in it is reported at the first of each entry's paths in byte order (review round 6, R6-L1).
- Inside a copy, a link to a folder is followed, by copying again, when a folder reachable below its target is loud (consensus panel Q15 and Q18, 2026-12-20). Reachable means through subfolders and links, skipped names aside and links to the root left out, ignoring `max_depth` and the folders the copy is already inside. Loud means it holds an agent file at the path a copy would give it, or an entry a copy would report as leaving a check undecided there, such as a dangling link or a pipe where an agent file would be, a name that is not UTF-8 where one could be, or a folder that cannot be listed (review round 2, R2-H3); the copy then reports it as a link the walk met itself would. What leaves a check undecided wherever its folder is, such as a link whose text cannot be read, counts only in a folder the walk never listed at its own path, because the walk already reported it there (review round 3, R3-M1). So `packages/a/.claude -> ../../.claude` with `.claude/rules -> ../shared-rules` admits `packages/a/.claude/rules/x.md`, and `docs -> lib` with `lib/x -> ../vendor/x` admits `docs/x/AGENTS.md`; chains are followed all the way down. Each folder and agent context, a short form of the path that decides the agent-file test the same way for every name below it, is worked out once per run, so the work grows with the tree whatever the paths links make through it (review round 6, R6-H1); that work counts against `max_entries`, and a search that runs out of entries counts as loud. A copy may therefore follow a link that leads to no agent file. It then adds only non-agent files, `symlink-cycle` notices, or a `limit-reached` cut that marks the run incomplete; it never omits an agent file. For example, a linked package whose `n/.claude -> .` leads a context-changing path back into a folder the copy is already inside can give a `max_depth` cut where a copy that knew its chain would stop at the cycle: the result fails closed, and no agent file is missed. A link that is not loud is not followed and gets no notice, whatever `max_depth` is: a `max_depth` cut alone does not make a link worth following. The run checks for cancellation between steps of its work as well as between FS calls (DR-13).
- Copies are made, and counted against `max_link_copies` and `max_entries`, in byte order of their paths, whatever order an FS lists folders in (DR-3): each folder, followed link and file a copy reaches counts. A link inside a copy is decided when the copy reaches it, so the entries its search examines count in that same order, and a cut never drops an entry that fits before it (review round 3, R3-M2). When either count passes its limit the copies stop, with one `limit-reached` notice at the link whose copy was cut. Each real agent file is opened once, however many paths links give it, and the result is reused at every path.
- What leaves a check undecided only at a path a copy gives it, such as a pipe or a dangling link that becomes `.claude/rules/x.md` through a `.claude` link, is reported there too. Among the copies, each real entry gets at most one such notice, and at most one `max_depth` cut, at the first of its paths in byte order, however many links reach it; the walk's own notice at the entry's real path, where it met one, is separate.
- A link to a directory that holds it, or to the root, or, inside a copy, to a directory the copy is already inside, gets `symlink-cycle` and is not entered, so the run stays complete: a harness that follows it loops, and what it would load there it also loads by a shorter path. Inside a copy, a link to a folder above the one the copy is inside is a new path, which a skip may have kept from the walk, so it is copied, and the link that comes back down is the cycle (review round 2, R2-L2). Each such link gets one notice, at the first of its paths in byte order, reported once the walk and the copies have met every path they reach.
- A link whose target is missing (`not_exist`, also when a file is used as a directory) or that loops (`loop`, more than 40 links, as Linux allows) gets `symlink-unresolved`, which marks the run incomplete, when it sits at an agent file's path, at or above a catalog location's path or a harness's directory indicator, such as a dangling `.claude` or `.codex`, or at a subdirectory's own `.claude`, its `.claude/rules` or a folder below that, where nested rules load (review round 2, R2-M2, R2-M3): a harness would load nothing there and no check reports it yet. Anywhere else it gets `symlink-dangling`, which does not, because no check applies there.
- Any other failure gets `symlink-unresolved` wherever the link is: `invalid` (an empty link text, or an `Lstat` that returned neither a value nor an error), `too_long` (more than 4096 bytes of link text, or a target more than 256 directories below the root), the reason the FS gave reading a link, or `no_link_facts` when the FS does not implement `fs.ReadLinkFS`. A tree with no link is complete over such an FS.

An FS that panics while the walk lists a directory or reads a link ends the run with `ErrInvalidInput` and no report: the panic is a bug in the caller's FS, and a report built around it could read as all clear. `Run`'s errors hold only constant reasons, never the panic value, an FS error's text or a path, and no report holds host data an FS handed out; behaviour specs with a canary FS and a reflect spec over `Report`'s types check this, and the library's import guard is a lint for common mistakes, not the guarantee (see [compatibility.md](compatibility.md), consensus panel Q18b).

### Agent files and completeness

An agent file is one a built-in check applies to: a catalog location claims it, it is an instruction outside the catalog's own locations, or a harness's indicator claims it and it is not a file a suffix-restricted directory holds without loading (see [Catalog matching](#catalog-matching)). No check in this version reads one, so the run opens each agent file the walk admitted and gives it `check-failed` with reason `checks_not_implemented`, or `unreadable-file` when it cannot be opened. A tree with no agent file, nothing unreadable, no unresolved link and no limit reached is complete. An empty list of findings never reads as all clear for a file no check read (DR-8).

### Notices

Each code marks the run incomplete or not, fixed per code. `complete` is false exactly when some notice marks the run incomplete, and `incomplete_causes` counts those notices per code, sorted by code.

| Code | Incomplete | Path | `detail` |
| --- | --- | --- | --- |
| `unreadable-directory` | yes | The directory | `reason`: `permission`, `not_exist`, `invalid`, `closed` or `other`; `invalid` also when its listing held a name that is not one path segment, a name twice or a nil entry; `non_utf8_name` when it lists a directory or a link, or a name at an agent file's path, that is not UTF-8 |
| `unreadable-file` | yes | The agent file | `reason`, as above, or `not_regular` |
| `symlink-outside-root` | no | The link | `reason`: `above_root` or `absolute` |
| `symlink-unresolved` | yes | The link | `reason`: `no_link_facts`, `not_exist`, `loop`, `invalid`, `too_long`, `non_utf8_name`, or a file error's reason |
| `symlink-dangling` | no | The link | `reason`: `not_exist` or `loop` |
| `symlink-cycle` | no | The link | none |
| `special-file` | no | The file or link | `reason`: `named_pipe`, `socket`, `device` or `irregular` |
| `name-not-utf8` | no | The directory | `count`: how many names in it are not UTF-8 |
| `limit-reached` | yes | The directory where the limit cut, the subdirectory `max_depth` left out, or the link whose copy it cut | `limit` (`max_entries`, `max_link_copies` or `max_depth`) and `value` |
| `check-failed` | yes | The file the check could not decide | `reason`: `checks_not_implemented` |
| `cancelled` | yes | `.` | `reason`: `canceled`, `deadline_exceeded` or `other` |

Notices appear in the order the run met them: the walk's, then the copies', then each `symlink-cycle` in path order, then the agent files' in path order, then `cancelled`. `detail` never holds an error's text or a link's text, either of which can name a host path.

## Rules

Each entry of `criteria.json` is one built-in rule:

| Field | Meaning |
| --- | --- |
| `id` | `doctor/<kebab-case name>` (DR-12). Unique. |
| `rule_version` | 1 or more; bumped when the rule's condition changes. |
| `applies_to_harness` | A harness name, or `all`. The rule runs only when that harness is in use in the tree (see "When a harness is in use"). For an `inventory.fileExists` rule it is the same harness as `check_args.harness`. |
| `severity` | `critical`, `high`, `medium`, `low` or `info`. |
| `blocking` | Required. Whether a caller that fails on findings should fail on this rule's findings (AC-2.9). Each finding of the rule carries it. |
| `description` | What the rule finds, for the rule reference. |
| `check_method` | One of `check-methods.json`. |
| `check_args` | The method's arguments, decoded strictly for that method. `inventory.edgePresent` takes `from_harness`, `edge_type` and `malformed_reasons`, all required: it counts every malformed edge of that type from a file of `from_harness`, wherever the edge points, as the TypeScript doctor does. |
| `source` | `url`, the https vendor documentation the rule depends on, and `checked`, the `YYYY-MM-DD` date of the vendor documentation content the rule was last confirmed against (DR-18, AC-8.9): the day the live page was read, or a stored copy's date when only a copy could be read. A re-check against the same old copy leaves `checked` as it was. |

In Phase 1 every presence rule (`inventory.fileExists`) has `blocking: false`, because vendors change which files their harnesses read, and a test fails on a presence rule that blocks (AC-8.9).

### How each source was read

The rule reference entries (AC-8.3, Task 11) carry this in their "Source and date checked" prose.

| Rule | Page | `checked` | How it was read |
| --- | --- | --- | --- |
| `doctor/malformed-claude-import`, `doctor/unread-claude-import`, `doctor/external-claude-import`, `doctor/missing-claude-md` | Claude Code memory page | 2026-12-20 | Live page, read 2026-12-20 |
| `doctor/missing-copilot-instructions` | GitHub custom-instructions support table | 2026-10-12 | Stored copy dated 2026-10-12, read 2026-12-20; docs.github.com could not be reached from the environment that read it |
| `doctor/missing-agents-md` | Codex AGENTS.md guide (`learn.chatgpt.com`, where `developers.openai.com/codex/guides/agents-md` redirects) | 2026-12-20 | Live page, read 2026-12-20 |

GitHub's agent-skills pages list `.claude/skills/` as a folder Copilot also reads skills from. It stays a Claude indicator: an indicator is evidence that a harness is in use, and a `.claude/` folder is Claude Code's own.

## Versioning

`spec_version` in `version.json` is `MAJOR.MINOR.PATCH`, with no pre-release or build suffix. Bump it in the same change as the spec files (AC-8.5):

- **Major:** a removed or renamed report field; a changed finding condition, rule id, fingerprint rule, severity or `blocking`.
- **Minor:** a new rule, field, notice code or conformance case; changed `problem` or `remediation` text.
- **Patch:** no expected report changes, such as a corrected `description` or a newer `checked` date.

A rule that starts running, where reports had a notice that no check reads the tree, is a new rule: minor. The digest covers only `spec/`, so a change to a rule's condition made in Go code needs its own bump and conformance cases; the digest test cannot see it.

While `spec_version` is 0.x, a minor bump acts as the major, as the [compatibility policy](compatibility.md) says.

To record a bump, append an entry to `pkg/doctor/spec-digests.json` with the new `spec_version` and the digest the test prints. The digest is SHA-256 over every file under `spec/` in path order, each contributing its path and length before its bytes, so a renamed file changes it too. A test in `pkg/doctor`, which CI runs, fails when (AC-8.6):

- the spec files differ from the digest recorded for the current `spec_version`, which is what a change without a bump looks like;
- the current `spec_version` has no entry, or is not the newest entry;
- the entries are not in increasing `spec_version` order.

Entries are append-only once they reach the base branch. `mise run doctor-spec-history`, which CI's `verify` job runs on every pull request, merge-queue run and push to `main`, fetches `spec-digests.json` at the base commit (the pull request's base, the merge queue's base, or `main` before the push) into a throwaway repository, and fails when the change edits or drops any entry recorded there. Run locally, it compares with the tip of `main` and leaves your clone's history and refs as they were. An entry that only the pull request adds is not released yet, so a later commit in the same pull request may still change its digest.

## Differences from the TypeScript doctor

- Rule ids carry the `doctor/` namespace.
- Phase 1 ports only the rules its slice runs: `inventory.edgePresent`, `inventory.externalImport` and the `inventory.fileExists` presence rules. Intent, archetype and edge-direction rules come in Phase 2.
- `inventory.edgePresent` has no `to_harness`. The TypeScript criteria set it, but its evaluator never read it, so a broken import counts whatever the target. `edge_type` and `malformed_reasons` are required and `malformed_reasons` may not be empty, where TypeScript read an absent list as every reason and an empty one as none.
- The presence rules and indicators follow the vendors' current documentation (see each rule's `source`): `doctor/missing-claude-md` also passes on `CLAUDE.local.md`, `.claude/CLAUDE.md`, `.claude/rules/` and `AGENTS.md`; Crush's indicators are its four configuration file names (`.crushrc`, `crushrc`, `.crush.json`, `crush.json`), not its `.crush/` data directory; `SOUL.md` is no longer a Hermes indicator; `.agents/skills/` is a Copilot indicator as well as a Codex one, so a file there belongs to `shared`.
- `missing-crush-config` and `missing-hermes-config` are not ported. Both vendors document their project files as optional (Crush runs with no configuration; Hermes falls back to `AGENTS.md`, `CLAUDE.md` and `.cursorrules`), and once the indicators matched those docs the rules could not fire: each harness is in use only through the very files the rule asked for. The `crush` and `hermes` harness entries stay, so their files belong to them rather than to `shared`.
- Absolute and `~/` `@` imports are always external and never read (D-5).
- Findings are per edge (AC-2.1), where the TypeScript `inventory.edgePresent` gave one finding per harness.
- The TypeScript walk's caps on directories listed (10,000) and unique imported files (64), and its budget for `@` mentions in prose, are not ported; `limits.json` holds the limits a caller can set.
- The `hard-link` reason is gone from `doctor/unread-claude-import`, because Phase 1 does not detect hard links (OQ-9).
- Presence rules are non-blocking (DR-18). Their severities are the TypeScript doctor's, for the maintainer to review (OQ-24), except one decided on 2026-12-20:
  - `doctor/missing-copilot-instructions` is `medium`, not `critical`: a partial gap for one harness. GitHub's support table shows the cloud agent, code review and Copilot CLI also read path-specific `.github/instructions/**/*.instructions.md` files and `AGENTS.md`, `CLAUDE.md` or `GEMINI.md`; only Copilot Chat on GitHub.com reads the repository-wide file alone. It ranks below `doctor/missing-claude-md` and `doctor/missing-agents-md`, which are `high` because they mean a harness has no instructions at all. As `critical` it outranked the one blocking rule, and an agent fixing it first would likely copy `AGENTS.md` into a second file.
- The catalog drops the lint-only fields `lintTarget` and `hookPlatform`; lint is out of scope.
- The parent-and-child skip (`tests/fixtures`) never uses the root directory's own name, so a scan rooted in a directory named `tests` does not skip its `fixtures` child (DR-6).
- `classification`, `category` and `capability` are not ported. `blocking` replaces the defect and advisory split for failing, and the report contract has no category.
