# How coding agents read frontmatter

Two keys at the top of an instruction file say which files it is for: `paths` in a Claude Code rule, and `applyTo` in a GitHub Copilot instruction file. Get one wrong and nothing on the screen says so. The rule loads for every file, or the instructions for none. Claude Code and VS Code read these keys with parsers that differ from each other, and in places from YAML. So noshow has a reader for each, and reads a file as the agent that loads it does. This page says what the two do and how that was checked. [`spec.md`](spec.md#frontmatter) has noshow's own rules, which follow from it.

| File | Read as |
| --- | --- |
| A `.md` file in a `.claude/rules/` folder | Claude Code 2.1.358 reads it, observed on 2026-12-26 and 2026-12-27 |
| A `*.instructions.md` file in `.github/instructions/` | VS Code 1.151.0 reads it, read in its code on 2026-12-26 |
| Any other instruction file | Claude Code reads it: where the frontmatter ends, and the keys `see`, `references` and `requires`, which only noshow reads |

## Claude Code's rules

### Where the frontmatter is

The file must start with `---`, with only white space after it up to the line's end. The frontmatter ends at the next `---`, wherever that stands: at the start of a line, after text, or inside a pattern. So a value that holds `---` cuts the frontmatter short, and `paths` below it is not read. White space after the closing `---` is dropped, and the rest of the file is the rule. With no second `---`, there is no frontmatter, and the rule is for every file. [`noshow/unread-claude-rule-paths`](rules/unread-claude-rule-paths.md) reports both where they lose a `paths`.

### YAML, and one more try

What stands between is read as YAML. When that fails, Claude Code changes the text and tries once more. It turns each tab that opens a line into two spaces, and puts double quotes around each value that:

- stands on the line of its key, where the key is at the left margin and made of ASCII letters, `-` and `_`; and
- holds one of ``{ } [ ] * & # ! | > % @ ` `` or a colon and a space; and
- is no list in brackets that YAML takes as it stands, and is not in quotes already. `[a, "b*"]` stays a list. `[**/*.ts]` looks like one, but YAML refuses the `*`, so it gets quotes and is then one text, brackets and all.

So `paths: **/*.ts` works, though it is not YAML. In a list, the same pattern does not:

```yaml
paths:
  - **/*.ts
```

A `- **/*.ts` line is no key, so nothing puts quotes around it. The whole frontmatter fails to parse, and the rule loads for every file. [`noshow/unread-claude-rule-paths`](rules/unread-claude-rule-paths.md) reports that.

The second try has effects that are easy to miss. It puts a comment into the value, so in `paths: *.ts # all of them` the pattern becomes `*.ts # all of them`, which matches nothing. A key that a tab stands before gets no quotes.

In files with CR LF line ends the second try is more careful. It puts quotes around a value only where they change nothing but the error, as in `paths: **/*.ts` or `description: Use when: x`. Over any other value that would need them, such as one with a comment, an anchor or a tag, it gives up, and the rule loads for every file. It also gives up when the frontmatter writes `<<:` anywhere.

### What `paths` gives

| `paths` | The rule is for |
| --- | --- |
| Text | the files its patterns name |
| A list | the files the patterns in its text items name; a list inside the list is read the same way; numbers, `true`, empty items and keys are skipped |
| Missing, empty or null, or an empty list | every file |
| A number, `true`, keys of its own, or a list with no text in it | every file, which nobody means: noshow reports it |

Each text is split at its commas, but not inside braces. Then braces are written out, so `src/*.{ts,tsx}` gives two patterns, and braces inside braces work too. At most 1,000 patterns and about 262,000 characters are written out for one rule. A pattern that would take more stays as it is, braces and all. The memory page gives the second number as 4 MiB, which is not what 2.1.358 does. Last, a `/**` at the end of a pattern is cut, since the folder's name alone matches everything in it. When all patterns are `**`, the rule is for every file.

### Patterns that match nothing

What is left is compared with a file's path from the folder that holds `.claude`, by the rules of a `.gitignore`. These patterns came out of the steps above in a form that matched none of the files they were meant for, in every file recorded with them:

- the last one of a list that was put in quotes as a whole, which keeps a bracket: `**/*.tsx]` of `[**/*.ts, **/*.tsx]`. Those in between work;
- the first one of such a list, `[**/*.ts`, in most cases. The bracket opens a class that goes on to the first star or question mark, so the characters in between match in any order and number. With no letter there, nothing matches. `[tests/*.py` matches only names made of those letters, such as `tests/test.py`. `[src/*` still matches the folder `src`, and with it all files there, unless a dash in the name makes a range, as in `my-app`. `[**` still matches every file, and `[Rr]eadme.md` works in a list and out of one;
- one with a quote around it that does not go around the whole text, as the second in `**/*.ts, "**/*.js"`;
- one with a comment, a line end or a curly quote in it;
- one that starts with `./`, or that holds a folder named `..` anywhere, even when it comes back down;
- several patterns with a space between them, which are one: `**/*.ts **/*.tsx`.

[`noshow/unmatchable-claude-rule-paths`](rules/unmatchable-claude-rule-paths.md) reports them. A space or a `#` can also be part of a name. `**/Sprint #4/*.md`, `**/Screenshot *.png` and `"* *.md"` work, and noshow says nothing of them. When Claude Code takes a comment into a pattern, what follows a comma in the comment is a pattern of its own.

A key given twice counts the last time. Anchors, aliases and merge keys work as in YAML, up to a point: frontmatter whose aliases stand for much text is not read at all. How much is not known. Noshow reads up to 10 aliases in frontmatter of up to 512 bytes, which Claude Code always read, and says that it cannot tell beyond that.

Frontmatter longer than 65,536 characters is not read, and the rule loads for every file. Characters are counted as JavaScript counts them, so most emoji count as two.

## VS Code's instruction files

### Where the frontmatter is

The first line and the closing line hold `---` and nothing else but white space. A `---` inside a line closes nothing. With no closing line, the frontmatter goes on to the end of the file, and VS Code still reads `applyTo` from it.

### A language of its own

VS Code does not use a YAML parser here. It has a reader of its own for a language that looks like YAML and is simpler. It never refuses a file: it takes what it does not know for text, or skips it.

| Text | VS Code reads | YAML reads |
| --- | --- | --- |
| `applyTo: **/*.ts` | `**/*.ts` | an error: `*` starts an alias |
| `applyTo: &x src/**` | `&x src/**` | `src/**` |
| `applyTo: !!str src/**` | `!!str src/**` | `src/**` |
| `applyTo: 5` | `5` | a number |
| `applyTo: a`, then `applyTo: b` | `a`, the first | an error, or `b` in many parsers |
| `<<: *shared` | a key named `<<` | the keys of `shared` |

### What `applyTo` gives

Only text counts. VS Code splits it at commas and applies the file to what the patterns match. A list, as in `applyTo: ["src/**", "test/**"]`, or keys below `applyTo` count as no `applyTo` at all, so no file you work on in VS Code brings the instructions in. An agent may still load them when their `description` fits the task. [`noshow/unread-copilot-apply-to`](rules/unread-copilot-apply-to.md) reports that. It also reports an `applyTo` that VS Code does not see, for example because quotes were left open in the line above. After a text in quotes it drops the rest of the line, so `applyTo: "**/*.ts", "**/*.js"` gives the first pattern only.

Copilot also reads these files on GitHub.com and in its command-line tool, and no page says how either parses them. GitHub.com's code is not public. The command-line tool has a reader of its own. Version 1.0.63, most of whose program is JavaScript that can be read (on 2026-12-26), first asks for YAML, and takes a list as well as a text from it. When the YAML does not parse, it searches for a line that starts with `applyTo:` and a space or a tab, with nothing before the key. So that version finds `applyTo: **/*.ts` that way; what newer ones do is not known. So where VS Code reads an `applyTo` and a YAML parser would read something else, or nothing, noshow cannot promise that they all read the same. [`noshow/ambiguous-copilot-apply-to`](rules/ambiguous-copilot-apply-to.md) reports that. One text in double quotes, as in `applyTo: "**/*.ts,**/*.tsx"`, reads the same everywhere.

## How it was observed

**Claude Code.** 948 rule files are recorded in [`rules-2.1.358.json`](../../pkg/noshow/testdata/claude-code/rules-2.1.358.json), each with the files that made Claude Code load it. They were observed [in the same way as the imports](claude-code-imports.md#how-it-was-observed), from the request that Claude Code sends to a server on the same machine. Here the server's first answers ask Claude Code to read files, and the next request shows which rules each file brought in. A test holds noshow to every row. It allows noshow to say that it cannot tell for a few rows with aliases, with a value that starts with a comma, or with 48 lists inside each other.

**VS Code.** 142 files are recorded in [`instructions-1.151.0.json`](../../pkg/noshow/testdata/vs-code/instructions-1.151.0.json), each with the `applyTo` that VS Code's own code gives. The code that reads these files was taken out of the published 1.151.0 program and run on each text. A test holds noshow to every row.

**The parsers.** The tests of the two readers, and of the package that reads YAML for them, hold about 1,330 more recorded readings of generated texts: from Bun 1.5.0, whose YAML parser is the one inside Claude Code, from a copy of Claude Code's way written after what was observed, and from VS Code's code.

No test, and no CI job, runs Claude Code, Bun or VS Code or needs one installed. To check a newer version, record the same rows with it, point the test at them, and see which fail.

## Where noshow still differs

These are the places we know. Noshow either says that it cannot tell or differs in text that people hardly write.

- **Aliases beyond the numbers above, a value that starts with a comma, and deep nesting:** lists or keys more than 1,000 deep, or more than 16 deep where the innermost is in brackets or braces. A deeper one could hold up the parser for seconds. The report has a `frontmatter-unparsed` notice and is not complete.
- **A line end inside quotes, in a file with CR LF line ends.** A pattern written over two lines gets another character at the break. Neither names a file.
- **YAML and escapes that hardly anyone writes.** Examples are a `? key` on the line below plain text, and `\x` in double quotes with a space where a digit should be.
- **Some odd values in a file with CR LF line ends** that needs the second try, such as a pattern that starts with `!` and has a comma after it. Noshow then says that the rule loads for every file, and it does not.
- **Braces right at the limits.** For a pattern whose results come within a few of 1,000, or of 262,000 characters, noshow may write out braces that Claude Code leaves, or the other way round.
- **A pattern is not compared with the files.** Noshow does not check that a pattern names a file that exists. It reports the shapes [above](#patterns-that-match-nothing) and no others. `src/** docs/**`, a whole list in quotes such as `"[**/*.ts, **/*.tsx]"`, `**/*.ts #1`, and `photos [2024/**`, whose bracket nothing closes, match nothing in Claude Code either and give nothing.
- **A blank line before the first `---`.** Claude Code then finds no frontmatter and loads the rule for every file. Noshow reads it the same way and does not report it.
- **A key with another name in frontmatter that does not parse,** such as `globs: **/*.ts` in a list. Claude Code loads the rule for every file, and noshow does not report it.
