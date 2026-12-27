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
| `.claude`, in any folder; `.claude/settings.json` and `.claude/settings.local.json`; the folders `.claude/commands`, `.claude/agents` and `.claude/hooks`, and a `.md` file in the first two or below them | Claude Code |
| A script or another file anywhere in `.claude`, or a folder there, that a hook in `.claude/settings.json` [uses](../claude-code-load-set.md#hooks) | Claude Code |
| The folder `.claude/skills`, a skill's folder `.claude/skills/<name>` and its `SKILL.md`, in any folder | Claude Code |
| Elsewhere in `.claude/skills` in the repository's root: `.claude/skills/SKILL.md`, and a skill's folder and its `SKILL.md` at any depth, such as `.claude/skills/office/pdf` | GitHub Copilot CLI. Claude Code does not look there |
| `AGENTS.md`, in any folder | OpenAI Codex and GitHub Copilot, and Claude Code where it reads an `AGENTS.md` |
| `agents.md` or `AGENTS.MD` in the repository's root, when no other file there has the name `AGENTS.md`, in any of these spellings or as `Agents.md` | GitHub Copilot CLI |
| `AGENTS.override.md`, in any folder; `.codex` and `.codex/config.toml` | OpenAI Codex |
| `GEMINI.md` | Gemini CLI and GitHub Copilot |
| `.gemini` and `.gemini/settings.json` | Gemini CLI |
| `.github`; `.github/copilot-instructions.md`; the folders `.github/instructions`, `.github/agents` and `.github/hooks`, the `.instructions.md` files in the first, and the `.md` and `.json` files in the other two, all at any depth. A hidden agent or hook, or one in a hidden folder, only warns | GitHub Copilot |
| `.agents`; the folder of skills in `.github/skills`, `.agents/skills` and `.pi/skills`, a skill's folder in it, and a `SKILL.md`, both at any depth | The agents that load skills from there |
| A `.md` file right in `.pi/skills`, which is a skill of its own | Pi |
| `.pi`; `.pi/settings.json`; `.pi/prompts` and a `.md` file in it | Pi |

Below a folder that has a `SKILL.md`, and in one whose name starts with a dot, Copilot and Pi look for no other skill, so a link there only warns. It also warns in `.agents/skills`, where Codex does look below another skill. The exception is the `SKILL.md` right in `.claude/skills/<name>`, which Claude Code loads whatever the name.

These only warn, since the link may lead to something in another checkout of the same commit, and a build should not pass for the author of a link and fail for everyone else:

- **Git ignores the link itself**, such as a personal `CLAUDE.local.md`. This is so for what Claude Code or Codex loads by its name whatever git says: a `CLAUDE.md`, a `CLAUDE.local.md`, an `AGENTS.md`, a rule and `.claude` itself. Any other link that git ignores, such as `.claude/skills/pdf`, gets no finding, only an `ignored-agent-file` notice.
- **Git ignores what the link leads to**, such as a file that each person supplies or a build step makes.
- **Doctor could not tell** whether git ignores either. A notice in the report says why.
- **The link leads into a git submodule that is not checked out**, or into one inside another submodule, whose folder is empty or not there. In one that is checked out, a missing file blocks.

These only warn too, because the loss depends on more than the link:

- **`AGENTS.MD` and `agents.md` in a folder below the root, or beside an `AGENTS.md`.** GitHub Copilot CLI reads such a file on every system, but only when it has no `AGENTS.md` to read beside it. For the other agents it is the `AGENTS.md` only where the file system ignores case, as on macOS and Windows. The exception is `agents.md` as the name of a rule, a command or an agent, such as `.claude/rules/agents.md`, which blocks like any other.
- **A link in `.claude/rules/`, `.claude/commands/`, `.claude/agents/` or `.github/instructions/` whose name is not one that the agent loads there.** It may have led to a folder of such files, or to a file that is none.
- **A link among the skills whose name looks like a file's, such as `.claude/skills/pdf.md`.** An agent loads a skill from it only when it leads to the skill's folder. In `.pi/skills` a `.md` file is a skill of its own, so there it blocks.
- **`.codex-plugin` and `.codex-plugin/plugin.json`.** They matter only to someone who installs the repository as a plugin of Codex.
- **`.hermes.md` and `HERMES.md`, for Hermes Agent, and `crushrc`, `.crushrc`, `crush.json` and `.crush.json`, for Crush.** Only the documentation of these two was read. Hermes may read an `AGENTS.md` or a `CLAUDE.md` in place of its own file, and Crush runs with no settings too.
- **Another file or folder that an agent may use**: one beside a `SKILL.md`, a script that no hook in `.claude/settings.json` uses, or any other file in `.claude`, `.codex`, `.codex-plugin`, `.gemini`, `.pi`, `.github/agents` or `.github/hooks`. No agent loads it by its name, but a skill, a hook or a setting may ask for it.

A folder that several links lead to, such as one folder of skills for two agents, gives the link in it one path for each. The finding is at the first path where the link blocks, or at the first of all when it blocks at none, and lists the others in `related_locations`.

It gives no finding, and what the report says instead, in these cases:

- **`claudeMdExcludes` in the repository's `.claude/settings.json` names a `CLAUDE.md`, a `CLAUDE.local.md` or a rule.** Claude Code would not load it anyway. An `excluded-agent-file` notice says so. An `AGENTS.md` is reported all the same, because other agents read it, and so is a folder.
- **The link leads out of the repository.** Doctor does not look there. A `symlink-outside-root` notice says so, and the report is not complete.

An agent also comes to such a link by way of a link that leads back up. With `.claude/skills/up -> ../..`, the repository's root is the folder of a skill, so a `SKILL.md` there that leads to nothing blocks, at `.claude/skills/up/SKILL.md`.

## Why it matters

The agent loads nothing from the link and does not say so. Only GitHub Copilot reports it, and only for a file in `.github/hooks`. All the instructions are missing, not only one import. Beside a `CLAUDE.md` that leads to nothing, Claude Code reads an `AGENTS.md` if there is one, but whoever made the link meant it to have the other file. A settings file that is not there stops nothing that its deny rules and hooks were to stop, and neither does a hook whose script is not there: Claude Code goes on and says nothing. The rule is blocking because that is a fact and not a judgment, and it holds in every checkout unless git says otherwise.

## How to fix

- **The file or folder moved or was renamed:** make the link lead to it. The path in a link is read from the folder that holds the link.
- **It was never added to git:** add it.
- **Git ignores what the link leads to:** create the file or folder, or make the link lead to one that git tracks.
- **Git ignores the link itself:** point it at something that exists, or remove it.
- **Doctor could not tell** whether git ignores either: check with `git check-ignore`, then do as the line that fits says.
- **It is in a git submodule:** check the submodule out, with `git submodule update --init --recursive` or, for `actions/checkout`, with `submodules: recursive`. Or make the link lead to a file outside it.
- **The instructions are gone for good:** remove the link.
- **A hook uses the link:** put the script back. If it is gone for good, remove the hook as well as the link. With the link alone gone, the finding is gone too, and the hook still stops nothing.
- Do not add an empty file only to clear the finding. The agent would still lack the instructions.

## Source and date checked

Claude Code's [memory page](https://code.claude.com/docs/en/memory) says where Claude Code looks for a `CLAUDE.md` and for rules, and that they can be symbolic links. It does not say what happens when the link leads nowhere. Checked on the live page on 2026-12-26, and [observed](../claude-code-load-set.md#when-agentsmd-is-loaded) for a `CLAUDE.md` in Claude Code 2.1.358 on the same day.

Where the other places come from, on 2026-12-27:

| Agent | How it was checked |
| --- | --- |
| Claude Code 2.1.358, OpenAI Codex 0.180.0, GitHub Copilot CLI 1.0.129, Pi 0.73.1 | The program was run on small repositories, against a server on the same machine |
| Gemini CLI, Hermes Agent, Crush | Only their documentation was read |

This is how deep the ones that were run look for a skill. Of these, only Claude Code looks in a hidden folder, and only in one right in `.claude/skills`.

| Agent | Looks in | How deep | Below another skill |
| --- | --- | --- | --- |
| Claude Code | `.claude/skills`, in any folder | `<name>/SKILL.md` only | no |
| GitHub Copilot CLI | `.github/skills`, `.agents/skills` and `.claude/skills`, in the root | at any depth: 13 folders down were run | no |
| Pi | `.pi/skills` and `.agents/skills`, and a `.md` file right in `.pi/skills` | at any depth: 13 folders down were run | no |
| OpenAI Codex | `.agents/skills` | six folders | yes |

Codex loads no `SKILL.md` that is itself a link to a file, even one that leads somewhere, so for a `SKILL.md` in `.agents/skills`, and for a folder deeper there than its name, the rule names the other agents that read it.
