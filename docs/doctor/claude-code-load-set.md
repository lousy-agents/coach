# Which files Claude Code loads by itself

Doctor checks the instruction files that Claude Code loads without being told to: `CLAUDE.md`, the rules in `.claude/rules/`, sometimes `AGENTS.md`, and others. Claude Code's [memory page](https://code.claude.com/docs/en/memory) says which, but leaves cases open and in some places differs from what the program does. So doctor follows the program: Claude Code 2.1.358, observed on 2026-12-26. This page says what it does and where doctor still differs. [How Claude Code reads imports](claude-code-imports.md) is the page about `@path` in those files, and [`spec.md`](spec.md#imports) has doctor's own rules.

The rows are recorded in [`pkg/doctor/testdata/claude-code/loads-2.1.358.json`](../../pkg/doctor/testdata/claude-code/loads-2.1.358.json): 233 small repositories and 87 settings files, each with what Claude Code loaded. A test holds doctor to every row and names those where it differs. No test, and no CI job, runs Claude Code or needs it installed.

They were observed [in the same way as the imports](claude-code-imports.md#how-it-was-observed), from the request that Claude Code sends to a server on the same machine, with one addition: for files that load later in a session, the server first answers with a call to read a file, and the next request shows what that brought in. To check a newer version, record the same rows with it, point the test at them, and see which fail.

## At the start of a session

Claude Code loads these from the folder it starts in, which doctor takes to be the repository's root, in this order:

1. `CLAUDE.md`
2. `.claude/CLAUDE.md`
3. every `.md` file at any depth in `.claude/rules/`, in the order the file system lists them, which is not always by name
4. `CLAUDE.local.md`

A rule whose frontmatter has [`paths`](frontmatter-readers.md) waits until Claude works on a matching file. But what it imports is loaded at the start, like the imports of any other rule.

Then come `AGENTS.md` and `.claude/AGENTS.md`, [when nothing stands in for them](#when-agentsmd-is-loaded).

## When Claude works in a folder

When Claude reads a file in a folder below the root, Claude Code also loads that folder's own files, and those of each folder between it and the root. For each folder, from the top down, that is `CLAUDE.md`, `.claude/CLAUDE.md`, `CLAUDE.local.md` and the rules in its `.claude/rules/`, and after all of those the folders' `AGENTS.md` and `.claude/AGENTS.md`. This holds for any folder, `.agents/`, `.github/` and the folder of a skill among them. Doctor checks every such file, because Claude may work anywhere.

## When `AGENTS.md` is loaded

By default, Claude Code loads an `AGENTS.md` only where no file of its own stands in for it. Three files can: `CLAUDE.md`, `.claude/CLAUDE.md` and `CLAUDE.local.md`. One of them in the root keeps every `AGENTS.md` in the repository from loading. One in any other folder keeps only that folder's `AGENTS.md` and `.claude/AGENTS.md` from loading. The memory page says that a `CLAUDE.md` in a folder above counts too. In a session started in the root, which is what doctor assumes, one in a folder between the root and the `AGENTS.md` does not. In a session started below that folder it does.

A file stands in for `AGENTS.md` only when it gives Claude Code some text to load:

| The `CLAUDE.md` beside an `AGENTS.md` | Is `AGENTS.md` loaded? |
| --- | --- |
| Has text, or only an import, whether or not the import loads anything | no |
| Is ignored by git, and has text | no |
| Is a link to a file outside the repository, which has text | no |
| Is empty, or has only white space, frontmatter or HTML comments | yes |
| Is a link that leads nowhere, or a folder | yes |
| Is kept out by [`claudeMdExcludes`](#claudemdexcludes) | yes |
| Was loaded already for a folder above, whose `CLAUDE.md` or `CLAUDE.local.md` imports it or is a link to it | yes |

The last row is about folders below the root. A `CLAUDE.md` that only a rule or an `AGENTS.md` above imports still stands in.

Claude Code reads an `AGENTS.md`, and what it imports, before it decides to leave it out. It then takes those files for loaded, although they are not. Say `pkg/CLAUDE.md` stands in for `pkg/AGENTS.md`, and both `pkg/AGENTS.md` and `pkg/api/AGENTS.md` import `docs/style.md`. When Claude works in `pkg/api`, Claude Code loads `pkg/api/AGENTS.md` without `docs/style.md`. Doctor gives a [`doctor/shadowed-claude-import`](rules/shadowed-claude-import.md) finding for that import.

Rules in `.claude/rules/` do not stand in for `AGENTS.md`. Only the exact name counts, so `agents.md` is never loaded, and neither is `AGENTS.override.md`, which is for Codex.

## Each file once

Claude Code follows imports for four levels, and reads each file once, where it first meets it. That holds across all the files it loads at the start of a session, so their order matters. Say `CLAUDE.md` imports a chain of files, and meets the last one it loads at the fourth level. If `CLAUDE.local.md` imports that same file directly, it is not read again, and what it imports stays unloaded. When the short way comes first, everything loads.

Claude Code forgets what it has read, and so goes by the shorter way after all, in two places: before the `AGENTS.md` files, and each time it reads a file in a folder below the root.

## Files that git ignores

Claude Code does not ask git. It loads an ignored `CLAUDE.local.md`, an ignored `.claude/` folder and an ignored `CLAUDE.md` like any other. So doctor reads them too, and the report says so with an `ignored-agent-file` notice whose `detail` has `harness_loads`. It does the same for `AGENTS.md` and `AGENTS.override.md`, because Codex loads them without asking git.

## Links that lead out of the repository

| The link | Is what it leads to loaded? |
| --- | --- |
| `CLAUDE.md`, `.claude/CLAUDE.md`, `CLAUDE.local.md`, `AGENTS.md` or `.claude/AGENTS.md`, or the `.claude` folder, in any folder | yes, without asking |
| A rule, the `rules` folder or a folder in it | only after someone has approved the project's external imports |

Doctor never looks outside the repository, so such a link leaves the report incomplete. A `CLAUDE.md`, `CLAUDE.local.md` or rule that [`claudeMdExcludes`](#claudemdexcludes) keeps out does not, since nothing loads it, unless the settings hold another key, for which Claude Code may [refuse the whole file](#where-doctor-and-claude-code-still-differ). A linked folder still does, because doctor cannot see which names it holds.

## Links to a folder above

Claude Code follows a link in `.claude` that leads back to a folder it lies in, one time round:

- With `.claude -> ..`, the folder's `CLAUDE.md` is `.claude/CLAUDE.md` too. It counts by that path, so it is loaded even when `claudeMdExcludes` names the first path. The folder's `rules/` are rules.
- With `.claude/rules -> ..`, every `.md` file in the repository is a rule.
- With `.claude/skills/pdf -> ../..`, the `SKILL.md` in the repository's root is the skill `pdf`. With `.claude/commands -> .`, every `.md` file in `.claude` is a command.
- It goes on through the links it finds there. With `.claude/commands/up -> ../..` and `docs -> guides`, `guides/x.md` is the command `/up:docs:x`.
- A link there that leads out of the repository is followed without asking, for a command, a skill or a subagent. For a rule Claude Code asks first.

Doctor finds the same files, but none that git ignores.

## Commands and skills

| File | What it is to Claude Code |
| --- | --- |
| `.claude/commands/a/b/x.md` | the command `/a:b:x` |
| `.claude/commands/x/SKILL.md` | the command `/x`. The other files in its folder are no commands; those in folders below are |
| `.claude/skills/pdf/SKILL.md` | the skill `pdf` |
| `.claude/skills/pdf`, `.claude/skills/pdf.md` or `.claude/skills/.pdf`, a link to a folder that has a `SKILL.md` | the skill of that name |
| `.claude/skills/team`, a link to a folder that holds folders of skills | nothing |
| `pkg/.claude/skills/pdf/SKILL.md` | the skill `pdf`, once Claude works on a file in `pkg` |
| `.claude/skills/SKILL.md`, `.claude/skills/pdf.md`, `.claude/skills/office/pdf/SKILL.md`, `.claude/skills/pdf/skill.md` | nothing |
| `pkg/.claude/commands/x.md`, `pkg/.claude/agents/x.md` | nothing, for a session that starts in the repository's root |

Unlike a `CLAUDE.md` or a rule, a command or skill that git ignores is not looked for by doctor. When git ignores the `.claude` folder, a notice says that the folder is left out, and nothing is said about the commands and skills in it.

## Hooks

Claude Code runs the command of a hook in `.claude/settings.json` as it stands. When that names a script that is not there, or one that is a link to nothing, the hook stops nothing: a `PreToolUse` hook that was to block a tool lets it run, and nothing is said. Doctor takes the paths in `.claude` that such a command names for files that the hook uses, also after `$CLAUDE_PROJECT_DIR/` or `${CLAUDE_PROJECT_DIR:-$(pwd)}/`, in quotes or in `args`. A path in another folder does not count, such as `~/.claude/x`, `${CLAUDE_PLUGIN_ROOT}/.claude/x` or `/home/$USER/.claude/x`.

It does not follow the command any further. So it takes a file that the command only names, as `echo` or `chmod` does, for used. That includes one that the command writes to, makes or looks for, since a link to nothing can stop the rest: a shell does not run `guard.sh > .claude/log` when it cannot open the log. Doctor does not see a file that the command reaches by `cd .claude/hooks && ./guard.sh`, by a variable that holds a part of the path, by a default such as `${GUARD:-.claude/hooks/guard.sh}`, by a pattern such as `.claude/hooks/*.sh` or `.claude/hooks/{a,b}.sh`, or by a path outside `.claude`. It does not read the hooks in `.claude/settings.local.json` or in the frontmatter of a skill either.

Claude Code leaves out an entry in `hooks` that is not in a form it knows, and runs the others (observed on 2026-12-27):

- **Left out alone:** an event, a group or a hook of another form, such as a hook in place of a group or a `$comment`; a group whose `matcher` is no text; and a hook with no `command`, or with a field in another form, such as `"timeout": "30"`.
- **No hook in the file runs:** `disableAllHooks` with any value but `false`; `hooks` that is no object; a file that is not one JSON object; and a value of another kind in some other settings, such as `"permissions": "x"`. Doctor knows all of these but the last.

## Mentions in commands and skills

A command and the `SKILL.md` of a skill may name files with `@`. Claude Code loads those files when the command or skill is used. The rules differ from those for imports:

- The path is read from the folder the session starts in, not from the folder of the command or skill.
- A path in a code span, a code block or a comment counts too. One in the frontmatter does not.
- What a loaded file imports in turn is not loaded.
- `claudeMdExcludes` does not apply.
- A text file is loaded whatever its extension, and with none. One with an extension of another kind, such as `.docx`, `.xlsx`, `.zip` or `.exe`, is not.
- For a folder, as in `@docs/`, the list of what is in it is put before the model, and none of its files.
- A file outside the repository is loaded without asking.

Doctor does not notice these, where Claude Code loads nothing or a part:

- **A long file:** of one of 110 KB with short lines the first 2,000 lines were loaded, and of one of 700 KB nothing, and the model was told so each time. In the review of this page another of 110 KB was not loaded, and nothing said so. The limit counts tokens, about 25,000 of them, and may differ with the real service.
- **`permissions.deny` in the settings:** with `Read(./.env)` there, `@.env` loads nothing.
- **A skill with `context: fork` that Claude itself starts:** the files that it mentions were not loaded in the review. They were when a person started it with `/name`.

This is how a path is read:

| In the text | What Claude Code loads |
| --- | --- |
| `Read @docs/x.md.` and `**Read @docs/x.md**` | `docs/x.md`. What follows the last letter, digit or `_` from A to Z is left out, whatever it is |
| `@docs/x.md#L10-20` and `@docs/x.md#setup` | `docs/x.md`. With lines past the file's end, nothing of the file; the model is told that it is shorter, and doctor does not notice |
| `(@docs/x.md)`, `**@docs/x.md**`, `"@docs/x.md"`, `<ctx>@docs/x.md</ctx>` | nothing: the `@` must stand at the start of a line or after white space. Doctor looks for the path up to white space or a mark such as `)`, `*`, `,` or `:`, with `(auth)`, `@modal` and letters of any script in it |
| `@docs/x.md's`, `@docs/x.md:12`, `@docs/x.md，参考x` | nothing: the path runs up to the next white space |
| `@docs/my notes.md` | `docs/my`, if there is such a file |
| `@"docs/my notes.md"` | `docs/my notes.md`. Another mention inside the quotes is not read |
| `@docs/my\ notes.md`, `@docs\x.md` | nothing, on macOS and Linux, unless the file's own name holds the backslash |
| `@${CLAUDE_PROJECT_DIR}/docs/x.md` | `docs/x.md` |
| `@${CLAUDE_SKILL_DIR}/forms.md` | `forms.md` beside the `SKILL.md`; nothing in a command that is no `SKILL.md` |
| `@docs/$ARGUMENTS.md`, `@docs/$0.md`, and `@docs/$name.md` with `arguments: name` in the frontmatter | the file with what the person typed in that place |
| `@app/posts.$id.tsx` | `app/posts.$id.tsx`, when the frontmatter names no argument `id` |
| `` !`cat @docs/x.md` `` | nothing: Claude Code runs the command and puts its output there |

In a subagent, an output style and the other files of a skill, `@` is plain text.

No documentation says most of this. The rows that were observed are in [`mentions-2.1.358.json`](../../pkg/doctor/testdata/claude-code/mentions-2.1.358.json) (46) and [`mention-forms-2.1.358.json`](../../pkg/doctor/testdata/claude-code/mention-forms-2.1.358.json) (109). To find what these leave out, whole texts were made up and given to both: 36,000 lines of ordinary prose, in which doctor and Claude Code took the same 13,890 files, and 47,760 lines of random marks, in which they differed on 127 of 14,192. The ones looked at stand after a double quote or a bracket that follows an `@` and has no end. A part of the texts is in [`mention-texts-2.1.358.json`](../../pkg/doctor/testdata/claude-code/mention-texts-2.1.358.json).

Doctor takes the root for the folder the session starts in, and gives a [`doctor/broken-claude-mention`](rules/broken-claude-mention.md) finding for a path that leads to nothing there. It says nothing of a path that holds an argument.

## `claudeMdExcludes`

This setting of Claude Code is a list of patterns for files to leave out. Doctor applies the one in the repository's own `.claude/settings.json`, to the root's files and to every folder's, and to files that an import names.

- A pattern is matched with the file's whole path on the machine, so one that is to work for everyone starts with `**/`, as in `**/packages/old/CLAUDE.md`. `CLAUDE.md` alone matches nothing.
- `*` stops at a `/`. `**`, when it is all there is between two slashes, does not. Both match names that start with a dot. `?`, `[ab]`, `{a,b}`, `@(a|b)`, `?(a)`, `*(a)` and `+(a)` work as in other tools. A `!` at the start turns the pattern round, so one such pattern leaves out every file that it does not match.
- A rule is also left out when a pattern matches the file that a link in `.claude/rules/` leads to. Any other link counts by its own path.
- When the file is not valid JSON, or the list holds anything but strings, nothing is left out.

Doctor reads the patterns with code of its own, which was compared with the library that Claude Code uses on about 330,000 random patterns. Doctor read about 87,000 of those, and took in the same files with each. The rest have a form that it does not read, such as `!(a)`, `{a..e}`, `[[:alpha:]]` or `/**/{a,}`, all rare in real patterns. A pattern with one of them gives a `check-failed` notice with reason `unsupported_pattern`, and the report is incomplete. So does a list with more than 16 KiB of patterns, or with thousands of empty ones, with reason `too_long`.

## Where doctor and Claude Code still differ

- **Order of rules.** Doctor cannot know in which order a file system lists the rules of a folder. Where that order decides whether an import is too deep, doctor gives no finding but a [`harness-behavior-unverified`](spec.md#what-a-run-takes-for-granted) notice at the rules folder. The report is incomplete when one of the orders would give a blocking finding.
- **Folders that git ignores.** Doctor does not look for a `CLAUDE.md` or an `AGENTS.md` in an ignored folder such as `build/`, though Claude Code loads one when Claude reads a file there. In an ignored `.claude` folder it looks only for `CLAUDE.md`, `CLAUDE.local.md`, `AGENTS.md`, the rules and `settings.json`. A `CLAUDE.md` in another folder there, such as `.claude/skills/review/`, is not read.
- **Folders that doctor skips by name**, such as `node_modules` and `dist`, in `.claude/rules/` too.
- **Settings that are not in the repository's `.claude/settings.json`.** Claude Code also takes `claudeMdExcludes` from the person's own settings and from `.claude/settings.local.json`. Those are one person's, so doctor does not read them.
- **Patterns that name a place on one machine**, such as `/home/me/app/CLAUDE.md` or `**/app/CLAUDE.md` where `app` is the repository's own folder. Doctor does not know where the repository lies, so it takes such a pattern to match nothing, and checks the file. With a `!` in front, such a pattern then leaves out every file, each with an `excluded-agent-file` notice. Doctor also works out which files the patterns would leave out in other folders. When that differs, it gives a `harness-behavior-unverified` notice, and the report is incomplete when a blocking finding would come or go. That holds for the common pattern `**/old/CLAUDE.md` too: in a folder named `old`, it names the root's own `CLAUDE.md`.
- **Settings that Claude Code refuses for another reason.** When another key in `.claude/settings.json` has a value of the wrong kind, Claude Code drops the whole file. Doctor looks at `claudeMdExcludes` alone and still applies it. It says so with a `harness-behavior-unverified` notice when a file is left out and the settings hold another key, and the report is incomplete when the files left out would give other blocking findings. `$schema` does not count when it is text, since Claude Code then accepts it.
- **The setting for project instructions.** With `claude-md-and-agents-md`, Claude Code reads an `AGENTS.md` beside a `CLAUDE.md` too. Doctor goes by the default ([#1421](https://github.com/lousy-agents/coach/issues/1421)).
