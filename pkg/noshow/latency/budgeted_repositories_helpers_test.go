package latency_test

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	smallRepository  = 300
	mediumRepository = 5_000
	largeRepository  = 50_000
)

func onNewDisk(r *repository) string {
	GinkgoHelper()
	dir := GinkgoT().TempDir()
	Expect(r.writeTo(dir)).To(Succeed())
	return dir
}

// linkedRepository has as many entries as mediumRepository and far more to read: 300 CLAUDE.md files with 60 links each,
// and patterns that keep some of them out.
func linkedRepository() *repository {
	r := newRepository()
	r.add(".claude/settings.json", `{"claudeMdExcludes": ["**/a1/**", "**/b?/CLAUDE.md", "**/{c,d}/**/CLAUDE.md", "x/**/CLAUDE.md", "**/e/*.md"]}`)
	links := ""
	for page := range 60 {
		links += fmt.Sprintf("- see [page %d](../../docs/page-%d.md) and `code %d`\n", page, page, page)
		r.add(fmt.Sprintf("docs/page-%d.md", page), "# Page\n")
	}
	r.add("CLAUDE.md", links)
	const packages = 299
	for p := range packages {
		r.add(fmt.Sprintf("packages/p%03d/CLAUDE.md", p), links)
	}
	for f := 0; r.size() < mediumRepository; f++ {
		r.add(fmt.Sprintf("packages/p%03d/file-%d.ts", f%packages, f), "export {};\n")
	}
	return r
}

// editedFile is a file of a made repository that an agent edits, and what the edit adds to it.
type editedFile struct{ kind, path, added string }

const (
	goneFile      = "docs/gone.md"
	missingImport = "\nRead @" + goneFile + " first.\n"
)

// editedFiles has one of each kind of file that noshow checks in its own way.
var editedFiles = []editedFile{
	{"the root CLAUDE.md", "CLAUDE.md", missingImport},
	{"a package's CLAUDE.md", madePackage(0) + "/CLAUDE.md", missingImport},
	{"a package's AGENTS.md", madePackage(4) + "/AGENTS.md", missingImport},
	{"a Claude rule", ".claude/rules/rule-01.md", missingImport},
	{"a Claude command", ".claude/commands/command-01.md", missingImport},
	{"a linked skill", ".agents/skills/task-01/SKILL.md", missingImport},
	{"a page of documentation", "docs/style.md", missingImport},
	{"a source file", madePackage(0) + "/part-01.ts", "import { a } from \"@scope/name\";\n"},
}

func (e editedFile) contentIn(repository fs.FS) string {
	GinkgoHelper()
	before, err := fs.ReadFile(repository, e.path)
	Expect(err).NotTo(HaveOccurred())
	return string(before) + e.added
}

func (e editedFile) contentOnDisk(dir string) string {
	GinkgoHelper()
	before, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(e.path)))
	Expect(err).NotTo(HaveOccurred())
	return string(before) + e.added
}
