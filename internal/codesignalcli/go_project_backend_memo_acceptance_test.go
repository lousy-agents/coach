package codesignalcli

import (
	"context"
	"fmt"

	"github.com/lousy-agents/coach/internal/codesignalcli/internal/gitfixture"
	"github.com/lousy-agents/coach/internal/codesignalcli/policyref"
	"github.com/lousy-agents/coach/internal/codesignalcli/projectconfig"
	"github.com/lousy-agents/coach/pkg/projectmodel"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	memoSpecConfig = `{"schema_version":"1","roots":["."],"layers":[{"name":"packages","prefixes":["pkg"]}]}`
	memoSpecFiles  = 5
)

func goSourceOf(name, constant string) string {
	return fmt.Sprintf("package %s\n\nconst Value = %q\n", name, constant)
}

var _ = Describe("the Go project backend reads each distinct source once for the two revisions it analyses (GitHub issue #976)", func() {
	It("analyses the files that both revisions hold, and the one that changed, once each", func() {
		dir := gitfixture.Init(GinkgoT())
		gitfixture.CommitFile(GinkgoT(), dir, "go.mod", "module example.com/app\n\ngo 1.25\n")
		var base string
		for i := 0; i < memoSpecFiles; i++ {
			base = gitfixture.CommitFile(GinkgoT(), dir, fmt.Sprintf("pkg/p%d/p.go", i), goSourceOf(fmt.Sprintf("p%d", i), "committed"))
		}
		head := gitfixture.CommitFile(GinkgoT(), dir, "pkg/p0/p.go", goSourceOf("p0", "changed"))
		var shared *projectmodel.GoAnalysisMemo
		original := newGoAnalysisMemo
		newGoAnalysisMemo = func() *projectmodel.GoAnalysisMemo {
			shared = original()
			return shared
		}
		DeferCleanup(func() { newGoAnalysisMemo = original })

		_, err := NewGoProjectBackend().Analyze(context.Background(), ProjectBackendRequest{
			Dir:          dir,
			HeadRevision: head,
			BaseRevision: base,
			Policy:       policyref.Discovered("project.json"),
			Config:       []byte(memoSpecConfig),
			ConfigDigest: projectconfig.Digest([]byte(memoSpecConfig)),
			Language:     "go",
		})

		Expect(err).NotTo(HaveOccurred())
		Expect(shared).NotTo(BeNil(), "the backend made no memo for the two sides to share")
		Expect(shared.Analyses()).To(Equal(memoSpecFiles+1), "the head's files, and the base's one file that the head changed")
		Expect(shared.Reused()).To(Equal(memoSpecFiles-1), "the base's other files take the head's analysis")
	})
})
