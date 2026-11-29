package codesignalcli

import (
	"context"
	"io/fs"

	"github.com/lousy-agents/coach/internal/codesignalcli/internal/gitfixture"
	"github.com/lousy-agents/coach/internal/codesignalcli/policyref"
	"github.com/lousy-agents/coach/internal/codesignalcli/projectconfig"
	"github.com/lousy-agents/coach/internal/codesignalcli/revisionfs"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// releaseCountingSnapshot is the committed file system of a revision that counts how often its process is ended.
type releaseCountingSnapshot struct {
	fs.FS
	released *int
}

func (s releaseCountingSnapshot) Close() error {
	*s.released++
	revisionfs.Release(s.FS)
	return nil
}

var _ = Describe("the Go project backend ends the git process that read a revision's files once it has built that revision's model (GitHub issue #976)", func() {
	It("ends the process of the head snapshot it was handed", func() {
		dir := gitfixture.Init(GinkgoT())
		gitfixture.CommitFile(GinkgoT(), dir, "go.mod", "module example.com/app\n\ngo 1.25\n")
		sha := gitfixture.CommitFile(GinkgoT(), dir, "pkg/handlers/handlers.go", "package handlers\n\nfunc Handler() {}\n")
		released := 0
		request := ProjectBackendRequest{
			Dir:          dir,
			HeadRevision: sha,
			Baseline:     true,
			Policy:       policyref.Discovered("project.json"),
			Config:       goLayerBypassSearchConfigJSON,
			ConfigDigest: projectconfig.Digest(goLayerBypassSearchConfigJSON),
			Language:     "go",
			HeadSnapshot: func(dir, revision string) (fs.FS, error) {
				snapshot, err := revisionfs.New(dir, revision)
				return releaseCountingSnapshot{FS: snapshot, released: &released}, err
			},
		}

		_, err := NewGoProjectBackend().Analyze(context.Background(), request)

		Expect(err).NotTo(HaveOccurred())
		Expect(released).To(BeNumerically(">=", 1), "the head snapshot's git process was left to the end of the program")
	})
})
