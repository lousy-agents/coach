# `noshow/broken-claude-mention`

These pages describe the newest rules on `main`. A report's `spec_version` names the rules it was made with; for those, open this page at that release's tag.

A Claude Code command or skill mentions a file with `@`, and Claude Code loads nothing for it.

| | |
| --- | --- |
| Severity | `high`; `medium` when the file is not there, or the text around the mention keeps Claude Code from reading it; `low` when the name may be a package, a path alias or code |
| Blocking | yes; no when the severity is not `high` |
| Confidence | `high`, with basis `deterministic`; `medium`, with basis `heuristic`, when the severity is `medium`; `low`, with basis `heuristic`, when the severity is `low` |
| Runs when | always |

## What it checks

When someone uses a command in `.claude/commands/` or a skill, Claude Code loads the files that the command or the `SKILL.md` mentions, as in `Follow @docs/style.md`. It reads each path from the folder the session starts in, not from the folder of the command or skill. Noshow takes that to be the root of the repository. Skills in a folder of their own, such as `pkg/.claude/skills/pdf/SKILL.md`, count too.

These block, since the file is there and Claude Code does not find it:

- **The file is beside the command or skill:** `@forms.md` in `.claude/skills/pdf/SKILL.md` does not load `.claude/skills/pdf/forms.md`. Another command or skill beside it does not count, since `Write the plan to @plan.md` in `.claude/commands/plan.md` means a file to make.
- **A backslash in the path**, as in `@docs\style.md` or `@my\ notes.md`, when a file has the path with a `/` or a plain space there.

These do not block:

- **A file beside the command or skill, when a limit stopped noshow** before it saw every command and skill. That file may then be one itself, so the finding only warns, and says so.
- **There is no such file** from the root. The command may be there to create it, as in `Write the plan to @docs/plan.md`, or load it only once it exists, so noshow cannot tell a wrong path from a right one. A name that may be a package, a path alias or code, such as `@acme/chart.js`, gives a finding of low severity, and one that reads as prose, such as `@reviewer`, gives none.
- **Another character right before the `@`**, as in `(@docs/style.md)`, `**@docs/style.md**` or `"@docs/style.md"`, when the file is there. After a letter, a digit, `:`, `-`, `+` or `=`, or a `_` that goes on a name, as in `npm:@scope/name` and `name_@x`, it says nothing. Claude Code reads a mention only at the start of a line or after white space. That differs from an import in a `CLAUDE.md`, where `**@docs/style.md**` works.
- **Text right after the path**, as in `@src/a.ts:12` or `@docs/style.md's`, when the file is there.
- **A space in the path**, as in `@docs/my notes.md`, when the file is there. Claude Code ends the path at the space.

It reports none of these:

- A missing file in a code span, a code block or a comment. Claude Code reads those too, but it is likely an example.
- A path with a placeholder: `@specs/<feature>/spec.md`, `@docs/{name}.md` or `@src/**/*.test.ts`.
- A missing file that git ignores, such as one that a tool makes.
- A path that holds an argument, such as `@docs/$ARGUMENTS.md`, because nobody can say which file it names until someone uses the command.
- A folder, such as `@docs/`. Claude Code gives the model the list of what is in it, and none of its files.
- A file that is there and that Claude Code may not load for another reason: it is long, not text, or kept out by `permissions.deny`. The [load-set page](../claude-code-load-set.md#mentions-in-commands-and-skills) lists them.

A mention that leads out of the repository gives a notice and no finding, and the report is not complete, because noshow does not look there. Claude Code loads such a file without asking.

## Why it matters

The command or skill runs without the file, and nobody is told. Where the file is there, that is a mistake for sure, so the finding blocks. Where it is not, the text may be right, so the finding asks you to look.

## How to fix

- **The file moved, or was renamed:** correct the path.
- **The command creates the file, or can do without it:** leave the mention. Claude Code loads the file on any run where it exists when the command is used. Do not add an empty file to clear the finding, and do not point a step that writes a file at the command itself.
- **The path is written from the folder of the command or skill:** write it from the root of the repository, as in `@.claude/skills/pdf/forms.md`. In a `SKILL.md`, `@${CLAUDE_SKILL_DIR}/forms.md` works too.
- **The path has a backslash or a space:** write `/` between folders. Put a path that holds a space in double quotes, as in `@"docs/my notes.md"`.
- **Another character stands before the `@`, or text after the path:** put a space there, and end the path in `#L10-20` to name lines. Leave out the `@` if the file is only named and not meant to be loaded.
- **The text is no file, but a package, a decorator, a path alias or an example:** put it in a code span whose backticks touch it, as in `` `@scope/name.js` ``, or write a placeholder such as `@src/<file>.ts`.

## Source and date checked

Claude Code's [memory page](https://code.claude.com/docs/en/memory), "Import additional files", which gives the syntax for files that Claude Code loads by itself. No page says how a mention in a command or skill is read. Checked on the live page on 2026-12-26. The rest was [observed](../claude-code-load-set.md#mentions-in-commands-and-skills) in Claude Code 2.1.358 on the same day.
