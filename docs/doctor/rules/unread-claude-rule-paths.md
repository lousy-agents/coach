# `doctor/unread-claude-rule-paths`

These pages describe the newest rules on `main`. A report's `spec_version` names the rules it was made with; for those, open this page at that release's tag.

A Claude Code rule says which files it is for, and Claude Code loads it for every file instead.

| | |
| --- | --- |
| Severity | `medium` |
| Blocking | no |
| Confidence | `high`, with basis `deterministic` |
| Runs when | always |

## What it checks

The rule looks at every `.md` file that Claude Code loads from a `.claude/rules/` folder. It reports one that writes a `paths` key which Claude Code does not use, because:

- the frontmatter is not valid YAML, even with the quotes that Claude Code adds itself to values such as `paths: **/*.ts`. The usual cause is a pattern without quotes in a list, as in `- **/*.ts`;
- the frontmatter is longer than 65,536 characters;
- the frontmatter is not one set of keys and values. It may be a list or plain text, or hold a `...` line with more text below it;
- `paths` holds no text, only empty items, a number, `true`, or keys of its own.

A rule with no `paths`, or with an empty one, is meant for every file and gives nothing. Neither does one whose patterns match no file.

## Why it matters

A rule about TypeScript files that loads for every file takes up room in Claude's context in each session, and its instructions apply where they should not. Claude Code says that it could not read them only when started with `--debug`.

## How to fix

- **Put double quotes around each pattern:**

  ```yaml
  paths:
    - "**/*.ts"
    - "src/**/*.{js,jsx}"
  ```

  Or write them as one text, `paths: "**/*.ts,src/**/*.{js,jsx}"`. Two texts, as in `paths: "a", "b"`, are not valid YAML.
- **If `paths` is right already:** the mistake is in another key, or a `---` inside the frontmatter, such as one in a description, ends it early.

- **If the rule is meant for every file:** remove `paths`.
- **If the frontmatter is too long:** move its text below the closing `---`.

## Source and date checked

Claude Code's [memory page](https://code.claude.com/docs/en/memory), "Path-specific rules", which says that a rule whose YAML does not parse loads as if it had no `paths`. Checked on the live page on 2026-12-26. Which YAML that is, and what else is not used, was [observed](../frontmatter-readers.md#how-it-was-observed) in Claude Code 2.1.358 on 2026-12-26.
