package doctor_test

import (
	"maps"
	"strings"
	"testing/fstest"
)

func textFile(content string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(content)} }

// claudeSetupTree is a repository with something for each part of a run to report: imports that resolve, miss and
// leave the tree, frontmatter, applyTo values, an ignored local file, links inside and out of the tree, a folder
// named ~, and a name outside the Basic Multilingual Plane.
func claudeSetupTree() fstest.MapFS {
	return fstest.MapFS{
		"CLAUDE.md":                               textFile("# Project\n\nSee @docs/guide.md first.\n@docs/missing.md\n@~/notes.md\n@AGENTS.md\n[old](docs/old.md) and [built](build/out.md)\n"),
		"AGENTS.md":                               textFile("Read @docs/guide.md first.\n"),
		"CLAUDE.local.md":                         textFile("Personal notes, see @docs/local.md\n"),
		".gitignore":                              textFile("CLAUDE.local.md\nbuild/\n"),
		".claude/agents/reviewer.md":              textFile("---\nname: reviewer\ndescription: Reviews code\n---\nUse @../../docs/guide.md\n"),
		".claude/CLAUDE.md":                       link("../CLAUDE.md"),
		".github/copilot-instructions.md":         textFile("Use tabs.\n"),
		".github/instructions/go.instructions.md": textFile("---\napplyTo: \"**/*.go\"\n---\nRun go vet.\n"),
		"docs/guide.md":                           textFile("Guide\n"),
		"docs/latest.md":                          link("guide.md"),
		"docs/outside.md":                         link("../../outside.md"),
		"docs/\U0001D49C.md":                      textFile("astral\n"),
		"~/CLAUDE.md":                             textFile("A folder named ~\n@missing.md\n"),
		"build/CLAUDE.md":                         textFile("Ignored: @missing.md\n"),
		"packages/app/CLAUDE.md":                  textFile("Nested: @../../docs/guide.md\n@gone.md\n"),
	}
}

// nfcName and nfdName are one name, café, in Unicode's composed and decomposed forms: different bytes, which the
// report keeps apart (DR-5), and which a normalization-insensitive file system such as macOS's APFS stores as one.
const (
	nfcName = "docs/caf\u00e9.md"
	nfdName = "docs/cafe\u0301.md"
)

// unicodeNamesTree holds one file under each form of the same name, and one that imports each.
func unicodeNamesTree() fstest.MapFS {
	return fstest.MapFS{
		"CLAUDE.md": textFile("@" + nfcName + "\n@" + nfdName + "\n"),
		nfcName:     textFile("NFC\n"),
		nfdName:     textFile("NFD\n"),
	}
}

// readmeTree is a repository with no agent file.
func readmeTree() fstest.MapFS { return fstest.MapFS{"README.md": textFile("# Readme\n")} }

// rootNameTree holds a top-level fixtures folder, which the TypeScript doctor skipped when the checkout's own folder was
// named tests, and a tests/fixtures folder inside the tree, which the spec skips wherever the checkout is (DR-6).
func rootNameTree() fstest.MapFS {
	return fstest.MapFS{
		"CLAUDE.md":                textFile("@fixtures/CLAUDE.md\n"),
		"fixtures/CLAUDE.md":       textFile("Broken: @missing.md\n"),
		"tests/fixtures/CLAUDE.md": textFile("Skipped: @missing.md\n"),
	}
}

// escapedImportPath writes path as an @import's path, a space escaped as backslash-space (DR-17), so a checkout under
// a folder whose name holds a space is still one import.
func escapedImportPath(path string) string { return strings.ReplaceAll(path, " ", `\ `) }

// absoluteImportTree imports docs/a.md by the absolute path it has in the checkout at checkout.
func absoluteImportTree(checkout string) fstest.MapFS {
	return fstest.MapFS{
		"CLAUDE.md": textFile("Read @" + escapedImportPath(checkout) + "/docs/a.md\n"),
		"docs/a.md": textFile("A\n"),
	}
}

// unreadableTree holds two agents in .claude/agents, the folder the spec makes unreadable.
func unreadableTree() fstest.MapFS {
	return fstest.MapFS{
		"CLAUDE.md":                  textFile("@docs/guide.md\n"),
		"docs/guide.md":              textFile("Guide\n"),
		".claude/agents/reviewer.md": textFile("---\nname: reviewer\ndescription: Reviews\n---\n"),
		".claude/agents/writer.md":   textFile("---\nname: writer\ndescription: Writes\n---\n"),
	}
}

// backslashTree imports docs\a.md and Design\ Docs/x.md, and links to docs\a.md, beside a docs/a.md and a Design Docs/x.md. With literal, it
// also holds a file whose name is docs\a.md.
func backslashTree(literal bool) fstest.MapFS {
	tree := fstest.MapFS{
		"CLAUDE.md":        textFile("@docs\\a.md\nAnd @Design\\ Docs/x.md\nSee [x](docs\\a.md)\n"),
		"docs/a.md":        textFile("A\n"),
		"Design Docs/x.md": textFile("X\n"),
	}
	if literal {
		tree["docs\\a.md"] = textFile("literal\n")
	}
	return tree
}

// lineEndingTree is a repository whose text files are written with LF, and with bom, each starts with a UTF-8 BOM. It
// has frontmatter, applyTo values, broken references in frontmatter and in a link over several lines, imports that resolve and miss, one on line 1 where a kept BOM would shift its
// columns, an escaped space, an import hidden in a code fence and a .gitignore whose first line is a pattern, so every
// rule that reads text sees the line endings and the BOM git writes.
func lineEndingTree(bom bool) fstest.MapFS {
	tree := fstest.MapFS{
		"CLAUDE.md": textFile("---\ndescription: Project memory\nsee: docs/missing.md\n---\n# Project\n\nSee @docs/guide.md\n@docs/missing.md\n" +
			"@Design\\ Docs/x.md\n\n```\n@docs/in-fence.md\n```\n\n[over\nlines](\ndocs/lost.md\n)\n\nTrailing @docs/guide.md"),
		".claude/agents/reviewer.md":              textFile("---\nname: reviewer\ndescription: Reviews code\ntools: [Read, Grep]\n---\nBody\n"),
		".github/instructions/go.instructions.md": textFile("---\napplyTo:\n  - \"**/*.go\"\n  - \"go.mod\"\n---\nRun go vet.\n"),
		".gitignore":             textFile("CLAUDE.local.md\n# local files\n"),
		"packages/app/CLAUDE.md": textFile("@gone.md and [a](gone.md) on line 1\nmore\n"),
		"CLAUDE.local.md":        textFile("@docs/missing.md\n"),
		"docs/guide.md":          textFile("Guide\n"),
		"Design Docs/x.md":       textFile("X\n"),
	}
	if bom {
		for name, file := range maps.All(tree) {
			tree[name] = textFile("\ufeff" + string(file.Data))
		}
	}
	return tree
}

// crlfAttributesTree asks git, through the tree's own gitattributes, to write every text file with CRLF, as a system
// gitattributes file could ask it on another machine.
func crlfAttributesTree() fstest.MapFS {
	return fstest.MapFS{".gitattributes": textFile("* text eol=crlf\n"), "CLAUDE.md": textFile("@docs/a.md\n")}
}

// hasCRLF reports whether data ends a line with CRLF, and never with a bare LF.
func hasCRLF(data []byte) bool {
	return strings.Contains(string(data), "\r\n") && !strings.Contains(strings.ReplaceAll(string(data), "\r\n", ""), "\n")
}
