# `doctor/missing-claude-md`

These pages describe the newest rules on `main`. A report's `spec_version` names the rules it was made with; for those, open this page at that release's tag.

The repository uses Claude Code and has no instructions for it.

| | |
| --- | --- |
| Severity | `high` |
| Blocking | no |
| Confidence | `high`, with basis `deterministic` |
| Runs when | `claude` is in use |

## What it checks

Claude Code is in use when the repository holds a file that belongs to it, such as `.claude/settings.json`, a skill or a subagent. The rule then looks for any of these, and reports one finding when it finds none:

- a `CLAUDE.md`, `CLAUDE.local.md` or `AGENTS.md`, in the root or in any folder below it;
- `.claude/CLAUDE.md`;
- a file under `.claude/rules/`.

A file that `.gitignore` leaves out does not count, although Claude Code reads it, because no other clone has it. When such a file is there, the finding says so, and to ask the person whose file it is before anyone changes it or adds it to git. When one of these, or a folder that could hold one, is a link out of the repository or could not be read, the rule gives no finding, because the instructions may be there. That goes for a link that `claudeMdExcludes` names, too. A link elsewhere, such as at `.codex/config.toml`, makes no difference.

## Why it matters

Someone set up Claude Code here, and yet Claude starts each session with nothing from the repository about its commands, layout or conventions. The rule does not block, because a repository may do this on purpose, and because Claude Code may change which files it reads.

## How to fix

- Add a `CLAUDE.md` in the root. Claude Code's `/init` command writes a first version.
- Or add an `AGENTS.md`, if you use other coding agents too. Claude Code reads it when there is no `CLAUDE.md`.

## Source and date checked

Claude Code's [memory page](https://code.claude.com/docs/en/memory), which lists where project instructions live and says when Claude Code reads an `AGENTS.md`. Checked on the live page on 2026-12-20.
