// Package noshow checks a repository's AI coding agent setup (CLAUDE.md, AGENTS.md, .github/copilot-instructions.md,
// and the imports and links between them) and returns a report another program or agent can act on.
//
// Claude Code, GitHub Copilot, OpenAI Codex and other coding agents load these files as instructions. When one of them
// imports a file that is not there, or links to one that moved, the agent works without that part and nothing says so.
// An instruction that was expected and never loads is a no-show, and the package is named for it. Run finds these and
// similar problems, and says where each one is and how to fix it.
//
// # Quick start
//
// Open the repository with the osfs subpackage and pass it to [Run]:
//
//	repository, err := osfs.Open(".")
//	if err != nil {
//		return err
//	}
//	defer repository.Close()
//	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
//	defer cancel()
//	report, err := noshow.Run(ctx, noshow.Input{FS: repository, ParallelReads: true})
//
// ParallelReads lets Run list several folders at once, which osfs allows. Leave it out for a file system of your own that
// is not safe to call from several goroutines. The project's own target for a full scan of 50,000 files and folders, 300 ms
// in 95 of 100 runs on GitHub's runners, is met only with it.
//
// Run needs no configuration, no git binary and no network. It reads only the file system you pass: no environment
// variable, home folder, git config or clock. So the same files give the same report on every machine. Having no clock, it
// can't stop itself after a time either, so always pass a context with a deadline. Without one, only the counts in [Limits]
// end a run, and how long those take depends on the machine. osfs keeps every
// read inside the folder you open, even when the repository holds symbolic links that lead out of it. Use it for a
// checkout you do not trust; [os.DirFS] follows such links.
//
// # What it checks
//
// Each rule has a reference entry that says what it checks, why it matters and how to fix what it finds. Five rules are
// blocking, which means that they are meant to fail a build or stop an agent:
//
//   - [noshow/malformed-claude-import]: a Claude Code @import that loads nothing: the file does not exist, or the way
//     its path is written, or the text around it, keeps Claude Code from finding it. Blocking, except for a name that may
//     be a package, a path alias or code, a missing file that git ignores, and an @ right after another character.
//   - [noshow/unread-claude-import]: an @import of a folder, of a file that Claude Code does not load as text, or of one
//     that is too large or cannot be read.
//   - [noshow/external-claude-import]: an @import of a file outside the repository.
//   - [noshow/too-deep-claude-import]: an @import past the four levels that Claude Code follows. Blocking, except for
//     one that a file which the run could not read may lead to by a shorter way.
//   - [noshow/shadowed-claude-import]: an @import of a file that is there, but that Claude Code takes for loaded already
//     although it is not. Blocking, except for one that such a file may import.
//   - [noshow/broken-claude-mention]: an @ mention in a Claude Code command or skill that loads nothing: no file
//     has the path, or the way it is written keeps Claude Code from finding the file. Blocking, except for a file that is
//     nowhere, since the text may mean to create it, and for text around the mention that keeps Claude Code from it.
//   - [noshow/dangling-agent-link]: an instruction file, a skill, a settings file or another file or folder that an agent
//     loads by its name is a symbolic link to nothing. Blocking, except for one whose loss depends on more than the link.
//   - [noshow/missing-claude-md]: the repository uses Claude Code and gives it no instructions.
//   - [noshow/missing-copilot-instructions]: the repository uses GitHub Copilot and has no
//     .github/copilot-instructions.md.
//   - [noshow/missing-agents-md]: the repository uses OpenAI Codex, which finds no AGENTS.md when started at its root.
//   - [noshow/broken-reference]: a relative link in an instruction file that leads nowhere.
//   - [noshow/unread-claude-rule-paths]: a Claude Code rule for some files that loads for every file, because Claude Code
//     cannot read its paths, or finds none where it looks for them.
//   - [noshow/unmatchable-claude-rule-paths]: a pattern in the paths of a Claude Code rule that matches none of the files
//     it is meant for, because of how it is written.
//   - [noshow/unread-copilot-apply-to]: a Copilot instruction file that no file brings in, because VS Code does not read
//     its applyTo.
//   - [noshow/ambiguous-copilot-apply-to]: an applyTo that VS Code reads in one way and a YAML parser in another.
//
// To add a check of your own, implement [Rule] and pass it in Input.Rules.
//
// # Reading the report
//
// Report.Findings lists what to fix, the most important first. A program that fails on findings should fail on those
// with Blocking set. Finding.Subject and Finding.Evidence hold text copied from the repository, and every path is the
// repository's own too. If you pass them to an agent, quote them and say that they are data, as the steering example
// does, because anyone who can change the repository can write instructions there.
//
// An empty list of findings means all clear only when Report.Complete is true. Report.Notices says which files were not
// checked, and why. Some things are left out by design and get no notice: folders such as node_modules, links nested more
// than 32 levels deep, and text that may not be an import, as the entry on [noshow/malformed-claude-import] explains.
//
// Complete is true when Run returned no error, the walk finished, and no notice is marked incomplete. Noshow has no rule
// for some files, such as Claude Code's hooks, and those leave a report complete. Report.Inputs.HarnessAssumptions lists what every
// run takes for granted about the coding agents. Where one of these could be wrong for this repository, a notice
// with code harness-behavior-unverified says so, and it marks the report incomplete when the blocking findings would
// then differ.
//
// A complete report describes the tree as the run read it, folder by folder, each at its own moment. It is no snapshot of
// a tree that changes meanwhile: a file that moves to another folder during the run can be missing from a report that is
// complete, and so can one that is added. To be sure, pass an FS that does not change during the run, such as a copy of
// the tree, or run again once nothing changes any more.
//
// A report encodes to JSON with [encoding/json]. Its JSON Schema is the file schemas/<spec_version>/report.schema.json,
// beside this package's source, in the folder for the report's own spec version. A version lower
// than the newest folder there, and without one, was never released: take its schema from the source of the build that
// wrote the report, or move to a release. For a higher version, look in a newer copy of the package.
//
// # Checking one edit
//
// Input.Paths limits a run to some files, which is fast enough for a hook that runs on every edit. It reads those files
// and what decides their findings, not the whole repository. Where that is not enough to decide a rule, a
// scope-undecided notice names the rule and the path, and a full run decides it: Scope.FullScanAdvised then tells the
// caller to run noshow on the whole tree once before its work is done. Overlay returns the repository as it
// will be once an edit is written, so that a hook can check the edit before that. Neither writes anything. The example of
// [Overlay] is a hook that stops an edit only for a blocking problem that the edit adds.
//
// Such a run never reports what an edit breaks in other files, such as an @import of a file that the edit deletes or
// renames. FullScanAdvised is also true when a named path is not there, but a rename that is named only by its new path does
// not set it. So run noshow on the whole tree after a delete or a rename, and before the work is done.
//
// # What it cannot do yet
//
// The tests run on Linux. The handling of Windows file names is tested against a simulation, not on Windows.
//
// # Glossary
//
//   - admitted file: a file the run looked at. Files that .gitignore leaves out, and files in folders such as
//     node_modules, are not admitted. An ignored file that an agent loads by its name, such as CLAUDE.local.md, is
//     checked all the same, and a notice says so.
//   - agent file: a file that some coding agent uses, such as CLAUDE.md, .claude/settings.json or a skill.
//   - applyTo: the frontmatter key that says which files a GitHub Copilot instruction file is for. Facts.ApplyTo lists
//     what VS Code reads from it.
//   - basis: how a rule reached a finding. A deterministic one follows from exact syntax and the files that are there; a
//     heuristic one is a judgment that can be wrong, so read the place before you change it.
//   - blocking: the finding is meant to fail a build or stop an agent. It is a recommendation; your program decides.
//   - complete: every check could decide its result. When a report is not complete, IncompleteCauses counts the reasons.
//   - confidence: how sure a rule is that a finding is right.
//   - edge: one Claude Code @import, from the file that holds it to the file it names. Facts.Edges lists them.
//   - evidence: the text in the repository that a rule matched.
//   - external import: an @import that leads outside the repository, such as @~/notes.md. The run never reads its target.
//   - facts: what the run learned about the repository, whether or not something is wrong.
//   - finding: one thing to fix, in one place.
//   - fingerprint: a name for a finding that stays the same when the lines around it move. Compare fingerprints to tell
//     new findings from old ones.
//   - hard import: the type of every edge in this version: Claude Code's @path syntax, which loads the whole file.
//   - harness: a coding agent program that loads such files, such as Claude Code, GitHub Copilot or OpenAI Codex.
//   - hop: one step from a file to a file it imports. Claude Code follows four.
//   - in use: a harness is in use when the repository holds a file that belongs to it alone. AGENTS.md, which many
//     harnesses read, puts none in use.
//   - instruction file: an agent file written as instructions, such as CLAUDE.md, AGENTS.md or
//     .github/copilot-instructions.md.
//   - link facts: what the file system says about where symbolic links lead. Inputs.LinkFacts is false when it cannot
//     say, and links are then left unchecked.
//   - memory file: Claude Code's name for the instruction files it loads itself: CLAUDE.md, CLAUDE.local.md and the rules
//     in .claude/rules.
//   - notice: something the run could not read, chose not to read, or cut off. It is not a problem to fix by itself.
//   - overlay: edits that are not on disk yet, shown to a run as if they were.
//   - paths: the frontmatter key that says which files a Claude Code rule is for. Facts.RulePaths lists its patterns, as
//     Claude Code uses them.
//   - scope: the part of the repository a run covered.
//   - scoped run: a run limited to the files that Input.Paths names.
//   - spec version: the version of the rules and of the report's shape, in Report.SpecVersion.
//   - subject: the thing at fault, such as the path that an import names.
//
// # Compatibility
//
// The package is pre-1.0, so a release may change anything here; its release notes say what changed. The
// [compatibility policy] says what stays stable after that, and the [specification] gives the exact rules behind every
// finding and notice.
//
// [noshow/malformed-claude-import]: https://github.com/lousy-agents/coach/blob/main/docs/noshow/rules/malformed-claude-import.md
// [noshow/unread-claude-import]: https://github.com/lousy-agents/coach/blob/main/docs/noshow/rules/unread-claude-import.md
// [noshow/external-claude-import]: https://github.com/lousy-agents/coach/blob/main/docs/noshow/rules/external-claude-import.md
// [noshow/too-deep-claude-import]: https://github.com/lousy-agents/coach/blob/main/docs/noshow/rules/too-deep-claude-import.md
// [noshow/shadowed-claude-import]: https://github.com/lousy-agents/coach/blob/main/docs/noshow/rules/shadowed-claude-import.md
// [noshow/broken-claude-mention]: https://github.com/lousy-agents/coach/blob/main/docs/noshow/rules/broken-claude-mention.md
// [noshow/dangling-agent-link]: https://github.com/lousy-agents/coach/blob/main/docs/noshow/rules/dangling-agent-link.md
// [noshow/missing-claude-md]: https://github.com/lousy-agents/coach/blob/main/docs/noshow/rules/missing-claude-md.md
// [noshow/missing-copilot-instructions]: https://github.com/lousy-agents/coach/blob/main/docs/noshow/rules/missing-copilot-instructions.md
// [noshow/missing-agents-md]: https://github.com/lousy-agents/coach/blob/main/docs/noshow/rules/missing-agents-md.md
// [noshow/broken-reference]: https://github.com/lousy-agents/coach/blob/main/docs/noshow/rules/broken-reference.md
// [noshow/unread-claude-rule-paths]: https://github.com/lousy-agents/coach/blob/main/docs/noshow/rules/unread-claude-rule-paths.md
// [noshow/unmatchable-claude-rule-paths]: https://github.com/lousy-agents/coach/blob/main/docs/noshow/rules/unmatchable-claude-rule-paths.md
// [noshow/unread-copilot-apply-to]: https://github.com/lousy-agents/coach/blob/main/docs/noshow/rules/unread-copilot-apply-to.md
// [noshow/ambiguous-copilot-apply-to]: https://github.com/lousy-agents/coach/blob/main/docs/noshow/rules/ambiguous-copilot-apply-to.md
// [compatibility policy]: https://github.com/lousy-agents/coach/blob/main/docs/noshow/compatibility.md
// [specification]: https://github.com/lousy-agents/coach/blob/main/docs/noshow/spec.md
package noshow
