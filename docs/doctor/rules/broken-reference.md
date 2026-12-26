# `doctor/broken-reference`

These pages describe the newest rules on `main`. A report's `spec_version` names the rules it was made with; for those, open this page at that release's tag.

A link in an instruction file names a path that does not exist in the repository.

| | |
| --- | --- |
| Severity | `medium` |
| Blocking | no |
| Confidence | `medium`, with basis `heuristic` |
| Runs when | always |

## What it checks

The rule reads every [instruction file doctor knows](../spec.md#which-files-are-instructions), such as `AGENTS.md`, `CLAUDE.md`, the rules under `.claude/rules/`, `.github/copilot-instructions.md`, `.github/instructions/**/*.instructions.md` and Copilot's agents, `.github/agents/*.md`. It reads a `CLAUDE.md`, an `AGENTS.md`, an `AGENTS.override.md` or a Claude Code rule even when `.gitignore` leaves it out, because the agents do. In each file, it looks at:

- Markdown links and images: `[text](target)` and `![text](target)`;
- the values of the frontmatter keys `see`, `references` and `requires` that read as a path: they hold a `/` or end in a file extension with a letter, hold no `*`, `?`, `[`, `{`, comma or space, and do not start with `@`. So `python3.11` and `@acme/skill` are left alone, while `chart.js` and `github.com/acme/tool` are read as paths.

It reports a target that is a relative path and names nothing, read from the folder of the file that holds it. Before it does, it also tries the other ways a target may be meant: without a line number (`docs/a.md:12`), with `..` applied to the text of the path, and, when symbolic links lead to the file, from the folder of each one that is an instruction file too.

It does not report a target that is:

- in a code span, a fenced or indented code block, a `<pre>`, `<script>`, `<style>` or `<textarea>` block, or an HTML comment;
- only a fragment, such as `#setup`;
- matched by an ignore rule, such as a build's output, or a folder whose whole content one matches, such as `logs` under `logs/*`;
- in a git submodule that `.gitmodules` names;
- an absolute path, a `~/` path, or an address with a scheme, such as `https:`;
- a template's placeholder, such as `${DOCS}/setup.md` or `{{ page }}.md`;
- below a folder doctor never enters, such as `node_modules`;
- outside the repository.

It does not check that a `#fragment` exists in the file it finds, and it does not read links written as `[text][label]`, or links in skills, commands, Claude subagents and documents that an instruction file points to. It does not know tables: text between a backtick in one cell and a backtick in another reads as code, and a backtick alone in a cell can make an example in the next one read as a link. [`spec.md`](../spec.md#references) has the exact rules.

## Why it matters

An agent follows the links in its instructions. When one leads nowhere, the agent misses what you meant it to read, or spends time searching for it, and nothing tells you.

## How to fix

The rule cannot tell which of these applies, so read the link first:

- **The file moved or was renamed:** correct the path. It is read from the folder of the file that holds the link, so a link in `services/api/AGENTS.md` to the root's `docs/testing.md` is `../../docs/testing.md`.
- **The file was never added:** create it.
- **The file is gone:** remove the link.
- **The path is written with `\`:** use `/`. A backslash is part of a file's name here, as it is on Linux and macOS and on GitHub.
- **The link is an example:** put it in a code span or a fenced block.
- **The file is generated:** add it to `.gitignore`, if it should not be committed.
- **The link ends in `/` and names a file:** drop the `/`, which makes the path a folder's.
- **The instruction file is a symbolic link:** its links are read from the folder of the file it leads to, and then from its own.

## Source and date checked

GitHub's [Basic writing and formatting syntax](https://docs.github.com/en/get-started/writing-on-github/getting-started-with-writing-and-formatting-on-github/basic-writing-and-formatting-syntax), "Relative links", which says that a link's path is relative to the current file. Checked against a copy dated 2026-12-21.

## What the fixture shows

The rule is tested on a fixture repository that a script in `pkg/doctor` builds with git at test time: a small web shop whose instruction files mix links that are broken with links that only look broken. Every reference carries a label with the expected answer, and the test fails on a miss and on a false alarm alike. It covers each source and each exclusion above, percent-encoded paths, a line number, and a path written with `\`, with a build folder that is there and one that is not, and folders the user may not read. The same test shows that a checker that only asks whether the written path exists would give a false alarm for each kind of exclusion.

That shows the rule handles these cases as described. It is not a measure of how often the rule is right in real repositories, because the cases were written for the test. So the rule stays non-blocking, with medium confidence.
