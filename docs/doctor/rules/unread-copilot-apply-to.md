# `doctor/unread-copilot-apply-to`

These pages describe the newest rules on `main`. A report's `spec_version` names the rules it was made with; for those, open this page at that release's tag.

A GitHub Copilot instruction file says which files it is for in a form that VS Code does not read, so no file you work on there brings the instructions in.

| | |
| --- | --- |
| Severity | `medium` |
| Blocking | no |
| Confidence | `high`, with basis `deterministic` |
| Runs when | always |

## What it checks

The rule looks at every `*.instructions.md` file in `.github/instructions/`. It reports one that writes an `applyTo` from which VS Code reads no text:

- a list, as in `applyTo: ["src/**", "test/**"]` or items on lines of their own. A pattern that starts with `[` and has no quotes is a list too;
- keys of its own, which is also what a pattern that starts with `{` and has no quotes is;
- an `applyTo` that VS Code does not find: with no space after its colon, given by a merge key, below quotes that were left open, or below a value such as `[WIP] rules`, which starts as a list and goes on as text.

A file with no `applyTo`, or with an empty one, gives nothing. Such a file is for attaching by hand.

## Why it matters

The file looks right, and VS Code does not add it when you work on the files it names. It shows no error in the chat. At most, an agent loads the instructions because their `description` fits the task. Copilot's command-line tool takes a list, at least in version 1.0.63, and Copilot on GitHub.com may too, so the same file can work in one place and not in the other.

## How to fix

Write all patterns as one text in double quotes, with commas between them:

```yaml
applyTo: "src/**,test/**"
```

Put it on a line of its own at the left margin, with a space after the colon. When it is written like that already, look at the lines above it: close every quote and bracket, and put a value that starts with a quote, `[` or `{` in quotes as a whole.

## Source and date checked

VS Code's [custom instructions page](https://code.visualstudio.com/docs/agent-customization/custom-instructions), which gives `applyTo` as one text. Checked on the live page on 2026-12-26. What VS Code does with anything else was [read in its code](../frontmatter-readers.md#how-it-was-observed), version 1.151.0, on 2026-12-26.
