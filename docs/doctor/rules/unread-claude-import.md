# `doctor/unread-claude-import`

These pages describe the newest rules on `main`. A report's `spec_version` names the rules it was made with; for those, open this page at that release's tag.

A Claude Code `@import` names something in the repository that doctor did not read, or that Claude Code never loads.

| | |
| --- | --- |
| Severity | `medium` |
| Blocking | no |
| Confidence | `high`, with basis `deterministic`; `medium`, with basis `heuristic`, when the import is not clearly a path |
| Runs when | always |

## What it checks

The rule looks at the same imports as [`doctor/malformed-claude-import`](malformed-claude-import.md). It reports one that leads to:

- a folder, or a special file such as a named pipe;
- a file whose extension Claude Code does not load as text, such as `@docs/diagram.png` or `@docs/guide.mdx`. With `./` or `../` before it, as in `@./diagram.png`, that is reported when no file has the name, too, because one would not be loaded either;
- a file larger than `Limits.MaxFileBytes`, 1 MiB unless the caller changes it;
- a path that could not be looked at or read, for example because of its permissions. The report then also has a notice that says why, and is not complete;
- a file that Claude Code takes for loaded although it is not. An `AGENTS.md` beside a `CLAUDE.md` is left out, but Claude Code goes through its imports first, and does not load those files again for an `AGENTS.md` [in a folder below](../claude-code-load-set.md#when-agentsmd-is-loaded).

A folder is reported when the import starts with `./` or `../`, ends in a slash or has an extension Claude Code loads, as `@./docs` and `@docs/` do. `@docs` reads as prose, wherever it stands, and so does `@types/` where there is no such folder. When `@docs` names a file rather than a folder, it is an import, and the rule reports one that could not be read, with confidence `medium`.

## Why it matters

Importing a folder, or a file such as an image, gives Claude no instructions. Claude Code may still load a file that is too large for doctor, or that doctor may not read, but then nothing has checked that file or the files it imports.

## How to fix

- **A file that Claude Code takes for loaded:** import it from the `CLAUDE.md` above too, or take the import out of the `AGENTS.md` beside that `CLAUDE.md`.
- **A folder:** import the files in it that you need, one line for each.
- **A file that is not text to Claude Code:** import a text file instead, for example a Markdown file that says what Claude needs to know about it. To only mention the file, put its path in a code span.
- **A file that is too large:** split it. Claude Code puts all of an import into Claude's context, so a very large file also leaves less room for the work. If the size is right, the program that runs doctor can raise `Limits.MaxFileBytes`.
- **A file that cannot be read:** correct its permissions, or look at the report's notices for the reason.
- **The text is no import:** put it in a code span whose backticks touch it.

## Source and date checked

Claude Code's [memory page](https://code.claude.com/docs/en/memory), "Import additional files", which describes importing files and says nothing of folders or of extensions. The size limit is doctor's own. Checked on the live page on 2026-12-26. Which extensions Claude Code loads was [observed](../claude-code-imports.md) in Claude Code 2.1.358 on 2026-12-25, and what it takes for loaded [on 2026-12-26](../claude-code-load-set.md).
