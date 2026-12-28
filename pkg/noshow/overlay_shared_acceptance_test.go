package noshow_test

import (
	"context"
	"fmt"
	"io/fs"
	"sync/atomic"
	"testing/fstest"
	"time"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("An Overlay that several runs share (review round 2)", func() {
	edit := map[string][]byte{"CLAUDE.md": []byte("new")}

	It("does not keep a run waiting for the edits that another one makes", func() {
		blocked, held := make(chan struct{}), make(chan struct{})
		var once atomic.Bool
		tree := fstest.MapFS{"CLAUDE.md": file("x")}
		over := overlay(answeringFS{MapFS: tree, answer: func(name string) (fs.FileInfo, error) {
			if once.CompareAndSwap(false, true) {
				close(held)
				<-blocked
			}
			return tree.Lstat(name)
		}}, edit, nil)
		done := make(chan error)
		go func() {
			_, err := noshow.Run(context.Background(), noshow.Input{FS: over})
			done <- err
		}()
		<-held
		ctx, cancel := context.WithCancel(context.Background())
		cancelled := make(chan error, 1)
		go func() {
			_, err := noshow.Run(ctx, noshow.Input{FS: over})
			cancelled <- err
		}()
		time.Sleep(20 * time.Millisecond)
		cancel()

		Eventually(cancelled).Should(Receive(MatchError(context.Canceled)))
		close(blocked)
		Eventually(done).Should(Receive(BeNil()))
	})

	It("keeps the deletions when a run is cancelled between them", func() {
		tree, deleted := fstest.MapFS{"keep.md": file("")}, []string{}
		for i := range 40 {
			tree[fmt.Sprintf("d%d.md", i)] = file("")
			deleted = append(deleted, fmt.Sprintf("d%d.md", i))
		}
		ctx, cancel := context.WithCancel(GinkgoT().Context())
		calls := 0
		over := overlay(answeringFS{MapFS: tree, answer: func(name string) (fs.FileInfo, error) {
			if calls++; calls == 10 {
				cancel()
			}
			return tree.Lstat(name)
		}}, nil, deleted)

		_, err := noshow.Run(ctx, noshow.Input{FS: over})

		Expect(err).To(MatchError(context.Canceled))
		Expect(namesIn(over, ".")).To(Equal([]string{"keep.md"}))
	})

	It("is run again after an error that passed, although it refused an edit for it", func() {
		tree := fstest.MapFS{".claude/rules": link("../shared"), "shared/a.md": file("x")}
		over := overlay(failingOnceAt(tree, ".claude/rules"), map[string][]byte{".claude/rules/a.md": []byte("y")}, nil)
		_, err := noshow.Run(GinkgoT().Context(), noshow.Input{FS: over})
		Expect(err).To(MatchError(noshow.ErrInvalidInput))

		_, err = noshow.Run(GinkgoT().Context(), noshow.Input{FS: over})

		Expect(err).NotTo(HaveOccurred())
		Expect(contentAt(over, "shared/a.md")).To(Equal("y"))
	})

	It("keeps a deletion above an overlay whose edit was refused for an error that passed", func() {
		tree := fstest.MapFS{".claude/rules": link("../shared"), "shared/b.md": file("x")}
		lower := overlay(failingOnceAt(tree, ".claude/rules"), map[string][]byte{".claude/rules/a.md": []byte("y")}, nil)
		over := overlay(lower, nil, []string{"shared/a.md"})
		_, err := noshow.Run(GinkgoT().Context(), noshow.Input{FS: over})
		Expect(err).To(MatchError(noshow.ErrInvalidInput))

		_, err = noshow.Run(GinkgoT().Context(), noshow.Input{FS: over})

		Expect(err).NotTo(HaveOccurred())
		Expect(namesIn(over, "shared")).To(Equal([]string{"b.md"}))
	})

	It("answers that a path is invalid where the file system below answers nothing", func() {
		over := overlay(answeringFS{MapFS: fstest.MapFS{}, answer: func(string) (fs.FileInfo, error) { return nil, nil }}, edit, nil)

		_, err := fs.Lstat(over, "a.md")

		Expect(err).To(MatchError(fs.ErrInvalid))
	})
})

func failingOnceAt(tree fstest.MapFS, failing string) fs.FS {
	failed := false
	return answeringFS{MapFS: tree, answer: func(name string) (fs.FileInfo, error) {
		if name == failing && !failed {
			failed = true
			return nil, fs.ErrPermission
		}
		return tree.Lstat(name)
	}}
}
