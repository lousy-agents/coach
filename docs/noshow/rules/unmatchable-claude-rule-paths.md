# `noshow/unmatchable-claude-rule-paths`

These pages describe the newest rules on `main`. A report's `spec_version` names the rules it was made with; for those, open this page at that release's tag.

A pattern in the `paths` of a Claude Code rule matches none, or hardly any, of the files it is meant for, so the rule is missing when it is needed.

| | |
| --- | --- |
| Severity | `medium` |
| Blocking | no |
| Confidence | `high`, with basis `deterministic`; `medium`, with basis `heuristic`, for several patterns with a space between them |
| Runs when | always |

## What it checks

The rule looks at each pattern in the `paths` of every `.md` file that Claude Code loads from a `.claude/rules/` folder. It reports one whose text alone shows that it cannot work:

| Written | What Claude Code looks for |
| --- | --- |
| `paths: [**/*.ts, **/*.tsx]` | `[**/*.ts` and `**/*.tsx]`, since YAML cannot read this list and the brackets stay in the patterns |
| `paths: **/*.ts # all of them` | `**/*.ts # all of them`, comment included |
| `paths: “**/*.ts”` | a name with curly quotes in it, since only straight quotes are quotes in YAML |
| `paths: "./src/**"` | a path that starts with `./`, which none does |
| `paths: "../src/**"` | a path outside the folder that holds `.claude`, where the rule never applies. The same goes for `src/../lib/**` |
| `paths: **/*.ts, "**/*.js"` | `**/*.ts` and `"**/*.js"`, since the two are one text and the quotes stay in the pattern |
| `paths: \|` with `src/**` and `lib/**` on lines of their own | one pattern with a line end in it |
| `paths: "**/*.ts **/*.tsx"` | one pattern with a space in it |

Each finding names the pattern and says what is left of the rule: it still loads for its other patterns, it loads for few files if for any, or it never loads. Few files are left where a bracket or a comment turns into a pattern of its own. `[tests/*.py` matches `tests/test.py` and not `tests/helpers.py`, and in `**/*.ts # TypeScript, React` the word after the comma is a pattern for files named `React`. A pattern that is written in one piece, such as `“src/*.{ts,tsx}”`, gives one finding, also where its braces make it several.

Some patterns look like these and work, so the rule leaves them alone: a class such as `[jt]s`, a `#` in a name such as `**/Sprint #4/*.md`, a name with a space in it such as `**/Screenshot *.png`, a folder with curly quotes around its whole name, or the first pattern of a list in brackets when it is a folder and a star, as in `[src/*, **/*.md]`. The bracket does not break that one, only the last. It does not compare patterns with the files in the repository. One that is well written and names no file today gives nothing.

## Why it matters

Claude Code gives no message about such a pattern. The rule is in the repository, looks right to anyone who reads it, and Claude never sees it.

## How to fix

Write each pattern in straight double quotes, from the folder that holds `.claude`, with no `./` or `../` in front:

```yaml
paths: ["src/**", "**/*.ts"]
```

Put a comment after the closing bracket, or on a line of its own. A rule for files outside the folder that holds `.claude` goes into the `.claude/rules/` of a folder that holds them.

## Source and date checked

Claude Code's [memory page](https://code.claude.com/docs/en/memory), "Path-specific rules", whose examples put double quotes around each pattern. Checked on the live page on 2026-12-27. What it loads the rule for was [observed](../frontmatter-readers.md#how-it-was-observed) in Claude Code 2.1.358 on 2026-12-27.
