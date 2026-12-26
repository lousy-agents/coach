# `doctor/broken-claude-mention`

These pages describe the newest rules on `main`. A report's `spec_version` names the rules it was made with; for those, open this page at that release's tag.

A Claude Code command or skill mentions a file with `@`, and Claude Code loads nothing for it.

| | |
| --- | --- |
| Severity | `high`; `low` when the name may be a package, a path alias or code |
| Blocking | yes; no when the name may be a package, a path alias or code |
| Confidence | `high`, with basis `deterministic`; `low`, with basis `heuristic`, when the name may be a package, a path alias or code |
| Runs when | `claude` is in use |

## What it checks

When someone uses a command in `.claude/commands/` or a skill, Claude Code loads the files that the command or the `SKILL.md` mentions, as in `Follow @docs/style.md`. It reads each path from the folder the session starts in, not from the folder of the command or skill. Doctor takes that to be the root of the repository. The rule reports a mention for one of these reasons:

- **There is no such file** from the root. Which names count as a file is the same as for an [import](malformed-claude-import.md#what-it-checks): `@docs/style.md` blocks, `@acme/chart.js` gives a finding of low severity, and `@reviewer` gives none.
- **The file is beside the command or skill:** `@forms.md` in `.claude/skills/pdf/SKILL.md` does not load `.claude/skills/pdf/forms.md`.
- **A backslash in the path**, as in `@docs\style.md` or `@my\ notes.md`.

It does not report a mention that leads to nothing in a code span, a code block or a comment, though Claude Code reads those too, because it is likely an example. It says nothing of a path that holds a `$`, such as `@docs/$ARGUMENTS.md`, because Claude Code fills it in when the command is used, and it does not read a path in double quotes yet.

A mention that leads out of the repository gives a notice and no finding, and the report is not complete, because doctor does not look there. Claude Code loads such a file without asking.

## Why it matters

The command or skill runs without the file, and nobody is told. The rule is blocking because that is a fact, as with a missing import. Where the name may be no file at all, the finding does not block.

## How to fix

- **The file moved, or was renamed:** correct the path.
- **The path is written from the folder of the command or skill:** write it from the root of the repository, as in `@.claude/skills/pdf/forms.md`.
- **The path has a backslash:** write `/` between folders. Put a path that holds a space in double quotes, as in `@"docs/my notes.md"`.
- **The text is no file, but a package, a decorator, a path alias or an example:** put it in a code span whose backticks touch it, as in `` `@scope/name.js` ``.

## Source and date checked

Claude Code's [memory page](https://code.claude.com/docs/en/memory), "Import additional files", which gives the syntax for files that Claude Code loads by itself. No page says from which folder a mention in a command or skill is read. Checked on the live page on 2026-12-26. The rest was [observed](../claude-code-load-set.md#mentions-in-commands-and-skills) in Claude Code 2.1.358 on the same day.
