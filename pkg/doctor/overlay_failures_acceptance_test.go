package doctor_test

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing/fstest"
	"time"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// answeringFS answers each Lstat with answer.
type answeringFS struct {
	fstest.MapFS
	answer func(name string) (fs.FileInfo, error)
}

func (a answeringFS) Lstat(name string) (fs.FileInfo, error) { return a.answer(name) }

var _ = Describe("An Input over an Overlay whose file system or context fails (DR-22)", func() {
	edit := map[string][]byte{"CLAUDE.md": []byte("new")}

	DescribeTable("is run or refused like one without, and never panics", func(answer func(string) (fs.FileInfo, error), paths []string) {
		over := overlay(answeringFS{MapFS: fstest.MapFS{"CLAUDE.md": file("x")}, answer: answer}, edit, nil)

		report, err := doctor.Run(GinkgoT().Context(), doctor.Input{FS: over, Paths: paths})

		Expect(err).To(Or(BeNil(), MatchError(doctor.ErrInvalidInput)))
		if err != nil {
			Expect(err.Error()).NotTo(ContainSubstring("secret"))
		}
		Expect(report.Complete).To(BeFalse())
	},
		Entry("a panic, for one path", func(string) (fs.FileInfo, error) { panic("secret /home/x") }, []string{"CLAUDE.md"}),
		Entry("a panic, for the whole tree", func(string) (fs.FileInfo, error) { panic("secret /home/x") }, nil),
		Entry("no answer, for one path", func(string) (fs.FileInfo, error) { return nil, nil }, []string{"CLAUDE.md"}),
	)

	It("is refused with the reason that a panic below gets elsewhere", func() {
		over := overlay(answeringFS{MapFS: fstest.MapFS{}, answer: func(string) (fs.FileInfo, error) { panic("x") }}, edit, nil)

		_, err := doctor.Run(GinkgoT().Context(), doctor.Input{FS: over, Paths: []string{"CLAUDE.md"}})

		Expect(err).To(MatchError("doctor: invalid input: FS panicked"))
	})

	Describe("a context that has ended", func() {
		var calls atomic.Int64
		counting := func(stop context.CancelFunc, at int64) fs.FS {
			calls.Store(0)
			tree := fstest.MapFS{}
			return answeringFS{MapFS: tree, answer: func(name string) (fs.FileInfo, error) {
				if calls.Add(1) == at {
					stop()
				}
				return tree.Lstat(name)
			}}
		}
		many := map[string][]byte{}
		for i := range 500 {
			many[fmt.Sprintf("d%d/a.md", i)] = nil
		}

		It("reads nothing for one that ended before the run", func() {
			ctx, cancel := context.WithCancel(GinkgoT().Context())
			over := overlay(counting(cancel, -1), many, nil)
			cancel()

			_, err := doctor.Run(ctx, doctor.Input{FS: over})

			Expect(err).To(MatchError(context.Canceled))
			Expect(calls.Load()).To(BeZero())
		})

		It("stops between two edits, and the overlay can be read afterwards", func() {
			ctx, cancel := context.WithCancel(GinkgoT().Context())
			over := overlay(counting(cancel, 20), many, nil)

			_, err := doctor.Run(ctx, doctor.Input{FS: over})

			Expect(err).To(MatchError(context.Canceled))
			Expect(calls.Load()).To(BeNumerically("<", 40))
			Expect(contentAt(over, "d499/a.md")).To(BeEmpty())
			Expect(runOnce(doctor.Input{FS: over}).Facts.FileCount).To(Equal(500))
		})
	})

	It("makes the edits of an overlay below another, and refuses the first that has no place", func() {
		inner := overlay(fstest.MapFS{"CLAUDE.md": file("x")}, map[string][]byte{"CLAUDE.md/x": nil}, nil)
		outer := overlay(inner, map[string][]byte{"b.md": nil}, nil)

		_, err := doctor.Run(GinkgoT().Context(), doctor.Input{FS: outer})

		Expect(err).To(MatchError(ContainSubstring(`edit at "CLAUDE.md/x" cannot be made`)))
	})

	It("deletes nothing at a path below a file, as on disk", func() {
		tree := fstest.MapFS{"CLAUDE.md": file("@gone.md\n")}

		over := overlay(tree, nil, []string{"CLAUDE.md/x", "gone/y"})

		Expect(seenAt(over, "CLAUDE.md")).To(Equal(seenAt(tree, "CLAUDE.md")))
		Expect(namesIn(over, ".")).To(Equal(namesIn(tree, ".")))
	})

	It("keeps to what fs.FS asks for over a folder on disk", func() {
		dir := GinkgoT().TempDir()
		Expect(os.MkdirAll(filepath.Join(dir, "docs"), 0o755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(dir, "docs", "a.md"), []byte("x"), 0o600)).To(Succeed())

		over := overlay(os.DirFS(dir), map[string][]byte{"docs/b.md": []byte("y"), "new/c.md": nil}, []string{"docs/none.md"})

		Expect(fstest.TestFS(over, "docs/a.md", "docs/b.md", "new/c.md")).To(Succeed())
	})
})

var _ = Describe("A scoped run whose context ends (DR-13)", func() {
	It("makes no more than a few calls once it has", func() {
		ctx, cancel := context.WithCancel(GinkgoT().Context())
		tree, paths := fstest.MapFS{}, []string{}
		for i := range 1000 {
			path := fmt.Sprintf("d%d/CLAUDE.md", i)
			tree[path], tree[fmt.Sprintf("d%d/a.md", i)] = file("@a.md\n"), file("")
			paths = append(paths, path)
		}
		calls := 0
		fsys := answeringFS{MapFS: tree, answer: func(name string) (fs.FileInfo, error) {
			if calls++; calls == 5000 {
				cancel()
			}
			return tree.Lstat(name)
		}}

		started := time.Now()
		_, err := doctor.Run(ctx, doctor.Input{FS: fsys, Paths: paths})

		Expect(err).To(MatchError(context.Canceled), "after %s", time.Since(started))
		Expect(calls).To(BeNumerically("<", 5010))
	})
})
