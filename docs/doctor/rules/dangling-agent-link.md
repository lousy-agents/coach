# `doctor/dangling-agent-link`

These pages describe the newest rules on `main`. A report's `spec_version` names the rules it was made with; for those, open this page at that release's tag.

A file or folder that a coding agent would load instructions from is a symbolic link that leads to nothing.

| | |
| --- | --- |
| Severity | `high`; `medium` where another checkout may have what is missing, or the loss depends on more than the link |
| Blocking | yes; no when the severity is `medium` |
| Confidence | `high`, with basis `deterministic`; `medium`, with basis `heuristic`, where the loss depends on more than the link |
| Runs when | always |

## What it checks

Some repositories keep one file of instructions, or one folder of them, and make symbolic links to it. The rule reports such a link when nothing is where it leads, or when it leads in a circle:

| The link | Who loads nothing from it |
| --- | --- |
| `CLAUDE.md` or `CLAUDE.local.md`, in any folder | Claude Code |
| A `.md` file in `.claude/rules/` or below it, and the folder itself, in any folder | Claude Code |
| `.claude`, in any folder; `.claude/settings.json`; the folders `.claude/commands`, `.claude/agents` and `.claude/hooks`, and a `.md` file in the first two or below them | Claude Code |
| `AGENTS.md`, in any folder | OpenAI Codex and GitHub Copilot, and Claude Code where it reads an `AGENTS.md` |
| `AGENTS.override.md`, in any folder; `.codex-plugin` | OpenAI Codex |
| `GEMINI.md` | Gemini CLI and GitHub Copilot |
| `.github`; `.github/copilot-instructions.md`; the folders `.github/instructions`, `.github/agents` and `.github/hooks`, and the `.instructions.md`, `.md` and `.json` files that Copilot loads from them | GitHub Copilot |
| `.pi`; `.pi/prompts` and a `.md` file in it | Pi |
| A folder of skills, and the `SKILL.md` of a skill: in `.claude/skills` in any folder, `.github/skills`, `.agents/skills` and `.pi/skills`. In `.claude/skills` only `<name>/SKILL.md` counts, since Claude Code looks for no other | The agents that load skills from there |

These only warn, since the link may lead to something in another checkout of the same commit, and a build should not pass for the author of a link and fail for everyone else:

- **Git ignores the link itself**, such as a personal `CLAUDE.local.md`.
- **Git ignores what the link leads to**, such as a file that each person supplies or a build step makes.
- **The link leads into a git submodule that is not checked out**, or into one inside another submodule, whose folder is empty or not there. In one that is checked out, a missing file blocks.

Two more kinds only warn, because the loss depends on more than the link:

- **`AGENTS.MD` and `agents.md`.** Where the file system ignores case, as on macOS and Windows, such a file is the `AGENTS.md`. Elsewhere no agent looks for it.
- **A link in `.claude/rules/` whose name does not end in `.md`.** It may have led to a folder of rules, or to a file that is no rule.

A folder that several links lead to, such as one folder of skills for two agents, gives the link in it one path for each. The finding is at the first path where the link blocks, or at the first of all when it blocks at none, and lists the others in `related_locations`.

It gives no finding, and what the report says instead, in these cases:

- **`claudeMdExcludes` in the repository's `.claude/settings.json` names a `CLAUDE.md`, a `CLAUDE.local.md` or a rule.** Claude Code would not load it anyway. An `excluded-agent-file` notice says so. An `AGENTS.md` is reported all the same, because other agents read it, and so is a folder.
- **The link leads out of the repository.** Doctor does not look there. A `symlink-outside-root` notice says so, and the report is not complete.
- **The link is another file or folder that an agent uses**: a skill's own folder or a file beside its `SKILL.md`, a script in `.claude/hooks`, `.claude/settings.local.json`, a file in `.codex-plugin`, or a folder such as `.codex` or `.gemini`. A `symlink-unresolved` notice says so, and the report is not complete ([#1496](https://github.com/lousy-agents/coach/issues/1496)).

## Why it matters

The agent loads nothing from the link and does not say so. All the instructions are missing, not only one import. Beside a `CLAUDE.md` that leads to nothing, Claude Code reads an `AGENTS.md` if there is one, but whoever made the link meant it to have the other file. A settings file that is not there stops nothing that its deny rules and hooks were to stop. The rule is blocking because that is a fact and not a judgment, and it holds in every checkout unless git says otherwise.

## How to fix

- **The file or folder moved or was renamed:** make the link lead to it. The path in a link is read from the folder that holds the link.
- **It was never added to git:** add it.
- **Git ignores what the link leads to:** create the file or folder, or make the link lead to one that git tracks.
- **Git ignores the link itself:** point it at something that exists, or remove it.
- **It is in a git submodule:** check the submodule out, with `git submodule update --init --recursive` or, for `actions/checkout`, with `submodules: recursive`. Or make the link lead to a file outside it.
- **The instructions are gone for good:** remove the link.
- Do not add an empty file only to clear the finding. The agent would still lack the instructions.

## Source and date checked

Claude Code's [memory page](https://code.claude.com/docs/en/memory), which says where Claude Code looks for a `CLAUDE.md` and for rules, and that they can be symbolic links. It does not say what happens when the link leads nowhere. Checked on the live page on 2026-12-26, and [observed](../claude-code-load-set.md#when-agentsmd-is-loaded) for a `CLAUDE.md` in Claude Code 2.1.358 on the same day.
