# `doctor/shadowed-claude-import`

These pages describe the newest rules on `main`. A report's `spec_version` names the rules it was made with; for those, open this page at that release's tag.

A Claude Code `@import` names a file that is there, and Claude Code never loads it.

| | |
| --- | --- |
| Severity | `high`; `medium` when doctor did not see everything that Claude Code loads |
| Blocking | yes; no when the severity is `medium` |
| Confidence | `high`, with basis `deterministic`; `medium`, with basis `heuristic`, when the severity is `medium` |
| Runs when | always |

## What it checks

When a folder has both a `CLAUDE.md` and an `AGENTS.md`, Claude Code leaves the `AGENTS.md` out. But it goes through that file's imports first, and takes the files they lead to for loaded. When an `AGENTS.md` in a folder below imports one of them, Claude Code does not load it again:

| File | Holds | Is it loaded? |
| --- | --- | --- |
| `pkg/CLAUDE.md` | Text | yes |
| `pkg/AGENTS.md` | `@../docs/style.md` | no, since `pkg/CLAUDE.md` stands in for it |
| `pkg/api/AGENTS.md` | `@../../docs/style.md` | yes, when Claude works in `pkg/api` |
| `docs/style.md` | Text | no |

The rule reports the import in `pkg/api/AGENTS.md`. It would also report `@../AGENTS.md` there, since Claude Code takes that file for loaded too. It reports none when another import that Claude Code follows loads the file, such as one in `pkg/CLAUDE.md`. `.claude/CLAUDE.md` and `CLAUDE.local.md` stand in for an `AGENTS.md` too.

When doctor did not see everything that Claude Code loads, as when it could not read a folder, another import may load the file. The finding then has `medium` severity, says so, and does not block.

## Why it matters

The import looks right and the file is there, so nobody notices that Claude works without it. The rule is blocking for the same reason as [`doctor/malformed-claude-import`](malformed-claude-import.md): the file is never loaded.

## How to fix

- **Doctor did not see everything:** first deal with what the notice in the report names, and run doctor again. Where the notice gives a limit, whoever runs doctor has to raise it.
- Import the file from the `CLAUDE.md` that stands in for the `AGENTS.md` above, here `pkg/CLAUDE.md`.
- Or, for a file that the `AGENTS.md` imports, take the import out of it, if no other agent needs it there.

## Source and date checked

Claude Code's [memory page](https://code.claude.com/docs/en/memory), which says when a `CLAUDE.md` stands in for an `AGENTS.md`, and nothing of this case. Checked on the live page on 2026-12-26, and [observed](../claude-code-load-set.md#when-agentsmd-is-loaded) in Claude Code 2.1.358 on the same day. A later version may load the file.
