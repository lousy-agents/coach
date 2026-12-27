# `doctor/malformed-claude-import`

These pages describe the newest rules on `main`. A report's `spec_version` names the rules it was made with; for those, open this page at that release's tag.

A Claude Code `@import` is clearly meant to load a file, and loads nothing.

| | |
| --- | --- |
| Severity | `high`; `medium` when git ignores the missing file or doctor cannot tell whether it does, when it is in a git submodule that is not checked out, when the `@` stands right after another character or in an HTML block, when a line number follows the path, when something else loads the file that the text names, or may load it, or when Claude Code may not load the file that holds the import; `low` when the name may be a package, a path alias or code |
| Blocking | yes; no when the severity is not `high` |
| Confidence | `high`, with basis `deterministic`; `medium`, with basis `heuristic`, when the `@` stands right after another character or in an HTML block, when a line number follows the path, when something that doctor did not see may load the file, or when Claude Code may not load the file that holds the import; `low`, with basis `heuristic`, when the name may be a package, a path alias or code |
| Runs when | always |

## What it checks

Claude Code replaces an import such as `@docs/style.md` with the content of that file. The rule reads the imports in the files Claude Code loads as instructions: `CLAUDE.md`, `CLAUDE.local.md` and `.claude/CLAUDE.md`, the rules under `.claude/rules/`, an `AGENTS.md` where Claude Code reads one, and every file those import, up to four levels deep. [Which files Claude Code loads by itself](../claude-code-load-set.md) has the details. It reports an import of a relative path that loads nothing, for one of these reasons:

- **There is no such file:** the repository has nothing by that name, or has only a symbolic link that leads nowhere.
- **Punctuation after the path:** in `See @package.json, then`, Claude Code looks for a file whose name ends in the comma, and loads nothing even though `package.json` is there. The finding says so when the file is there, and blocks or not by the name without the comma, as in the table below. After a name that ends in `.md`, Claude Code leaves such punctuation out, so `See @docs/style.md, then` works.
- **Other text right after the path:** in `详见 @docs/style.md。` and `see "the @docs/style.md"`, the `。` and the quote become part of the name, also after `.md`. So do the `'s` of `@docs/style.md's`, the footnote's mark of `@docs/style.md[^1]`, and the second path of `@docs/a.md+@docs/b.md`. Only white space ends a path. When the file is there, the finding says so, and blocks or not by the name without that text. When it is not, the same goes by the name without that text, as for `@docs/gone.md。`, `@docs/gone.md's` and `@docs/gone.mdを参照`, but not where only the file could show where the path ends, as before a footnote's mark or a second path.
- **Punctuation or text after a name with no extension:** in `See @Makefile, then`, Claude Code looks for `Makefile,`. When `Makefile` is there, the finding has severity `low`, since such a name may mean something else. The same goes for `@Cargo.lock,` and other extensions that are words too, and for text after code with no folder, as in `@main.ts's`. `@./Makefile,` blocks, since only a path starts so.
- **A path written from the repository's root**, in a file of a folder below it: `@services/openapi.yaml` in `.claude/rules/api.md` is `.claude/rules/services/openapi.yaml` to Claude Code. When nothing is there and the root has the file, the finding says so, and blocks whatever the name looks like, also with punctuation after it. With other text after a name of the kind above, such as `@Makefile's` or `Use @test's`, it has severity `low`.
- **A backslash in the path:** Claude Code ends the path of `@docs\style.md` at the backslash. One at the very end of a line is a line break in Markdown and does no harm.

When text after a path makes an import load nothing, but something else loads the file, such as `@docs/style.md` in another sentence, the finding has severity `medium` and does not block. It says so, and its first related location is the import that loads the file. Of two paths that touch, it then names only the one that nothing loads. When a limit stopped doctor, or it could not read a folder or a file whose imports count, something that it did not see may load the file. Then the finding has severity `medium` too, says so, and does not block. The same goes for any import in a file that Claude Code may then not load after all: one that only code or a comment in a list item names, or an `AGENTS.md` that depends on what other files import.

It also reports an `@path` that Claude Code does not read as an import, because the `@` stands right after another character, as in `详见@docs/style.md`, `"@docs/style.md"` or `(@docs/style.md)`. It does so only when the file is there and nothing else loads it, and that finding does not block, since the text may only name the file. It reports two more in the same way:

- **An `@path` in an HTML block.** A line with a tag alone on it, such as `<rules>` or `</rules>`, or one that starts with a tag such as `<div>`, starts an HTML block, which goes on to the next blank line. Claude Code reads no import there, so in the first of these it loads nothing, and in the second it loads the file:

  ```markdown
  <rules>
  @docs/style.md
  </rules>
  ```

  ```markdown
  <rules>

  @docs/style.md

  </rules>
  ```

- **A path with a line number or a name after a colon,** such as `@src/app.ts:12` or `@src/app.ts:run`. It is usually a reference to code, which Claude reads as text. After a name with no extension, as in `@Makefile:12`, the finding has severity `low`.

When git ignores the missing file, the finding does not block either. Such a file is often one person's own: it is there on the machine of whoever wrote the import, and in no other clone, such as the one your CI makes. A build should not pass for its author and fail for everyone else. The same goes for a missing file in a git submodule that is not checked out, whose folder is empty or not there. In a submodule that is checked out, a missing file blocks as any other. Where doctor could not find out whether git ignores the file, the finding says so and does not block, and a notice in the report says why.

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
| Holds a second `@`, a `:`, or a `(` that nothing closes | `@me@example.org`, `@gone.md:12`, `@CsvSource(a.csv, b.csv)` | none |
| Anything else | `@reviewer`, `@types/node`, `@Makefile` | none |

The first row that fits decides, except that the row on `@`, `:` and `(` goes before all others. Packages hold configuration files too, so a missing `@acme/tsconfig.json` blocks only where there is a folder `acme`. A name that starts with `./` or `../` and has an extension Claude Code does not load, such as `@./logo.png`, gets [`doctor/unread-claude-import`](unread-claude-import.md) instead. When a file has the name, none of this matters: Claude Code loads it, and doctor follows it.

It does not report an `@path` that Claude Code does not import:

- in a code span, or in a code block made by a fence or by indenting;
- in an HTML comment, which is the way to switch an import off, or in a tag;
- in an HTML block, when the file is missing, or in code there: a code span, a fence, `<code>`, `<pre>`, `<script>`, `<style>` or `<textarea>`. In the last four, a blank line does not end the block;
- in frontmatter;
- right after an ASCII letter or digit, `:`, `-`, `+` or `=`, or a `_` that goes on a name, as in an email address, `npm:@scope/name` or `name_@x`, or right after another character when the file is missing;
- in a subagent, an output style, or a file of a skill other than its `SKILL.md`, where it is plain text.

A command in `.claude/commands/` and a skill's `SKILL.md` go by [rules of their own](../claude-code-load-set.md#mentions-in-commands-and-skills), and [`doctor/broken-claude-mention`](broken-claude-mention.md) checks them.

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
- **The file is in a git submodule:** check it out, with `git submodule update --init --recursive` or, for `actions/checkout`, with `submodules: recursive`. Or import a file outside it.
- **Git ignores the file:** if everyone needs the instructions, keep them in a file that git tracks. If each person is meant to have their own, leave the import.
- **Doctor could not tell** whether git ignores the file: check with `git check-ignore`, then do as for an ignored file or a missing one.
- **Doctor could not tell** whether Claude Code loads the file that holds the import: first deal with what the notice in the report names, and run doctor again. Where the notice gives a limit, whoever runs doctor has to raise it. The import is broken all the same, so you can also fix it at once.
- **The path is written from the root:** write it from the folder of the file that holds the import, with one `../` for each folder between that file and the root.
- **The `@` stands right after another character:** put a space before it and after the path. If the text only names the file, leave out the `@`, or put the path in a code span.
- **Punctuation or other text follows the path:** put a space right after the path, or put the import on a line of its own. For two paths, each needs a space before its `@` and one after it: `@a.md + @b.md`. Leave out one whose file is not there.
- **The import is in an HTML block:** put it at the start of a line of its own, with a blank line above it and one below it. It may be indented as little as the first tag of the block, but four spaces make it code.
- **A line number follows the path:** if the text only points at the code, leave out the `@`. If Claude is to load the file, put a space after the path.
- **The path has a space in it:** write `\ ` for the space. Without the `\`, the path ends at the space, and the rule notices that only when the part before the space is clearly a path.
- **The path is written with `\` between folders:** use `/`, on Windows too. If the `\` only escapes a character, as in `my\_file.md`, take it out.
- **The path is a pattern, such as `@docs/*.md`:** import each file, because Claude Code expands no pattern.
- **The text is no import, but a package, a decorator, a path alias or an example:** put it in a code span whose backticks touch it, as in `` `@scope/name.js` ``.

## Source and date checked

Claude Code's [memory page](https://code.claude.com/docs/en/memory), "Import additional files", which gives the syntax, says that a path is relative to the file that holds the import, and says that code spans and fenced code blocks are skipped. "AGENTS.md" on the same page says when Claude Code reads an `AGENTS.md` and that it expands the imports there. Checked on the live page on 2026-12-26. What the page leaves open, and the exception for list items, was observed in Claude Code 2.1.358 on that day and the one before; [How Claude Code reads imports](../claude-code-imports.md) and [Which files Claude Code loads by itself](../claude-code-load-set.md) have the results.
