# `doctor/missing-copilot-instructions`

These pages describe the newest rules on `main`. A report's `spec_version` names the rules it was made with; for those, open this page at that release's tag.

The repository uses GitHub Copilot and has no `.github/copilot-instructions.md`.

| | |
| --- | --- |
| Severity | `medium` |
| Blocking | no |
| Confidence | `high`, with basis `deterministic` |
| Runs when | `copilot` is in use |

## What it checks

Copilot is in use when the repository holds a file that belongs to it: an instruction file under `.github/instructions/`, or a file under `.github/agents/`, `.github/skills/` or `.github/hooks/`. A shared file, such as `AGENTS.md` or a skill under `.agents/skills/`, does not count, and doctor cannot see whether people use Copilot without such files.

The rule then reports one finding when `.github/copilot-instructions.md` is not there. It does so even when the repository has an `AGENTS.md`. A file that `.gitignore` leaves out does not count, because no other clone has it. When such a file is there, the finding says so, and to ask the person whose file it is before anyone changes it or adds it to git. When the file, or the `.github` folder, is a link out of the repository or could not be read, the rule gives no finding.

## Why it matters

`.github/copilot-instructions.md` is the one file that every Copilot feature with custom instructions reads. Some read nothing else from the repository, such as Copilot Chat on GitHub.com and code review in Visual Studio Code. Others, such as the cloud agent and Copilot CLI, also read `AGENTS.md`, so the gap can be small. That is why the severity is `medium` and the rule does not block.

## How to fix

- Add `.github/copilot-instructions.md`. If you keep your instructions in `AGENTS.md`, do not copy them, because the two would drift apart. Write the few points that Copilot Chat needs and point to `AGENTS.md` for the rest.
- If the features you use all read `AGENTS.md`, you can leave the finding.

## Source and date checked

GitHub's [support table for custom instructions](https://docs.github.com/en/copilot/reference/custom-instructions-support), which says which Copilot feature reads which file. Checked against a copy dated 2026-10-12, because the live page could not be reached.
