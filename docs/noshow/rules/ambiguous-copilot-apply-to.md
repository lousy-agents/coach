# `noshow/ambiguous-copilot-apply-to`

These pages describe the newest rules on `main`. A report's `spec_version` names the rules it was made with; for those, open this page at that release's tag.

VS Code reads which files a GitHub Copilot instruction file is for, but a YAML parser would read something else, or nothing.

| | |
| --- | --- |
| Severity | `medium`; `low` where a pattern that starts with `*` and has no quotes is all that is wrong |
| Blocking | no |
| Confidence | `medium`, with basis `heuristic` |
| Runs when | always |

## What it checks

The rule looks at every `*.instructions.md` file in `.github/instructions/` whose `applyTo` VS Code reads. It reports one where:

- the frontmatter is not valid YAML. The usual cause is a pattern that starts with `*` and has no quotes, as in `applyTo: **/*.ts`. A key given twice counts too. So does text after the closing quote, as in `applyTo: "**/*.ts", "**/*.js"`, where VS Code reads the first pattern and drops the rest;
- YAML reads another value: with an anchor, an alias, a tag, or a value such as `5` or `true`, which YAML does not take for text;
- no line of `---` closes the frontmatter.

Frontmatter longer than 65,536 characters is not compared, nor is any that noshow's YAML parser cannot read, such as lists more than 16 deep in brackets.

## Why it matters

Copilot reads the same file in VS Code, on GitHub.com and in its command-line tool. VS Code has a reader of its own, no page says how the others read the file, and [what is known](../frontmatter-readers.md#what-applyto-gives) is that they differ. Where a file is valid for one parser and not for another, the instructions may apply in one place and be missing in the next, with no message. Noshow cannot see what the others do, so the confidence is `medium`.

A pattern that starts with `*` and has no quotes, as in `applyTo: **/*.ts`, is common, and Copilot's command-line tool is known to read it as VS Code does, in version 1.0.63. Only GitHub.com's reader is not known there, so when nothing else is wrong the finding is `low`.

## How to fix

Put the value in double quotes, which reads the same everywhere:

```yaml
applyTo: "**/*.ts"
```

Write it out, with no anchor, alias or tag, give each key once, and close the frontmatter with a line of `---`. When the `applyTo` line is right already, the mistake is in another line, such as a backslash written once in double quotes.

## Source and date checked

VS Code's [custom instructions page](https://code.visualstudio.com/docs/agent-customization/custom-instructions), whose examples put quotes around `applyTo`. Checked on the live page on 2026-12-26. How VS Code reads the rest was [read in its code](../frontmatter-readers.md#how-it-was-observed), version 1.151.0, on 2026-12-26.
