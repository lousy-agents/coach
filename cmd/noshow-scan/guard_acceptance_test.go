package main

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"testing/fstest"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// unlistable is a folder that opens and then cannot be listed, as one on a failing or network file system can.
type unlistable struct{ fstest.MapFS }

func (unlistable) ReadDir(string) ([]fs.DirEntry, error) {
	return nil, errors.New("input/output error")
}

func (unlistable) Close() error { return nil }

func (f *failure) reason() string { return f.cause }

var _ = Describe("guards that no request on a local disk reaches", func() {
	It("escapes every control character of a cause before it reaches stderr", func() {
		var stderr bytes.Buffer

		refused("a\x1b[31m\nb\r\u202ec\xff").writeTo(&stderr)

		Expect(stderr.String()).To(HavePrefix("noshow-scan: a" + `\x1b[31m\nb\r\u202ec\xff` + "\nnext step: "))
	})

	It("ignores everything below a listed folder, whether or not the folder was asked about first", func() {
		list, failed := newIgnoredList([]string{"out/"})
		Expect(failed).To(BeNil())

		Expect(list.Ignored("out/deep/a.md", false)).To(BeTrue())
		Expect(list.Ignored("outside/a.md", false)).To(BeFalse())
	})

	It("ends at the deadline a call to the file system that never returns", func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()
		blocked := make(chan struct{})
		DeferCleanup(func() { close(blocked) })
		done := make(chan *failure, 1)

		go func() {
			_, failed := scan(ctx, request{root: "/hung"}, func(string) (repository, error) {
				<-blocked
				return nil, errors.New("released")
			})
			done <- failed
		}()

		Eventually(done, time.Second).Should(Receive(WithTransform((*failure).reason, ContainSubstring("deadline"))))
	})

	It("gives no report for a root that opens and cannot be listed", func() {
		_, failed := scan(context.Background(), request{root: "/broken"}, func(string) (repository, error) {
			return unlistable{fstest.MapFS{}}, nil
		})

		Expect(failed.reason()).To(ContainSubstring("could not be scanned"))
	})

	It("gives no answer for a deadline that passes while the report is written out", func() {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		body, failed := encode(ctx, struct{}{})

		Expect(body).To(BeNil())
		Expect(failed.reason()).To(ContainSubstring("deadline"))
	})
})
