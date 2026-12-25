// Package doctor checks a repository's AI coding agent setup (CLAUDE.md, AGENTS.md,
// .github/copilot-instructions.md, and the imports and links between them) and returns a report another program or
// agent can act on.
//
// This version checks the Claude @imports of Claude Code's memory files and of the AGENTS.md files it reads by
// default, the relative links in every instruction file, and whether each harness in use has its instruction files. An
// agent file the import checks do not read, such as a Claude skill or an AGENTS.md Claude Code does not read, comes
// back with a check-failed notice, so its tree is incomplete. Read Report.Complete before trusting an empty list of findings, in this version and every
// later one.
//
// It reads only the file system the caller passes in [Input]: no environment variable, home folder, git config,
// clock, randomness, network, process or real disk. To check a directory on disk, open it with the osfs subpackage,
// which confines every read to that directory.
package doctor
