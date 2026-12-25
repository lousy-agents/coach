package osfs_test

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	"github.com/lousy-agents/coach/pkg/doctor/osfs"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// windowsRootFS answers as os.Root's FS does on Windows, by Go's source (os/root.go, os/root_windows.go): fs.ErrInvalid
// for a name that holds a \, an error of no kind package fs names for one that holds another character no Windows name
// can, and what is at the path without the dots and spaces its names end in.
type windowsRootFS struct{ fstest.MapFS }

func (w windowsRootFS) refused(op, name string) error {
	switch {
	case strings.Contains(name, `\`):
		return &fs.PathError{Op: op, Path: name, Err: fs.ErrInvalid}
	case strings.ContainsAny(name, "<>:\"|?*\x01\x1f"):
		return &fs.PathError{Op: op, Path: name, Err: errors.New("The filename, directory name, or volume label syntax is incorrect.")}
	}
	return nil
}

func (w windowsRootFS) Lstat(name string) (fs.FileInfo, error) {
	if err := w.refused("lstat", name); err != nil {
		return nil, err
	}
	return w.MapFS.Lstat(withoutLastDots(name))
}

func (w windowsRootFS) Open(name string) (fs.File, error) {
	if err := w.refused("open", name); err != nil {
		return nil, err
	}
	return w.MapFS.Open(withoutLastDots(name))
}

func withoutLastDots(path string) string {
	names := strings.Split(path, "/")
	for i, name := range names {
		if trimmed := strings.TrimRight(name, ". "); trimmed != "" {
			names[i] = trimmed
		}
	}
	return strings.Join(names, "/")
}

var _ = Describe("osfs on Windows, for a name no Windows file can have (AC-1.3, AC-5.2; review round 3, R3-M3)", func() {
	DescribeTable("gives the report another OS gives",
		func(reference string) {
			tree := fstest.MapFS{"CLAUDE.md": {Data: []byte(reference + "\n")}, "docs/a.md": {}, "docs/b.png": {}}

			onWindows, err := doctor.Run(context.Background(), doctor.Input{FS: osfs.OverWindows(windowsRootFS{tree})})
			Expect(err).NotTo(HaveOccurred())
			elsewhere, err := doctor.Run(context.Background(), doctor.Input{FS: tree})
			Expect(err).NotTo(HaveOccurred())

			Expect(onWindows).To(Equal(elsewhere))
			Expect(onWindows.Complete).To(BeTrue())
		},
		Entry(`a link written with \, to a file that is there with /`, `[a](docs\a.md)`),
		Entry(`a link written with \ to nothing`, `[a](docs\gone.md)`),
		Entry("a query after a missing file", "[a](docs/gone.png?raw=true)"),
		Entry("a query after a file that is there", "[a](docs/b.png?raw=true)"),
		Entry("a line number after a missing file", "[a](docs/gone.md:12)"),
		Entry("a line number after a file that is there", "[a](docs/a.md:12)"),
		Entry("a glob", "[a](docs/*.md)"),
		Entry("angle brackets, quotes and a bar", `[a](docs/\<a\>.md) [b](docs/a"b.md) [c](docs/a|b.md)`),
		Entry("a control byte", "[a](docs/%01.md) [b](docs/%1f.md)"),
		Entry("a name that ends in a dot", "[a](docs/a.md.)"),
		Entry("a name that ends in a space", "[a](docs/a.md%20)"),
		Entry("a folder that no Windows file system holds", "[a](docs/what?/a.md) [b](docs/a%3Ab/a.md)"),
		Entry(`an import written with \`, `@docs\a.md`),
		Entry("a missing file, whose name is an ordinary one", "[a](docs/gone.md)"),
	)

	DescribeTable("finds nothing by such a name, whatever is asked about it",
		func(read access) {
			fsys := osfs.OverWindows(windowsRootFS{fstest.MapFS{"docs/a.md": {}, "a": {}}})

			for _, name := range []string{`docs\a.md`, "docs/a?.md", "a*", "a:b", "a<", "a>", `a"`, "a|", "a\x00", "a\x1f", "docs./a.md", "docs /a.md", "a.", "a "} {
				Expect(read(fsys, name)).To(MatchError(fs.ErrNotExist), "%q", name)
			}
		},
		Entry("Open", access(openAndRead)),
		Entry("ReadFile", access(readFile)),
		Entry("ReadDir", access(readDir)),
		Entry("Stat", access(stat)),
		Entry("Lstat", access(lstat)),
		Entry("ReadLink", access(readLink)),
	)

	It("reads a name with any other character, and the folder itself", func() {
		tree := fstest.MapFS{"docs/a .b-c_(1) é'#%&+;=@[]{}!~$^`,.md": {}, ".x": {}, "..y": {}}
		fsys := osfs.OverWindows(windowsRootFS{tree})

		for name := range tree {
			Expect(readFile(fsys, name)).To(Succeed(), name)
		}
		Expect(readDir(fsys, ".")).To(Succeed())
	})

	It("reads a file by such a name on an OS that holds it", func() {
		const name = `docs\a?.md.`
		dir := GinkgoT().TempDir()
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o600); err != nil {
			Skip("this file system cannot hold a file of that name, as Windows cannot")
		}
		fsys, err := osfs.Open(dir)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(fsys.Close)

		Expect(readFile(fsys, name)).To(Succeed())
	})

	It("still refuses a path that is not valid, which could lead out of the folder", func() {
		Expect(lstat(osfs.OverWindows(fstest.MapFS{}), "../a?")).To(MatchError(fs.ErrInvalid))
	})
})
