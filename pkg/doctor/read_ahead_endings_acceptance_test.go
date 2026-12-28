package doctor_test

import (
	"context"
	"errors"
	"io/fs"
	"runtime"
	"time"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("what doctor.Run with ParallelReads makes of a caller or an FS that breaks off", func() {
	It("lists no more once the caller cancels, though the walk still waits for a listing", func() {
		ctx, cancel := context.WithCancel(context.Background())
		tree := madeOf(groupsOfFolders(1, 5_000))
		listed := func() int {
			tree.mu.Lock()
			defer tree.mu.Unlock()
			return len(tree.listed)
		}
		listedThen := 0
		tree.held, tree.inside = "a", func(folder string) {
			if folder != "a" {
				time.Sleep(time.Millisecond)
				return
			}
			Eventually(listed).Should(BeNumerically(">", 20))
			cancel()
			listedThen = listed()
		}

		_, err := doctor.Run(ctx, doctor.Input{FS: tree, ParallelReads: true})

		Expect(err).To(MatchError(context.Canceled))
		Expect(listed() - listedThen).To(BeNumerically("<=", 6))
	})

	It("never lists a folder that its listing also calls a link, which the walk takes for a link", func() {
		tree := madeOf(map[string][]string{".": {"a/", "b/"}})
		plain := tree.entries
		tree.entries = func(folder string) []fs.DirEntry {
			if folder != "b" {
				return plain(folder)
			}
			return []fs.DirEntry{fs.FileInfoToDirEntry(indexedInfo{name: "both", mode: fs.ModeDir | fs.ModeSymlink})}
		}
		tree.held = "a"

		runOnce(doctor.Input{FS: tree, ParallelReads: true})

		Expect(tree.listed).NotTo(ContainElement("b/both"))
	})

	When("the FS ends the goroutine that lists a folder ahead, as t.Fatal in a test's FS does", func() {
		It("returns, and refuses the FS", func() {
			tree := madeOf(map[string][]string{".": {"a/", "b/"}})
			begun := make(chan struct{})
			tree.inside = func(folder string) {
				switch folder {
				case "a":
					<-begun
				case "b":
					close(begun)
					runtime.Goexit()
				}
			}
			ended := make(chan error, 1)

			go func() {
				err := errors.New("Run never returned")
				defer func() { ended <- err }()
				_, err = doctor.Run(context.Background(), doctor.Input{FS: tree, ParallelReads: true})
			}()

			Eventually(ended, 5*time.Second).Should(Receive(MatchError(doctor.ErrInvalidInput)))
		})
	})
})
