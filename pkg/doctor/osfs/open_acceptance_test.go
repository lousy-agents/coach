package osfs_test

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"

	"github.com/lousy-agents/coach/pkg/doctor"
	"github.com/lousy-agents/coach/pkg/doctor/osfs"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const agentsBody = "# Agents\n"

// access is one way to read through an fs.FS. It returns nil only when it reached the named file or directory.
type access func(fsys fs.FS, name string) error

func openAndRead(fsys fs.FS, name string) error {
	file, err := fsys.Open(name)
	if err != nil {
		return err
	}
	_, err = io.ReadAll(file)
	return errors.Join(err, file.Close())
}

func readFile(fsys fs.FS, name string) error {
	_, err := fs.ReadFile(fsys, name)
	return err
}

func readDir(fsys fs.FS, name string) error {
	_, err := fs.ReadDir(fsys, name)
	return err
}

func stat(fsys fs.FS, name string) error {
	_, err := fs.Stat(fsys, name)
	return err
}

func lstat(fsys fs.FS, name string) error {
	_, err := fs.Lstat(fsys, name)
	return err
}

func readLink(fsys fs.FS, name string) error {
	_, err := fs.ReadLink(fsys, name)
	return err
}

// plantTree builds repo/ beside outside/ and repo-evil/ (a sibling that shares repo's name as a prefix), with links
// that stay inside repo and links that leave it in every way a path can.
func plantTree(parent string) (root, outside string) {
	root, outside = filepath.Join(parent, "repo"), filepath.Join(parent, "outside")
	for _, dir := range []string{filepath.Join(root, "docs"), outside, filepath.Join(parent, "repo-evil")} {
		Expect(os.MkdirAll(dir, 0o755)).To(Succeed())
	}
	Expect(os.WriteFile(filepath.Join(root, "AGENTS.md"), []byte(agentsBody), 0o644)).To(Succeed())
	Expect(os.WriteFile(filepath.Join(outside, "secret.md"), []byte("secret\n"), 0o644)).To(Succeed())
	Expect(os.Symlink("secret.md", filepath.Join(outside, "inner-link.md"))).To(Succeed())
	Expect(os.WriteFile(filepath.Join(parent, "repo-evil", "secret.md"), []byte("secret\n"), 0o644)).To(Succeed())
	links := map[string]string{
		"docs/inside-link.md":   "../AGENTS.md",
		"relative-escape.md":    "../outside/secret.md",
		"absolute-escape.md":    filepath.Join(outside, "secret.md"),
		"docs/nested-escape.md": "../../outside/secret.md",
		"sibling-escape.md":     "../repo-evil/secret.md",
		"outside-dir":           "../outside",
		"loop-a":                "loop-b",
		"loop-b":                "loop-a",
	}
	for name, target := range links {
		Expect(os.Symlink(target, filepath.Join(root, filepath.FromSlash(name)))).To(Succeed())
	}
	return root, outside
}

var _ = Describe("osfs.Open", func() {
	var (
		outside string
		fsys    *osfs.FS
	)

	BeforeEach(func() {
		var root string
		root, outside = plantTree(GinkgoT().TempDir())
		var err error
		fsys, err = osfs.Open(root)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(fsys.Close)
	})

	When("a caller reads inside the named directory", func() {
		DescribeTable("reaches the file or directory (AC-5.7)",
			func(read access, name string) { Expect(read(fsys, name)).To(Succeed()) },
			Entry("Open a file", access(openAndRead), "AGENTS.md"),
			Entry("ReadFile through a link that stays inside", access(readFile), "docs/inside-link.md"),
			Entry("ReadDir", access(readDir), "docs"),
			Entry("Stat", access(stat), "docs/inside-link.md"),
		)

		It("returns the file's content", func() {
			Expect(fs.ReadFile(fsys, "AGENTS.md")).To(Equal([]byte(agentsBody)))
		})
	})

	When("an access would leave the named directory", func() {
		DescribeTable("refuses it with an error that is not a plain not-found (AC-5.7)",
			func(read access, name string) {
				err := read(fsys, name)

				Expect(err).To(HaveOccurred())
				Expect(errors.Is(err, fs.ErrNotExist)).To(BeFalse(), "a not-found error would pass even if the read went outside")
			},
			Entry("Open, relative link", access(openAndRead), "relative-escape.md"),
			Entry("ReadFile, relative link", access(readFile), "relative-escape.md"),
			Entry("Stat, relative link", access(stat), "relative-escape.md"),
			Entry("Open, absolute link", access(openAndRead), "absolute-escape.md"),
			Entry("ReadFile, absolute link", access(readFile), "absolute-escape.md"),
			Entry("Stat, absolute link", access(stat), "absolute-escape.md"),
			Entry("Open, link climbing out of a subdirectory", access(openAndRead), "docs/nested-escape.md"),
			Entry("ReadFile, link climbing out of a subdirectory", access(readFile), "docs/nested-escape.md"),
			Entry("Stat, link climbing out of a subdirectory", access(stat), "docs/nested-escape.md"),
			Entry("Open, link to a sibling sharing the root's name", access(openAndRead), "sibling-escape.md"),
			Entry("ReadFile, link to a sibling sharing the root's name", access(readFile), "sibling-escape.md"),
			Entry("Stat, link to a sibling sharing the root's name", access(stat), "sibling-escape.md"),
			Entry("Open, directory link", access(openAndRead), "outside-dir"),
			Entry("ReadDir, directory link", access(readDir), "outside-dir"),
			Entry("Stat, directory link", access(stat), "outside-dir"),
			Entry("Open, through a directory link", access(openAndRead), "outside-dir/secret.md"),
			Entry("ReadFile, through a directory link", access(readFile), "outside-dir/secret.md"),
			Entry("Stat, through a directory link", access(stat), "outside-dir/secret.md"),
			Entry("Lstat, through a directory link", access(lstat), "outside-dir/secret.md"),
			Entry("ReadLink, through a directory link", access(readLink), "outside-dir/inner-link.md"),
			Entry("Open, link loop", access(openAndRead), "loop-a"),
			Entry("ReadFile, link loop", access(readFile), "loop-a"),
			Entry("Stat, link loop", access(stat), "loop-a"),
		)
	})

	When("a caller names a path that is not a valid fs.FS name", func() {
		DescribeTable("refuses it as invalid",
			func(read access, name string) { Expect(read(fsys, name)).To(MatchError(fs.ErrInvalid)) },
			Entry("Open ..", access(openAndRead), ".."),
			Entry("ReadFile through ..", access(readFile), "../outside/secret.md"),
			Entry("ReadDir of an absolute path", access(readDir), "/etc"),
			Entry("Open of an absolute path", access(openAndRead), "/etc/hostname"),
			Entry("ReadFile of an absolute path", access(readFile), "/etc/hostname"),
			Entry("Stat of an absolute path", access(stat), "/etc/hostname"),
			Entry("Lstat of an absolute path", access(lstat), "/etc/hostname"),
			Entry("ReadLink of an absolute path", access(readLink), "/etc/hostname"),
			Entry("Stat with an empty element", access(stat), "docs//inside-link.md"),
			Entry("Lstat with a leading ./", access(lstat), "./AGENTS.md"),
			Entry("ReadLink with a trailing slash", access(readLink), "docs/"),
		)
	})

	When("a caller asks about a symbolic link itself", func() {
		It("returns the link's target text without following it, as fs.ReadLinkFS (DR-2)", func() {
			Expect(fs.ReadLink(fsys, "relative-escape.md")).To(Equal("../outside/secret.md"))
		})

		It("returns '/' for text that names the host path, which the library reads as absolute (review round 2, R2-M7)", func() {
			text, err := fs.ReadLink(fsys, "absolute-escape.md")

			Expect(err).NotTo(HaveOccurred())
			Expect(text).To(Equal("/"))
			Expect(text).NotTo(ContainSubstring(outside))
		})

		It("reports the link, not its target, from Lstat (DR-2)", func() {
			info, err := fs.Lstat(fsys, "relative-escape.md")

			Expect(err).NotTo(HaveOccurred())
			Expect(info.Mode() & fs.ModeSymlink).NotTo(BeZero())
		})
	})

	When("doctor runs over the opened directory", func() {
		It("reports that link facts were available (DR-2)", func() {
			report, err := doctor.Run(context.Background(), doctor.Input{FS: fsys})

			Expect(err).NotTo(HaveOccurred())
			Expect(report.Inputs.LinkFacts).To(BeTrue())
		})
	})

	When("the caller closes it", func() {
		It("serves no further reads", func() {
			Expect(fsys.Close()).To(Succeed())

			Expect(readFile(fsys, "AGENTS.md")).NotTo(Succeed())
		})
	})
})

var _ = Describe("osfs.Open on a directory that does not exist", func() {
	It("returns an error", func() {
		_, err := osfs.Open(filepath.Join(GinkgoT().TempDir(), "missing"))

		Expect(err).To(HaveOccurred())
	})
})

var _ = Describe("an osfs.FS that Open did not return", func() {
	DescribeTable("refuses every access as invalid instead of panicking",
		func(fsys *osfs.FS, read access) { Expect(read(fsys, "AGENTS.md")).To(MatchError(fs.ErrInvalid)) },
		Entry("nil, Open", (*osfs.FS)(nil), access(openAndRead)),
		Entry("nil, ReadFile", (*osfs.FS)(nil), access(readFile)),
		Entry("nil, ReadDir", (*osfs.FS)(nil), access(readDir)),
		Entry("nil, Stat", (*osfs.FS)(nil), access(stat)),
		Entry("nil, Lstat", (*osfs.FS)(nil), access(lstat)),
		Entry("nil, ReadLink", (*osfs.FS)(nil), access(readLink)),
		Entry("zero value, Open", &osfs.FS{}, access(openAndRead)),
	)

	It("closes without error", func() {
		Expect((*osfs.FS)(nil).Close()).To(Succeed())
		Expect((&osfs.FS{}).Close()).To(Succeed())
	})
})

var _ = Describe("osfs.FS's method set", func() {
	It("is exactly the read methods and Close, so embedding a writable *os.Root would fail here (AC-5.7, DR-22)", func() {
		fsType := reflect.TypeFor[*osfs.FS]()
		var methods []string
		for i := range fsType.NumMethod() {
			methods = append(methods, fsType.Method(i).Name)
		}

		Expect(slices.Sorted(slices.Values(methods))).To(Equal([]string{"Close", "Lstat", "Open", "ReadDir", "ReadFile", "ReadLink", "Stat"}))
	})
})

var _ = Describe("a run over osfs", func() {
	It("may list folders in parallel, and gives the report of a run that does not", func() {
		dir := GinkgoT().TempDir()
		for folder := range 40 {
			name := filepath.Join(dir, "teams", strconv.Itoa(folder), "src")
			Expect(os.MkdirAll(name, 0o755)).To(Succeed())
			Expect(os.WriteFile(filepath.Join(name, "CLAUDE.md"), []byte("@missing.md\n"), 0o644)).To(Succeed())
		}
		disk, err := osfs.Open(dir)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(disk.Close)

		got, err := doctor.Run(context.Background(), doctor.Input{FS: disk, ParallelReads: true})
		Expect(err).NotTo(HaveOccurred())
		want, err := doctor.Run(context.Background(), doctor.Input{FS: os.DirFS(dir)})
		Expect(err).NotTo(HaveOccurred())

		Expect(got).To(Equal(want))
	})
})
