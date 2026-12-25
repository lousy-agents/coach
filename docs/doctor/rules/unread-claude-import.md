# `doctor/unread-claude-import`

These pages describe the newest rules on `main`. A report's `spec_version` names the rules it was made with; for those, open this page at that release's tag.

A Claude Code `@import` names something in the repository that doctor did not read.

| | |
| --- | --- |
| Severity | `medium` |
| Blocking | no |
| Confidence | `high`, with basis `deterministic`; `medium`, with basis `heuristic`, when the text may not be an import |
| Runs when | `claude` is in use |

## What it checks

The rule looks at the same imports as [`doctor/malformed-claude-import`](malformed-claude-import.md). It reports one that leads to:

- a folder, or a special file such as a named pipe;
- a file larger than `Limits.MaxFileBytes`, 1 MiB unless the caller changes it;
- a path that could not be looked at or read, for example because of its permissions. The report then also has a notice that says why, and is not complete.

When the line starts with text such as `@docs`, which can also be prose, the finding says so and its confidence is `medium`. In the middle of a line, `@docs` is read as prose when `docs` is a folder. When it is a file, it is an import, and the rule reports one it could not read. How the rule tells an import from other text is due to change before the first release ([#1422](https://github.com/lousy-agents/coach/issues/1422)).

## Why it matters

Importing a folder gives Claude no instructions. Claude Code may still load a file that is too large for doctor, or that doctor may not read, but then nothing has checked that file or the files it imports.

## How to fix

- **A folder:** import the files in it that you need, one line for each.
- **A file that is too large:** split it. Claude Code puts all of an import into Claude's context, so a very large file also leaves less room for the work. If the size is right, the program that runs doctor can raise `Limits.MaxFileBytes`.
- **A file that cannot be read:** correct its permissions, or look at the report's notices for the reason.
- **The text is no import:** put it in a code span.

## Source and date checked

Claude Code's [memory page](https://code.claude.com/docs/en/memory), "Import additional files", which describes importing files and says nothing of folders. The size limit is doctor's own. Checked on the live page on 2026-12-20.
