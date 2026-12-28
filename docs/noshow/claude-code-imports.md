# How Claude Code reads imports

Noshow finds the `@path` imports in an instruction file where Claude Code finds them. Claude Code's [memory page](https://code.claude.com/docs/en/memory) describes the syntax in a few paragraphs, which leaves many cases open and, in one place, differs from what the program does. So noshow follows the program: Claude Code 2.1.358, observed on 2026-12-25. This page says how it was observed, what it does, and how to repeat that for a newer version. [Which files Claude Code loads by itself](claude-code-load-set.md) is the page about where these imports start, and [`spec.md`](spec.md#imports) has noshow's own rules, which follow from both.

The rows are recorded in [`pkg/noshow/testdata/claude-code/imports-2.1.358.json`](../../pkg/noshow/testdata/claude-code/imports-2.1.358.json): 1,898 short instruction files, 26 whole trees and 269 file extensions, each with the files Claude Code loaded. A test holds noshow to every row. No test, and no CI job, runs Claude Code or needs it installed. Rows added on 2026-12-26 and 2026-12-27 come from the same version.

## How it was observed

Claude Code puts the content of the instruction files it loads into its first request to the model. So that request shows which files it loaded, and no model has to answer.

1. Start a small HTTP server on `127.0.0.1` that keeps the body of each POST it gets and answers with status 400 and an API error.
2. Build a project folder for the rows. Give each row a folder of its own with its text in `c.md` and the files it names beside it, each holding a marker that names the row and the file. Import every `c.md` from the project's `CLAUDE.md`, each on a line of its own with a blank line after it. A row about a whole tree gets a project of its own.
3. Run `claude -p hi` in the project folder with an empty environment, but for `PATH`, `HOME` set to a new empty folder, `ANTHROPIC_BASE_URL` set to the server, `ANTHROPIC_API_KEY` set to a made-up key, and `CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1`. So no setting, account or memory of your own plays a part, and nothing leaves the machine.
4. Look for the markers in the request the server kept. A row's file is loaded when its marker is there.

To check a newer version, repeat these steps for the recorded rows, save the answers in a new file with that version's number, and point the test at it. Each row that fails is a change in Claude Code.

## Where an `@path` is an import

| Text | Loads `x.md` |
| --- | --- |
| At the start of a line, in a sentence, a list item, a heading, a block quote or a table cell with a space before the `@` | yes |
| In `**bold**` or `*italic*` text, and in a link's text, `[see @x.md](u)` | yes, except [between `<` and `>`](#bold-text-between--and-) |
| Between two HTML tags in a paragraph, `a <b>@x.md</b>` | yes |
| In a line indented by four spaces that continues a paragraph or belongs to a list item | yes |
| In an indented code block | no |
| In a fenced code block, one that never closes included | no |
| In a code span | no, but see [the next section](#in-list-items-and-after-comments) |
| In an HTML comment | no, but see the next section |
| In an HTML block, such as the lines after `<details>`, up to the next blank line | no; [Tags](#tags) says what opens one |
| After the blank line that ends such a block | yes |
| In `<pre>`, `<script>`, `<style>` or `<textarea>`, blank lines or not | no |
| In a tag's attribute, an `<https://…>` address, an image's text, a link's address or title, or a link definition | no, but see the next section |
| On the line right below a link definition, `[docs]: https://…` | yes |
| In [frontmatter](frontmatter-readers.md#where-the-frontmatter-is), which ends at the first `---` after it opens, even inside a line | no |
| Right after a letter, `(`, `"` or another character that is not white space, as in `me@x.md`, `(@x.md)` or `详见@x.md` | no |
| Right after a mark of Markdown, such as the `**` of bold text or the end of a code span | yes |
| After a backslash, `\@x.md` | no |

In terms of [CommonMark](https://spec.commonmark.org/0.31.2/), Claude Code reads the blocks of the file, then the plain text inside each paragraph, heading and table cell. The `@` must be the first character of such a stretch of text, or follow white space in it. GitHub's additions change nothing here: neither a `|` nor `~~` before the `@` starts a stretch.

## Bold text between `<` and `>`

Marks of emphasis that stand between a `<` and the next `>` in the same paragraph close nothing, even where the two are only a comparison or an arrow. The marks are then ordinary text, right before the `@` or part of the name, so nothing is loaded.

| Text | Loads `x.md` |
| --- | --- |
| `If the diff is < 200 lines, read **@x.md** -> then review` | no |
| `If a <= b, read *@x.md* => go` | no |
| `If the diff is < 200 lines, read @x.md -> then review` | yes |
| `If the diff is < 200 lines, read **@x.md** first`, with no `>` after it | yes |
| `Use **@x.md** when a < b and c > d` | yes |
| `<b>Note</b>: read **@x.md** when c > d` | yes, because each `<` has a `>` of its own before the bold text |
| `` If `a < b`, read **@x.md** when c > d `` | yes, because the `<` is in code |

Two single backticks and `[text](address)` hide marks in the same way, even when what stands there is no code or link to Markdown, as in `see [1](page 3, **@x.md** there)`.

## Link definitions

To Claude Code a link definition is a block of its own, where CommonMark reads it as part of the paragraph it starts. So the line below one can start a block that no line below text can:

| Text | Loads `x.md` |
| --- | --- |
| `[docs]: https://e.co`, then `@x.md` | yes |
| `[docs]: https://e.co`, then `<rules>` alone on the next line, then `@x.md` | no |
| `[docs]: https://e.co`, then `@x.md` indented by four spaces | no |

What stands after the colon decides whether it is a definition, and so whether a footnote's mark breaks an import. Claude Code takes any text with no space in it for an address, code and brackets included, and all from a `<` to a `>` at the end of the line. A title in quotes or brackets may follow, over several lines, and past a blank line too unless the quotes are single. After the colon and the address it takes spaces. A tab there, or one after the address or the title that ends the line, makes the text no definition, unless Claude Code reads the tab as spaces, as it does on every line of a list item below its first, or leaves it out, as it does with white space at the very end of a list.

| The note below `Follow @x.md[^1] now.` | Loads `x.md` |
| --- | --- |
| `[^1]: A note.` or ``[^1]: Uses `mise`.`` | no, since this is no definition and `[^1]` is part of the name |
| `[^1]: https://e.co`, ``[^1]: `mise` ``, `[^1]: note)` or `[^1]: <sub>Only for v2.</sub>` | yes, since `[^1]` is a link then |
| `[^1]: https://e.co` with a tab after it or before the address | no |
| The same in a list item, on a line below the item's first | yes |
| The same on the item's first line, with a tab after it | yes in a list's last item, and no in any other |

## Tags

Prompts often hold tags of their own, such as `<rules>`, so it matters which ones hide the text below them. A tag's name can hold letters, digits, `-` and `_`.

| Text | Loads `x.md` |
| --- | --- |
| `<rules>` or `<code_style>` alone on a line, then `@x.md` | no |
| The same with a blank line after the tag | yes |
| Text, then `<rules>` alone on the next line, then `@x.md` | yes, because such a tag starts no block right below text |
| The same in a list item | no, because there it does |
| The same in a list item, below a list inside that item | yes, as outside a list |
| Text, then `<div>` or another of HTML's 62 block tags, then `@x.md` | no, unless the tag is indented |
| `<preferences>`, `<prerequisites>`, `<style-guide>`, `<scripts>` or another tag whose name starts with `pre`, `script`, `style` or `textarea`, then `@x.md` | yes, because such a tag starts no block |
| Text, then a line with a tab and nothing else, then `<rules>`, then `@x.md` | yes, because only an empty line, or one of spaces, ends a paragraph |
| `</rules>` or `<br>` alone on a line, then `@x.md` | no |
| A list item, then `</rules>` with no indentation, then `@x.md` | no, because the end tag still belongs to the item |
| `See <file_path>@x.md</file_path>` | yes |

## Lists

A list item's text starts where its first line's text does, and a line indented by four spaces more than that, after a blank line, is code. Claude Code departs from CommonMark in what it counts:

- **A tab right after the marker** adds nothing to the item's indentation: below `-<tab>text` and a blank line, `@x.md` with four spaces before it is an import, and with six it is code. On every line of an item after its first, a tab counts as four spaces.
- **Four spaces or more after the marker** end the item at the next line with less indentation than its text, so in `-    text` and then `@x.md` with four spaces before it, the second line is code. After one to three spaces, such a line goes on the text.
- **A marker with one space after it and nothing else** is text, unless it follows an item of the same list.
- **A marker with a tab after it** starts no list right below a paragraph.
- **A tab right after a quote's `>`** belongs to the mark, and what follows it is read as a line of its own. So `>`, a tab and `@x.md` is an import, and with a space before the tab it is code.
- **A tag below a quote.** With `> text`, then `<div>` indented by up to three spaces, then `@x.md`, nothing is loaded.

## In list items and after comments

Claude Code also reads the whole text of a paragraph that is directly in a list item, as written. So there an `@path` counts even in a code span, a comment in the middle of the text, a tag's attribute or a link's title, when white space comes before the `@`:

| Text | Loads `x.md` |
| --- | --- |
| ``- use ` @x.md ` `` | yes |
| `- a <!-- @x.md --> b` | yes |
| `- [a](u "see @x.md now")` | yes |
| ``- `@x.md` `` | no, because the backtick is right before the `@` |
| ``- run `npm i @x.md` `` | no, because the name then ends in a backtick |
| ``- a``, a list inside the item, then text in the item with `` ` @x.md ` `` | no |
| ``- # ` @x.md ` ``, a heading in a list item | no |
| ``- > ` @x.md ` ``, a quote in a list item | no |

This differs from the memory page, which says that import parsing skips code spans, without an exception. Noshow follows the program for a file that is there: Claude loads it, so noshow checks it too. But it never reports a missing file that only such a place names, because whoever put the path in code or in a comment did not mean it as an import.

What follows a comment on the line where the comment ends, when the comment started its line, is read as written too, and only so. `<!-- note --> @x.md` is an import, and `<!-- note --> **@x.md**` is not, because there the `**` comes right before the `@`. A second comment on that line is left out, and the text on its two sides is joined, so `<!-- a --> @x<!-- b -->.md` loads `x.md`.

## Which path it names

| Text | What Claude Code looks for |
| --- | --- |
| `@docs/a.md#setup` | `docs/a.md` |
| `@my\ notes.md` | `my notes.md` |
| `@docs\a.md` | `docs`: a backslash that is not before a space ends the path |
| `@docs\a.json,` | `docs`, too |
| `@x.md\` at the end of a line, where the backslash breaks the line | `x.md` |
| `@x.md,` and `@x.md.` and `@x.md)` | `x.md` |
| `@x.md,@y.json` and `@x.md+@y.json` | nothing, because this is one name |
| `@x.md's`, `@x.md:12` and `@x.md[^1]` | nothing, although `@x.md:` loads `x.md` |
| `@x.md。` and `@x.md"` and `@x.mdを読む` | nothing, because only white space ends a name |
| `@Makefile,` and `@package.json.` | nothing, whether or not there is a file by either name |
| `@nope/../x.md` | `x.md`, whether or not there is a folder `nope` |
| `@d//x.md` and `@x.md/` | `d/x.md` and `x.md` |

A path starts with an ASCII letter or digit, `.`, `_`, `-`, `/` or `~/`. So `@@x`, `@"x.md"`, `@(x.md` and `@é.md` are no imports, and `@./é.md` is one.

The marks that Claude Code leaves out at the end of a path are `.` `,` `;` `:` `!` `?`, and each `)`, `]` or `}` with no opening bracket in the path. It leaves them out only when the rest then ends in `.md`, in any case. For any other path that ends in such a mark it loads nothing, not even a file whose name ends in that mark.

A relative path is read from the folder of the file that holds it. When that file was reached through a symbolic link, this is the folder of the real file.

## Which files it loads

- **By name.** It loads a file whose name, as the import writes it, has no extension, such as `Makefile` or `.gitignore`, or one of the 106 extensions in `loaded_extensions`. Those are common text formats, such as `.md`, `.txt`, `.json`, `.yaml`, `.py` and `.ts`. It loads nothing for any other, such as `.png`, `.pdf`, `.mdx`, `.mdc` or `.ipynb`.
- **Not a folder.**
- **Four levels.** In a chain of imports the fourth file is loaded and the fifth is not.
- **Each file once, in order.** Claude Code reads imports depth first, in the order they appear, and expands each file once, where it first meets it. So when `CLAUDE.md` imports `@a1.md`, the start of a long chain, and then `@a4.md`, the fourth file in it, `a5.md` is never loaded; with the two lines the other way round it is. A file that Claude Code stops at does not count as met. The same goes [across the files that Claude Code loads by itself](claude-code-load-set.md#each-file-once). In a list item's paragraph, it reads the paths it finds in the whole text, as above, before those that only the plain text holds.
- **Every loaded file** is read for imports by the same rules, whatever its extension.

## Where noshow and Claude Code still differ

- **A carriage return alone** ends a line for Claude Code, and not for noshow, whose reports count lines by line feeds.
- **Broken HTML and rare nesting.** Claude Code uses a Markdown reader that departs from CommonMark in odd corners. Noshow follows Claude Code where people's files plausibly go, and CommonMark in the rest. Such a difference can go either way: noshow can miss an import, or block on one that Claude Code never reads. The next table says how often the two differ, and [#1469](https://github.com/lousy-agents/coach/issues/1469) lists the shapes known, among them:
  - A tag with no `>`, such as `<div` alone on a line. Claude Code reads what follows as HTML even after a blank line, and noshow reads its imports.
  - A code fence two or three columns deeper than its list item's text, with the code in it indented less than that text, or one four columns in below two list items on one line, such as `1.   - a`. Claude Code imports nothing from the code, and noshow reads its imports.
  - An empty `*` or `+` bullet right below a list item's text, then a line at the margin. Claude Code reads that line as a paragraph of its own, and noshow as part of the item, so noshow follows an import in its code.
  - `*emphasis*` inside bold text that starts between a `<` and a `>` and ends after it. Noshow misses an import in it.
  - More marks before an import than after it, as in `**@x.md*`. Claude Code loads nothing, and noshow follows the import.
- **More than 32 lists and quotes, one inside another.** Noshow reads what is deeper as code.

All but the last have rows in the recorded file, and the test names them.

| Generated files, each with several imports | Files | Read otherwise |
| --- | --- | --- |
| Built the way people write prompts, with tags around and inside lists | 3,981 | 0 |
| Tags, lists, quotes and code at random indentation | 3,592 | 5 |
| Comparisons, bold text, link definitions, tags, and lists with tabs and wide markers, mixed at random | 3,817 | 5 |
| Random texts of Markdown's pieces | 3,000 | 4 |
| Footnotes, link definitions, tags and underlines, mixed at random | 3,600 | 14 |
| Link definitions with tabs, CRLF and odd white space, in lists and quotes at random | 15,000 | 34 |
| Chinese, Japanese and Korean sentences and quoted phrases, with paths that touch the text | 4,000 | 6 |
| Real Markdown files with imports, tags and marks after a path put in at random | 8,000 | 14 |

In all of these, a file that Claude Code loads got a finding in 18 of the 15,000 files of tabs and odd white space, in six of the other randomly mixed files, and in no other. An earlier review by other people's texts measured the same, before later fixes, on files closer to real ones: 21 of 11,000 real Markdown files with imports and tags added (0.2%), 49 of 10,439 composed files (0.5%) and 119 of 7,896 full of tags (1.5%) were read otherwise.

## What noshow says of a file that is there and does not load

Where a file is there and the way the text is written keeps Claude Code from loading it, noshow says so for these forms:

| Text, with the file present | Finding |
| --- | --- |
| `@docs/a.md's`, `@docs/a.md。`, `see "the @docs/a.md"`, `@docs/a.md[^1]` | As for a missing file of that name: it blocks |
| `@docs/a.md,@package.json`, `@docs/a.md+@docs/b.md`, `@docs/a.md[^1],@docs/b.md`: two paths with no space between them are one name, whatever marks stand there | The same, and it says how to load both |
| Any of these where something else loads the file, such as `@docs/a.md` in another sentence | `medium`, does not block, and it says what loads the file |
| `@Makefile,`, `@Makefile's`, `@Cargo.lock,`: a name with no extension, or with one that is also a word | `low`, does not block |
| `@src/app.ts:12`, `@src/app.ts:run`: usually a reference to code | `medium`, or `low` for `@Makefile:12`, does not block |
| `(@docs/a.md)`, `详见@docs/a.md`: another character right before the `@` | `medium`, does not block |
| `<rules>`, then `@docs/style.md` on the next line, or `</rules>` and then the import | `medium`, does not block, and it says to put a blank line above the import and one below it |

A missing file gets the finding of its name after text that is surely none of it: `@docs/gone.md's`, `@docs/gone.md。` and `@docs/gone.mdを参照` ([#1487](https://github.com/lousy-agents/coach/issues/1487), [#1468](https://github.com/lousy-agents/coach/issues/1468)).

Noshow says nothing of text that can go on a file's name, as in `@docs/a.md-old`, of a full stop before a footnote's mark, as in `@docs/a.md.[^1]`, of another mark in square brackets, as in `@docs/a.md[1]`, of two paths with nothing but marks between them when neither file is there, nor of `(@Makefile)` ([#1500](https://github.com/lousy-agents/coach/issues/1500)) and `@说明.md` ([#1499](https://github.com/lousy-agents/coach/issues/1499)). It will never report an import in a comment, which is the way to switch one off.
