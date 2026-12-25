# `doctor/malformed-claude-import`

These pages describe the newest rules on `main`. A report's `spec_version` names the rules it was made with; for those, open this page at that release's tag.

A Claude Code `@import` names a file that does not exist in the repository.

| | |
| --- | --- |
| Severity | `high` |
| Blocking | yes |
| Confidence | `high`, with basis `deterministic` |
| Runs when | `claude` is in use |

## What it checks

Claude Code replaces a line such as `@docs/style.md` with the content of that file. The rule reads the imports in the files Claude Code loads as instructions: `CLAUDE.md`, `CLAUDE.local.md` and `.claude/CLAUDE.md`, the rules under `.claude/rules/`, an `AGENTS.md` where Claude Code reads one, and every file those import, up to four levels deep. It reports an import of a relative path where the repository has nothing, or has only a symbolic link that leads nowhere.

A path is read from the folder of the file that holds the import. A space in it is written `\ `, as in `@Design\ Docs/guide.md`.

An `@path` whose file is missing can also be ordinary text, such as `@reviewer`. The rule therefore reports a missing file only when the text is clearly a path:

- **At the start of a line,** after three spaces at most, when the path ends in a file extension or starts with `./` or `../`.
- **Anywhere else,** only when the path starts with `./` or `../`. A list marker, a quote mark or a fourth space before the `@` counts as other text.

So the rule misses a broken import such as `- git workflow @docs/git-instructions.md`, although Claude Code reads imports in list items and sentences too. The report says nothing about it and is still complete ([#1422](https://github.com/lousy-agents/coach/issues/1422)). Write such an import with `./` in front, as in `- git workflow @./docs/git-instructions.md`, and the rule checks it. This is due to change before the first release: a broken import will be reported, and will block, wherever it stands in the text.

It does not report either:

- an `@path` in a code span or a fenced code block, or one in quotes, which Claude Code does not import;
- an import in a command, subagent or skill, because Claude Code's documentation does not say how it reads one there.

In an HTML comment, in other HTML such as a `<details>` or `<pre>` block, or in a code block made by indenting, an `@path` is read as anywhere else, so it is reported when it is clearly a path. The documentation names only code spans and fenced blocks as places where Claude Code skips imports. But it also says that Claude Code removes block comments before Claude sees the text, so a finding about an import in a comment may be about one that Claude Code never loads. All of these are due to change before the first release ([#1460](https://github.com/lousy-agents/coach/issues/1460)): imports in comments, in other HTML and in real code blocks will not be read, and an indented line that continues a list item or a paragraph will be.

Which files the rule reads is also due to change before the first release ([#1462](https://github.com/lousy-agents/coach/issues/1462)). Today, it reads an `AGENTS.md` only when the repository also holds a file that belongs to Claude Code, and it reads no file that `.gitignore` leaves out, such as an ignored `CLAUDE.local.md`. It cannot read an instruction file that is a link out of the repository, and the report can still be complete then.

If your Claude Code setting for project instructions is `claude-md-and-agents-md`, Claude Code reads an `AGENTS.md` beside a `CLAUDE.md` too. There is no way yet to tell doctor so, and it does not check the imports in that `AGENTS.md` ([#1421](https://github.com/lousy-agents/coach/issues/1421)).

Two more ways to write an import are due to change before the first release ([#1422](https://github.com/lousy-agents/coach/issues/1422)):

- **With a section, such as `@./docs/a.md#setup`:** Claude Code leaves out the `#setup` and loads the file. Doctor looks for a file with that whole name, so it reports a working import, and the finding blocks. Do not create such a file. Leave out the `#setup`, which changes nothing for Claude Code.
- **With a comma or full stop after it, such as `@docs/a.md,`:** Claude Code looks for a file whose name ends in the comma, and loads nothing. Doctor does not report that today, unless the path starts with `./` or `../`. It will, and the finding will block.

[`spec.md`](../spec.md#imports) has the exact rules.

## Why it matters

Claude Code loads nothing for the import, so Claude works without instructions you meant it to have. This is the one built-in rule that is blocking, because the missing file is a fact and not a judgment.

## How to fix

- **The file moved or was renamed:** correct the path. In `services/api/CLAUDE.md`, the root's `docs/style.md` is `@../../docs/style.md`.
- **The file was never added:** create it.
- **The file is gone:** remove the import.
- **A full stop or comma follows the path:** put a space before it. The path runs to the next space, so `@./docs/style.md,` names a file whose name ends in a comma. Without the `./`, such an import is broken too, but the rule does not notice it.
- **The path has a space in it:** write `\ ` for the space. The rule notices a space without the `\` only when the path starts with `./` or `../`, or when the part before the space ends in a file extension.
- **The path is written with `\` between folders:** use `/`. Claude Code's documentation says that it does not load a path written with backslashes, on Windows too.
- **The path ends in a `#section`:** leave that part out.
- **The text is no import, or the import is in a comment or other HTML:** put it in a code span, or remove it.

## Source and date checked

Claude Code's [memory page](https://code.claude.com/docs/en/memory), "Import additional files", which gives the syntax, says that a path is relative to the file that holds the import, and says that code spans and fenced code blocks are skipped. "AGENTS.md" on the same page says when Claude Code reads an `AGENTS.md` and that it expands the imports there. Checked on the live page on 2026-12-20.
