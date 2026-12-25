# `doctor/missing-agents-md`

These pages describe the newest rules on `main`. A report's `spec_version` names the rules it was made with; for those, open this page at that release's tag.

The repository uses OpenAI Codex and has no `AGENTS.md` in its root.

| | |
| --- | --- |
| Severity | `high` |
| Blocking | no |
| Confidence | `high`, with basis `deterministic` |
| Runs when | `codex` is in use |

## What it checks

Codex is in use when the repository holds a file that belongs to it: a file under `.codex/` or `.codex-plugin/`, or an `AGENTS.override.md` in any folder. A skill under `.agents/skills/`, which other agents read too, does not count.

The rule then reports one finding when the root has neither `AGENTS.md` nor `AGENTS.override.md`, in exactly this spelling. It does so even when a folder below the root has an `AGENTS.md`. Today, a file that `.gitignore` leaves out does not count. When some folder could not be read, the rule gives no finding.

Codex can be set to read other file names as well (`project_doc_fallback_filenames`). Doctor does not read that setting.

How doctor treats ignored files is due to change before the first release, and so is the wording of this finding ([#1462](https://github.com/lousy-agents/coach/issues/1462)). It will say that Codex started in the root finds no `AGENTS.md`, because Codex also reads one in the folder it is started in.

## Why it matters

Codex reads instructions from the root down to the folder it works in. With none in the root, a session that starts there gets nothing from the repository about its commands, layout or conventions. The rule does not block, because a repository may do this on purpose, and because Codex may change which files it reads.

## How to fix

- Add an `AGENTS.md` in the root. Claude Code and several Copilot features read it too.
- If the setting above names another file, you can leave the finding.

## Source and date checked

The Codex guide to [`AGENTS.md`](https://learn.chatgpt.com/docs/agent-configuration/agents-md), which says that Codex reads `AGENTS.override.md` or `AGENTS.md` in each folder from the project's root down. Checked on the live page on 2026-12-20.
