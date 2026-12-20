//go:build windows

package osfs_test

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	"github.com/lousy-agents/coach/pkg/doctor/osfs"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// windowsLinks are real Windows links, as mklink makes them, and the text the library reads for each (consensus panel
// Q17, review round 3, R3-M5).
var windowsLinks = []struct{ path, raw, text string }{
	{path: "CLAUDE.md", raw: `docs\shared.md`, text: "docs/shared.md"},
	{path: `.claude\skills`, raw: `..\.agents\skills`, text: "../.agents/skills"},
	{path: "outside.md", raw: `C:\abs`, text: "/"},
}

var _ = Describe("osfs over real Windows links (consensus panel Q17, review round 3, R3-M5)", func() {
	var (
		dir  string
		fsys *osfs.FS
	)

	BeforeEach(func() {
		dir = filepath.Join(GinkgoT().TempDir(), "checkout")
		Expect(os.MkdirAll(filepath.Join(dir, "docs"), 0o755)).To(Succeed())
		Expect(os.MkdirAll(filepath.Join(dir, ".agents", "skills", "x"), 0o755)).To(Succeed())
		Expect(os.MkdirAll(filepath.Join(dir, ".claude"), 0o755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(dir, "docs", "shared.md"), []byte(agentsBody), 0o644)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(dir, ".agents", "skills", "x", "SKILL.md"), nil, 0o644)).To(Succeed())
		for _, l := range windowsLinks {
			Expect(os.Symlink(l.raw, filepath.Join(dir, l.path))).To(Succeed(), "creating links needs Developer Mode or the right to create symbolic links")
		}
		var err error
		fsys, err = osfs.Open(dir)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(fsys.Close)
	})

	It("reads each link's text in '/' form, and text with a volume as absolute", func() {
		for _, l := range windowsLinks {
			Expect(fsys.ReadLink(filepath.ToSlash(l.path))).To(Equal(l.text), l.path)
		}
	})

	It("gives the same report as an in-memory tree holding the same links in '/' form", func() {
		tree := fstest.MapFS{
			"docs/shared.md":            {Data: []byte(agentsBody)},
			".agents/skills/x/SKILL.md": {},
		}
		for _, l := range windowsLinks {
			tree[filepath.ToSlash(l.path)] = &fstest.MapFile{Data: []byte(l.text), Mode: fs.ModeSymlink}
		}

		onDisk, err := doctor.Run(context.Background(), doctor.Input{FS: fsys, ListFiles: true})
		Expect(err).NotTo(HaveOccurred())
		inMemory, err := doctor.Run(context.Background(), doctor.Input{FS: tree, ListFiles: true})
		Expect(err).NotTo(HaveOccurred())

		Expect(onDisk).To(Equal(inMemory))
		Expect(onDisk.Facts.AgentFiles).To(ContainElements("CLAUDE.md", ".claude/skills/x/SKILL.md"))
	})
})
