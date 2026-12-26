# `doctor/external-claude-import`

These pages describe the newest rules on `main`. A report's `spec_version` names the rules it was made with; for those, open this page at that release's tag.

A Claude Code `@import` names a file outside the repository.

| | |
| --- | --- |
| Severity | `medium` |
| Blocking | no |
| Confidence | `high`, with basis `deterministic` |
| Runs when | `claude` is in use |

## What it checks

The rule looks at the same imports as [`doctor/malformed-claude-import`](malformed-claude-import.md). It reports one whose path:

- starts with `~/`, the home folder;
- is absolute, such as `/etc/team/rules.md` or `C:/team/rules.md`, even when it leads back into the repository;
- has enough `..` in it to leave the repository;
- goes through a symbolic link that leads out of the repository.

A comma or another mark right after such a path becomes part of the file's name, unless the name ends in `.md`, so Claude Code loads nothing for it even once the import is approved. The finding then says so.

Doctor never reads such a file, so it cannot say whether the file exists or what it imports. Today, the report can be complete all the same. That is due to change before the first release ([#1462](https://github.com/lousy-agents/coach/issues/1462)): an import that leads outside will make the report incomplete.

The rule reports an import wherever it stands in the text, when it is clearly a path: it starts with `~/`, `./` or `../`, or ends in the extension of a text file that Claude Code loads, such as `.md`. So it leaves out `use @/components` and `@/etc/hosts`, which have no such extension.

Many web projects write `@/` for their own source folder, as in `@/components/ui/button.tsx`. Claude Code reads that as an absolute path, so the rule reports it. It is due to be told apart from an absolute path before the first release ([#1462](https://github.com/lousy-agents/coach/issues/1462)).

## Why it matters

Claude Code loads such a file only after someone approves the project's external imports, once, in an interactive session. For an import in a `CLAUDE.md` it asks. For one in an `AGENTS.md` it does not ask, and leaves the file out unless the project's external imports were approved before. Anyone who has not approved them, and anyone whose machine does not have the file, works without those instructions.

An absolute path that leads back into the repository needs no approval, because the file is not outside. But it works only on machines that keep the repository in that same folder.

## How to fix

- **A mark follows the path:** put a space right after the path.
- **The whole team needs the file:** move it into the repository and import it by a relative path.
- **The path is absolute and leads into the repository:** write it as a relative path.
- **It is a path alias, such as `@/components/ui/button.tsx`, or no import:** put it in a code span whose backticks touch it. To load the file, import it by a relative path.
- **The import is personal, such as `@~/.claude/my-project-instructions.md`:** put it in `CLAUDE.local.md` and add that file to `.gitignore`. Claude Code's documentation suggests this for personal instructions. Doctor does not read ignored files today, so it then reports nothing. That is due to change before the first release ([#1462](https://github.com/lousy-agents/coach/issues/1462)): doctor will read an ignored `CLAUDE.local.md`, as Claude Code does, and report the import there. The finding does not block.

  Take care when the project relies on an `AGENTS.md` and has no `CLAUDE.md`. Claude Code then stops reading `AGENTS.md` for anyone who adds a `CLAUDE.local.md`, and on that machine doctor stops checking the imports in it. To keep it, import it with `@AGENTS.md` in the `CLAUDE.local.md`, or set Claude Code's project instructions to `claude-md-and-agents-md`.
- **Each person is meant to have their own copy:** keep the import. The rule does not block.

## Source and date checked

Claude Code's [memory page](https://code.claude.com/docs/en/memory), "Import additional files", which says that an import that resolves outside the working directory is external and needs approval, and "Where AGENTS.md differs from CLAUDE.md". Checked on the live page on 2026-12-25.
