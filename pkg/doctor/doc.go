// Package doctor checks a repository's AI coding agent setup (CLAUDE.md, AGENTS.md,
// .github/copilot-instructions.md, and the imports and links between them) and returns a report another program or
// agent can act on.
//
// This version walks the tree but runs no check yet: a tree holding an agent file comes back incomplete, with a
// check-failed notice for each one. Read Report.Complete before trusting an empty list of findings, in this version
// and every later one.
//
// It reads only the file system the caller passes in [Input]: no environment variable, home folder, git config,
// clock, randomness, network, process or real disk. To check a directory on disk, open it with the osfs subpackage,
// which confines every read to that directory.
package doctor
