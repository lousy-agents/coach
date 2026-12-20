package osfs_test

import (
	"io/fs"
	"os"
	"path/filepath"

	"github.com/lousy-agents/coach/pkg/doctor/osfs"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// infoUse is one way an osfs.FS hands out a FileInfo.
type infoUse func(fsys *osfs.FS) (fs.FileInfo, error)

func entryInfo(fsys *osfs.FS) (fs.FileInfo, error) {
	entries, err := fsys.ReadDir("docs")
	Expect(err).NotTo(HaveOccurred())
	Expect(entries).To(HaveLen(1))
	return entries[0].Info()
}

func openedFileInfo(fsys *osfs.FS) (fs.FileInfo, error) {
	file, err := fsys.Open("AGENTS.md")
	Expect(err).NotTo(HaveOccurred())
	defer file.Close()
	return file.Stat()
}

func openedDirectoryEntryInfo(fsys *osfs.FS) (fs.FileInfo, error) {
	file, err := fsys.Open("docs")
	Expect(err).NotTo(HaveOccurred())
	defer file.Close()
	entries, err := file.(fs.ReadDirFile).ReadDir(-1)
	Expect(err).NotTo(HaveOccurred())
	return entries[0].Info()
}

var _ = Describe("what an osfs.FS hands out about the host (review round 2, R2-M7)", func() {
	var (
		dir  string
		fsys *osfs.FS
	)

	BeforeEach(func() {
		dir = filepath.Join(GinkgoT().TempDir(), "checkout")
		Expect(os.MkdirAll(filepath.Join(dir, "docs"), 0o755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(dir, "AGENTS.md"), []byte(agentsBody), 0o644)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(dir, "docs", "guide.md"), nil, 0o644)).To(Succeed())
		Expect(os.Symlink(filepath.Join(dir, "AGENTS.md"), filepath.Join(dir, "absolute.md"))).To(Succeed())
		var err error
		fsys, err = osfs.Open(dir)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(fsys.Close)
	})

	DescribeTable("a FileInfo holds no owner and no local time, so printing it whole shows neither",
		func(use infoUse) {
			info, err := use(fsys)

			Expect(err).NotTo(HaveOccurred())
			Expect(info.Sys()).To(BeNil())
			Expect(info.ModTime().IsZero()).To(BeTrue())
		},
		Entry("from Stat", infoUse(func(f *osfs.FS) (fs.FileInfo, error) { return f.Stat("AGENTS.md") })),
		Entry("from Lstat", infoUse(func(f *osfs.FS) (fs.FileInfo, error) { return f.Lstat("absolute.md") })),
		Entry("from a listed entry's Info", infoUse(entryInfo)),
		Entry("from an opened file's Stat", infoUse(openedFileInfo)),
		Entry("from an entry an opened directory lists", infoUse(openedDirectoryEntryInfo)),
	)

	It("keeps each FileInfo's name, size and type", func() {
		info, err := fsys.Stat("AGENTS.md")

		Expect(err).NotTo(HaveOccurred())
		Expect(info.Name()).To(Equal("AGENTS.md"))
		Expect(info.Size()).To(Equal(int64(len(agentsBody))))
		Expect(info.Mode().IsRegular()).To(BeTrue())
	})

	It("returns a fixed text for a link whose text is absolute, so the host path never leaves osfs", func() {
		Expect(fsys.ReadLink("absolute.md")).To(Equal("/"))
	})

	It("returns relative link text with backslashes unchanged on Linux and macOS, as the kernel reads it", func() {
		Expect(os.Symlink(`docs\shared.md`, filepath.Join(dir, "CLAUDE.md"))).To(Succeed())

		Expect(fsys.ReadLink("CLAUDE.md")).To(Equal(`docs\shared.md`))
	})
})

var _ = Describe("osfs's reading of link text (consensus panel Q17)", func() {
	DescribeTable("on Windows, turns relative text to '/' form and calls text with a volume or root absolute",
		func(raw, want string) {
			Expect(osfs.LinkText(raw, '\\')).To(Equal(want))
		},
		Entry("a relative path", `..\.agents\skills`, "../.agents/skills"),
		Entry("mixed separators", `a/b\c.md`, "a/b/c.md"),
		Entry("a trailing backslash", `docs\`, "docs/"),
		Entry("text already in '/' form", "docs/shared.md", "docs/shared.md"),
		Entry("a drive and root", `C:\x`, "/"),
		Entry("a drive-relative path", `c:x`, "/"),
		Entry("a leading backslash", `\x`, "/"),
		Entry("a UNC path", `\\srv\s\x`, "/"),
		Entry("a device path", `\\?\C:\x`, "/"),
		Entry("a leading slash", "/x", "/"),
		Entry("a bare drive", `c:`, "/"),
		Entry("an upper-case drive-relative path", `A:x`, "/"),
		Entry("the last drive letter", `z:x`, "/"),
		Entry("a digit before ':', which names no drive", `1:x`, "1:x"),
		Entry("a single letter, which is too short for a drive", `c`, "c"),
	)

	DescribeTable("on every other platform, leaves relative text as it is and calls text with a leading '/' absolute",
		func(raw, want string) {
			Expect(osfs.LinkText(raw, '/')).To(Equal(want))
		},
		Entry("backslashes", `..\.agents\skills`, `..\.agents\skills`),
		Entry("a drive-relative name", `c:x`, `c:x`),
		Entry("a leading backslash", `\x`, `\x`),
		Entry("an absolute path", "/home/me/repo/AGENTS.md", "/"),
		Entry("a relative path", "../AGENTS.md", "../AGENTS.md"),
	)
})

var _ = Describe("osfs's wrappers of what os.Root hands out (review round 3, R3-L5 and coach scan)", func() {
	It("hands out no FileInfo where os.Root handed out none, so the library sees no value rather than an empty one", func() {
		Expect(osfs.WrapInfo(nil)).To(BeNil())
	})

	It("wraps a listing in a new slice, leaving the one os.Root returned as it was", func() {
		dir := GinkgoT().TempDir()
		Expect(os.WriteFile(filepath.Join(dir, "AGENTS.md"), nil, 0o644)).To(Succeed())
		listed, err := os.ReadDir(dir)
		Expect(err).NotTo(HaveOccurred())
		original := listed[0]

		wrapped := osfs.WrapEntries(listed)

		Expect(listed[0]).To(BeIdenticalTo(original))
		Expect(wrapped).To(HaveLen(1))
		Expect(wrapped[0]).NotTo(BeIdenticalTo(original))
		Expect(wrapped[0].Name()).To(Equal("AGENTS.md"))
	})
})
