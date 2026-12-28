# `noshow/too-deep-claude-import`

These pages describe the newest rules on `main`. A report's `spec_version` names the rules it was made with; for those, open this page at that release's tag.

A Claude Code `@import` is too many levels down for Claude Code to load it.

| | |
| --- | --- |
| Severity | `high`; `medium` when noshow did not see everything that Claude Code loads |
| Blocking | yes; no when the severity is `medium` |
| Confidence | `high`, with basis `deterministic`; `medium`, with basis `heuristic`, when the severity is `medium` |
| Runs when | always |

## What it checks

An imported file can import others, and Claude Code follows such a chain for four levels. An import in `CLAUDE.md` is the first level, and an import in the file it names is the second. The rule reports an import at the fifth level. It does not look further. A missing file at the fifth level is reported here too, when its name is one that [would block at any level](malformed-claude-import.md#what-it-checks), and the finding then says both. So is one with a mark after its path or a backslash in it that would block at any level.

Claude Code reads imports depth first, in the order they appear, and expands each file once, where it first meets it. So the order of two lines can matter. Say `a1.md` imports `a2.md`, and so on to `a5.md`:

| `CLAUDE.md` | `a5.md` |
| --- | --- |
| `@a1.md`, then `@a4.md` | Not loaded: Claude Code first meets `a4.md` at the fourth level, and does not read it again. The rule reports the import in `a4.md`. |
| `@a4.md`, then `@a1.md` | Loaded, and nothing is reported |
| `@a1.md`, then `@a5.md` | Loaded, and nothing is reported: a file that Claude Code stopped at does not count as met |

The same goes across the files that Claude Code loads by itself, which it takes in this order: `CLAUDE.md`, `.claude/CLAUDE.md`, the rules, `CLAUDE.local.md`. So with `@a1.md` in `CLAUDE.md` and `@a4.md` in `CLAUDE.local.md`, `a5.md` is not loaded either. The `AGENTS.md` files, and the files that load when Claude works in a folder below the root, each [start afresh](../claude-code-load-set.md#each-file-once). The rules of one folder load in an order that noshow cannot know, so where that order decides, it gives no finding. The report then has a [`harness-behavior-unverified`](../spec.md#what-a-run-takes-for-granted) notice at the folder, and is not complete when some order leaves a file out.

An import at the fifth level that leads outside the repository, to a folder, or to a file that Claude Code does not load as text gets the finding it would get at any level, which does not block. So does a missing name that may be a package or code.

When noshow did not see everything that Claude Code loads, a shorter way to the file may be there. That is so when a limit stopped it, or when it could not read a folder, or a file whose imports count. The finding then has `medium` severity, says so, and does not block, and a notice in the report names what noshow did not see.

## Why it matters

Claude Code leaves out the file and everything it imports, and nothing tells you. The rule is blocking for the same reason as [`noshow/malformed-claude-import`](malformed-claude-import.md): the file is never loaded, just like a missing one.

## How to fix

- **Noshow did not see everything:** first deal with what the notice names, such as a file that cannot be read, and run noshow again. Where the notice gives a limit, such as `max_depth` at a deep folder, nothing is wrong at that place: whoever runs noshow has to raise the limit.
- Import the file from one nearer to the `CLAUDE.md` that loads it, or from that `CLAUDE.md` itself. When a shorter way to it is there already, move that line above the one that leads there the long way, or into a file that Claude Code loads earlier.
- Or move its text into the file that imports it.

## Source and date checked

Claude Code's [memory page](https://code.claude.com/docs/en/memory), "Import additional files", which gives a maximum depth of four hops. Checked on the live page on 2026-12-26, and [observed](../claude-code-load-set.md) in Claude Code 2.1.358 on the same day. The number is Claude Code's own and may change.
