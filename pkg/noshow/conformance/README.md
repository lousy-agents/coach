# `pkg/noshow` conformance suite

The cases in `testdata/cases/` are the contract for what `noshow.Run` reports. Each case is a small tree and the exact report the library must return for it. The runner in this folder is test code: it runs under `mise run test` (CI's `verify` job) and is not part of the library's API.

## Case layout

Each case is a folder named with lower-case letters, digits and hyphens. It holds only these entries:

| Entry | Required | What it is |
| --- | --- | --- |
| `case.json` | yes | What the case shows and how to run it (below) |
| `expected.json` | yes, to pass | The exact report, byte for byte |
| `repo/` | unless `empty_tree`, or `files` declares the whole tree | The tree, which is the scan root |
| `outside/` | only with `outside_root` | Files beside the scan root, for links that lead out of it |

Anything else in a case folder, such as a proposed report left beside `expected.json`, makes the case fail.

`case.json` is decoded strictly, so an unknown field fails the case. It must be valid UTF-8, and a `\u` escape that is half of a surrogate pair fails the case too, because `encoding/json` would quietly turn either into U+FFFD. `content_base64` is the only way to declare content that is not UTF-8, and `path_base64` the only way to declare such a name.

| Field | Meaning |
| --- | --- |
| `description` | What the case shows, for the reviewer. Required. |
| `min_spec_version` | The oldest `spec_version` the case applies to, as `MAJOR.MINOR.PATCH`. Required. A library that reports an older version fails the case, because here the cases and the library change in the same commit. |
| `requires` | Capabilities the platform must provide: `"symlinks"`, which a case lists exactly when it declares links, `"non_utf8_names"`, which it lists exactly when it declares a name that is not UTF-8, and `"posix_names"`, which it lists exactly when a declared name or link text holds `\` or `:`. |
| `empty_tree` | `true` for an empty tree. The case then has no `repo/`, because git keeps no empty folder. |
| `outside_root` | `true` when a link leads into `outside/`. |
| `input.limits` | `noshow.Limits`, with the same JSON field names as the report's `inputs.limits`. |
| `input.list_files` | `true` sets `noshow.Input.ListFiles`, so the report lists every admitted file in `facts.files`. Cases set it, so each one shows which files the walk admitted. |
| `input.ignore` | `noshow.IgnoreInput` without `Matcher`: `disable`, and `info_exclude` and `global_excludes` as text. An absent exclude field passes nil, which is not given; `""` passes an empty slice, which is. A caller's matcher is Go code, which a case cannot hold, so Go specs in `pkg/noshow` cover it. |
| `input.paths` | `noshow.Input.Paths`: the run covers only these files. An absent field is a run over the whole tree, and `[]` fails the case, because `Run` refuses it. |
| `input.overlay` | Edits that `noshow.Overlay` lays over the staged tree, which no stage writes to it: `contents`, an object with the new text of each file by its path, and `deleted`, a list of paths. |
| `hide_link_facts` | `true` hands every stage an FS without `fs.ReadLinkFS`, as a file system without symbolic links is (AC-3.4). Declared links are still created and checked first, so the walk meets them as links it cannot read. |
| `files` | Files declared by name, as `{"path": "...", "content": "..."}`, or with `content_base64` for bytes that are not UTF-8. Use it for names git or a Go module zip cannot carry (below). A name that is not UTF-8 goes in `path_base64` instead of `path`; a name that is UTF-8 may not, so a reviewer can always read it. |
| `links` | Symbolic links, as `{"path": "...", "target": "..."}` with `path` relative to `repo/` and `target` as the link's text. A link's name that is not UTF-8 goes in `path_base64`, as for a file; `fs.FS` cannot open such a name, so each stage confirms that it is listed as a link rather than reading its target back. |

A case's `.gitignore` files are declared in `files`, never committed, because a committed one would apply to coach itself (below).

A case cannot yet make a path unreadable (AC-3.1): the `fstest.MapFS` stage cannot refuse a read, and a mode the `osfs` stage sets is ignored for a root user, so the two stages would disagree. The Go specs in `pkg/noshow/walk_acceptance_test.go` cover `unreadable-directory` and `unreadable-file` until the runner gains a permissions capability that runs as a non-root user.

## Files that must be declared

A spec checks every path under `testdata/` with `golang.org/x/mod/zip`, the code that builds module zips. A path it calls invalid, such as an NFD name, most emoji or two names that differ only in case, breaks the zip of every coach version that holds it, and a path it leaves out, such as a package below a `vendor/` folder, a folder holding a `go.mod` or a `.hg` folder, is missing from the module a consumer downloads. The same spec refuses a case's own `.gitignore` or `.gitattributes`, which git would apply to this repository, names for secrets or system clutter (`.env`, `.DS_Store`, `Thumbs.db`, `*.swp`, `*~`), and any file beside `cases/` other than the two below. A case that needs such a file declares it in `files`, and the runner stages it in both stages like a committed file. Never put real secrets in a case.

`testdata/.gitignore` turns off the repository's own ignore rules below `testdata/`, except for those secret and clutter names, and `testdata/.gitattributes` turns off line-ending conversion, so a checkout never changes the bytes a case compares.

Within a case, no two paths, committed, declared or linked, may differ only in case or Unicode form (a name that is not UTF-8 is compared by its bytes, because only Linux, which folds no name, holds one), and no link target may name a path by another case or form: on macOS and Windows they are one name, so the `osfs` stage would differ from Linux. Declared files may not share a path with a committed file, folder or link, nor sit below a file or a link.

## Links are declared, not committed

Go module zips and `npm pack` drop symbolic links, so a committed link fails the case. Declare it in `links` instead, and the runner creates it while staging. The runner checks each declared link from its text alone, so a case is valid or invalid the same way on every platform:

- A target is never absolute and has no empty segment. It is split on `/` only: `\` and `:` are name characters, as the library reads them (consensus panel Q17), so `docs\shared.md` names one file at the link's folder. A case that uses them requires `posix_names`, and a name holding them must be declared in `files`, because a Go module zip cannot carry it.
- The target is resolved one segment at a time from the link's folder, as the kernel resolves it. A `..` may never rise above `repo/`, except straight into `outside/` in an outside-root case, and never above `outside/` after that, so `../repo/CLAUDE.md` is refused. A `..` may only leave a folder the case has, because the two stages disagree about leaving one that does not exist.
- A target never steps through another declared link, because where it lands would then depend on that link.
- A link's path is a valid repo-relative path that no file, folder or other link already has, and nothing above it is a file or a link, so staging never writes through a link.

The tree is also read without following links, and an empty folder fails the case, because git would not keep it and CI would see a different tree.

## Stages

Every case runs with its tree in an `fstest.MapFS`. A case with links also runs on a real folder: the runner writes `repo/` (and `outside/` beside it) to a temporary folder, creates the links and opens `repo/` with `osfs`. Each stage first confirms that every declared link is there with its target, so a link case fails if staging drops a link, and then its report must equal `expected.json`.

A case whose names or link texts hold `\` or `:` also runs on a real folder, except on Windows, whose file systems refuse both: there the runner reports that case's `osfs` stage as unsupported and the run stays conformant.

A case that declares a name that is not UTF-8 also runs on a real folder, but only on Linux, whose file systems hold any bytes but `/` and NUL. APFS and NTFS refuse such a name, so on macOS and Windows the runner reports that case's `osfs` stage as unsupported and the run stays conformant: `osfs` there can never meet such a name.

A platform that cannot create symbolic links still runs the `fstest.MapFS` stage, skips the `osfs` stage of each case with links, and fails the run as not conformant. macOS and Linux are expected to run every stage they support.

## Comparison

The runner encodes the report with `encoding/json`: struct field order, two-space indent, no HTML escaping, and a final newline. It compares those bytes with `expected.json` and normalizes nothing. A failure names the case, the stage and each differing location as an RFC 6901 JSON pointer, for example:

```text
case "linked-agent-file" (fstest.MapFS): the report differs from expected.json
  at "/complete": expected true, got false
```

When the two hold the same JSON value written differently, the failure says so at the pointer `""`.

## Adding or changing a case

`expected.json` is written or reviewed by the maintainer, and no tool writes it. To see what the library reports now:

```sh
mise run noshow-conformance-propose
```

This writes each case's current report to `<folder>/<case>/report.json`, where the folder is a new one made with `mktemp -d` and named in the output, or the folder `NOSHOW_CONFORMANCE_PROPOSE_DIR` names. That folder must be absolute, empty and outside `testdata/cases/`, and the task writes only new files in it, through it as an `os.Root`, so no link already there can redirect a write. When a case's `osfs` stage reports differently, its report is written beside it as `report-osfs.json`. It never writes a file named `expected.json`. Compare the proposal with what the case should report, and copy it into `expected.json` by hand only once it is right.

## The report's JSON Schema

`pkg/noshow/schemas/<spec_version>/report.schema.json` describes the reports of one `spec_version` for programs that read them as JSON. Two checks keep the newest one right, one in CI and one that you run by hand:

- **In CI:** specs in `pkg/noshow` compare it with the Go types, constants and limits that every report is made from. They cover each field, its type, whether it is required, every fixed value, every bound and pattern, and the conditions that tie fields together. They also check that the folder, the `$id` and the schema's own `spec_version` name the version that the library reports.
- **By hand:** a spec in the `eval` module validates each case's `expected.json` with it. That module already requires a JSON Schema validator, and the main module takes no new dependency for one. No workflow may run the `eval` module, so run this after a change to the schema or to an expected report:

```sh
go -C eval test ./internal/evalharness -run TestEvalHarnessAcceptance -ginkgo.focus "report schema"
```
