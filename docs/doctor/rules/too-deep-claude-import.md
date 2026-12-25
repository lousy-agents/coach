# `doctor/too-deep-claude-import`

These pages describe the newest rules on `main`. A report's `spec_version` names the rules it was made with; for those, open this page at that release's tag.

A Claude Code `@import` is too many levels down for Claude Code to load it.

| | |
| --- | --- |
| Severity | `medium` |
| Blocking | no |
| Confidence | `high`, with basis `deterministic` |
| Runs when | `claude` is in use |

## What it checks

An imported file can import others, and Claude Code follows such a chain for four levels. An import in `CLAUDE.md` is the first level, and an import in the file it names is the second. The rule reports an import at the fifth level. It does not look further, and it does not check whether the file exists. It misses an import that is not clearly a path, such as one in a list item without `./` in front, as [`doctor/malformed-claude-import`](malformed-claude-import.md#what-it-checks) explains.

It reports nothing when Claude Code loads the same file by a shorter way, for example because `CLAUDE.md` imports it too.

## Why it matters

Claude Code leaves out the file and everything it imports, and nothing tells you. The severity is due to change before the first release ([#1422](https://github.com/lousy-agents/coach/issues/1422)): the finding will block, because such a file is never loaded, just like a missing one.

## How to fix

- Import the file from one nearer to `CLAUDE.md`, or from `CLAUDE.md` itself.
- Or move its text into the file that imports it.

## Source and date checked

Claude Code's [memory page](https://code.claude.com/docs/en/memory), "Import additional files", which gives a maximum depth of four hops. Checked on the live page on 2026-12-21. The number is Claude Code's own and may change.
