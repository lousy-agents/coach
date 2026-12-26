# `doctor/malformed-claude-import`

These pages describe the newest rules on `main`. A report's `spec_version` names the rules it was made with; for those, open this page at that release's tag.

A Claude Code `@import` is clearly meant to load a file, and loads nothing.

| | |
| --- | --- |
| Severity | `high`; `low` when the name may be a package, a path alias or code |
| Blocking | yes; no when the name may be a package, a path alias or code |
| Confidence | `high`, with basis `deterministic`; `low`, with basis `heuristic`, when the name may be a package, a path alias or code |
| Runs when | always |

## What it checks

Claude Code replaces an import such as `@docs/style.md` with the content of that file. The rule reads the imports in the files Claude Code loads as instructions: `CLAUDE.md`, `CLAUDE.local.md` and `.claude/CLAUDE.md`, the rules under `.claude/rules/`, an `AGENTS.md` where Claude Code reads one, and every file those import, up to four levels deep. [Which files Claude Code loads by itself](../claude-code-load-set.md) has the details. It reports an import of a relative path that loads nothing, for one of three reasons:

- **There is no such file:** the repository has nothing by that name, or has only a symbolic link that leads nowhere.
- **Punctuation after the path:** in `See @package.json, then`, Claude Code looks for a file whose name ends in the comma, and loads nothing even though `package.json` is there. The finding says so when the file is there, and blocks or not by the name without the comma, as in the table below. After a name that ends in `.md`, Claude Code leaves such punctuation out, so `See @docs/style.md, then` works.
- **A backslash in the path:** Claude Code ends the path of `@docs\style.md` at the backslash. One at the very end of a line is a line break in Markdown and does no harm.

A path is read from the folder of the file that holds the import. A space in it is written `\ `, as in `@Design\ Docs/guide.md`. A `#section` at the end is left out, so `@docs/style.md#tests` loads `docs/style.md`.

It does not matter where in the text the import stands: a list item, a sentence, a heading, a quote and bold text count the same as a line of their own. One exception is bold text [between a `<` and the next `>`](../claude-code-imports.md#bold-text-between--and-), as in `if < 5, read **@docs/style.md** -> then go on`: Claude Code reads no import there, and doctor says nothing. But an `@path` can also be ordinary text, such as `@reviewer` or `@types/node`. So what the rule says of a name that no file has depends on how the name looks:

| The name | Examples | Finding |
| --- | --- | --- |
| Starts with `./` or `../` | `@./Makefile`, `@../rules.ts` | blocks |
| Ends as a document does: `.md`, `.txt`, `.rst`, `.adoc`, `.asciidoc` | `@docs/style.md` | blocks |
| Ends as a configuration file does, with no folder: `.json`, `.yaml`, `.yml`, `.toml` | `@package.json` | blocks |
| Ends in any extension Claude Code loads, and its first folder is there | `@src/app.ts` and `@src/app.json` where `src/` exists | blocks |
| Ends in `.org`, `.patch`, `.text`, `.pl`, `.bash`, `.log`, `.for`, `.make`, `.diff`, `.lock` or `.config`, with no folder | `@acme.org`, `@mock.patch` | none |
| Ends in an extension Claude Code loads, in any other case | `@acme/chart.js`, `@app/utils.ts`, `@main.py`, `@tsconfig/strictest/tsconfig.json` | severity `low`, does not block |
| Holds a second `@`, a `:`, or a `(` that nothing closes | `@me@example.org`, `@notes.md:12`, `@CsvSource(a.csv, b.csv)` | none |
| Anything else | `@reviewer`, `@types/node`, `@Makefile` | none |

The first row that fits decides, except that the row on `@`, `:` and `(` goes before all others. Packages hold configuration files too, so a missing `@acme/tsconfig.json` blocks only where there is a folder `acme`. A name that starts with `./` or `../` and has an extension Claude Code does not load, such as `@./logo.png`, gets [`doctor/unread-claude-import`](unread-claude-import.md) instead. When a file has the name, none of this matters: Claude Code loads it, and doctor follows it.

It does not report an `@path` that Claude Code does not import:

- in a code span, or in a code block made by a fence or by indenting;
- in an HTML comment, in a tag, or in an HTML block such as the lines right after `<details>` or a tag of your own such as `<rules>`, up to the next blank line. In `<pre>`, `<script>`, `<style>` and `<textarea>`, a blank line does not end the block;
- in frontmatter, in quotes, or right after another character, as in `(@docs/style.md)`;
- in a subagent, an output style, or a file of a skill other than its `SKILL.md`, where it is plain text.

A command in `.claude/commands/` and a skill's `SKILL.md` go by [rules of their own](../claude-code-load-set.md#mentions-in-commands-and-skills), which Claude Code's documentation does not give. When such an `@path` is not there from the root, doctor gives no finding but a notice, and the report is not complete.

There is one exception to the list. In a list item, Claude Code imports an existing file even from a code span or a comment, when a space comes before the `@`, as in ``- run ` @docs/style.md ` ``. Doctor then follows and checks that file too. It never reports a missing file from such a place.

The rule runs in every repository, also where nothing but an `AGENTS.md` belongs to an agent, because Claude Code reads that file by itself. It reads these files even when `.gitignore` leaves them out, as Claude Code does, so a finding can be in your own `CLAUDE.local.md`. It leaves out what `claudeMdExcludes` in the repository's `.claude/settings.json` names. It cannot read an instruction file that is a link out of the repository, and the report is not complete then.

If your Claude Code setting for project instructions is `claude-md-and-agents-md`, Claude Code reads an `AGENTS.md` beside a `CLAUDE.md` too. There is no way yet to tell doctor so, and it does not check the imports in that `AGENTS.md` ([#1421](https://github.com/lousy-agents/coach/issues/1421)).

[`spec.md`](../spec.md#imports) has the exact rules, and [How Claude Code reads imports](../claude-code-imports.md) what they rest on.

## Why it matters

Claude Code loads nothing for the import, so Claude works without instructions you meant it to have. The rule is blocking because that is a fact and not a judgment. Where the name may be no file at all, it is a judgment, and the finding does not block.

## How to fix

- **The file moved or was renamed:** correct the path. In `services/api/CLAUDE.md`, the root's `docs/style.md` is `@../../docs/style.md`.
- **The file was never added:** write the instructions it was to hold. Do not add an empty file only to clear the finding: Claude Code would load it, and Claude would still lack the instructions.
- **The file is gone:** remove the import.
- **Punctuation follows the path:** put a space right after the path, or put the import on a line of its own.
- **The path has a space in it:** write `\ ` for the space. Without the `\`, the path ends at the space, and the rule notices that only when the part before the space is clearly a path.
- **The path is written with `\` between folders:** use `/`, on Windows too. If the `\` only escapes a character, as in `my\_file.md`, take it out.
- **The path is a pattern, such as `@docs/*.md`:** import each file, because Claude Code expands no pattern.
- **The text is no import, but a package, a decorator, a path alias or an example:** put it in a code span whose backticks touch it, as in `` `@scope/name.js` ``.

## Source and date checked

Claude Code's [memory page](https://code.claude.com/docs/en/memory), "Import additional files", which gives the syntax, says that a path is relative to the file that holds the import, and says that code spans and fenced code blocks are skipped. "AGENTS.md" on the same page says when Claude Code reads an `AGENTS.md` and that it expands the imports there. Checked on the live page on 2026-12-26. What the page leaves open, and the exception for list items, was observed in Claude Code 2.1.358 on that day and the one before; [How Claude Code reads imports](../claude-code-imports.md) and [Which files Claude Code loads by itself](../claude-code-load-set.md) have the results.
