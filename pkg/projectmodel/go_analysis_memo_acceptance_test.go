package projectmodel_test

import (
	"io/fs"
	"testing/fstest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/projectmodel"
)

const (
	memoModule     = "module example.com/app\n\ngo 1.25\n"
	importsFmt     = "package p\n\nimport \"fmt\"\n\nfunc F() { fmt.Println() }\n"
	importsOS      = "package p\n\nimport \"os\"\n\nfunc F() { _ = os.Args }\n"
	importsStrings = "package p\n\nimport \"strings\"\n\nfunc F() { _ = strings.ToLower }\n"
	importsBufio   = "package p\n\nimport \"bufio\"\n\nfunc F() { _ = bufio.NewReader }\n"
	brokenGoSource = "package p\n\nfunc F( {\n"
)

func memoSnapshot(files map[string]string) fs.FS {
	snapshot := fstest.MapFS{"go.mod": {Data: []byte(memoModule)}}
	for name, contents := range files {
		snapshot[name] = &fstest.MapFile{Data: []byte(contents)}
	}
	return snapshot
}

func buildWithMemo(snapshot fs.FS, memo *projectmodel.GoAnalysisMemo) projectmodel.Model {
	GinkgoHelper()
	model, err := projectmodel.BuildGoModel(snapshot, testMeta(), projectmodel.GoBuildOptions{Memo: memo})
	Expect(err).NotTo(HaveOccurred())
	return model
}

func importTargets(model projectmodel.Model, site string) []string {
	var targets []string
	for _, edge := range model.ImportEdges {
		if len(edge.Site) >= len(site) && edge.Site[:len(site)] == site {
			targets = append(targets, edge.To)
		}
	}
	return targets
}

var _ = Describe("BuildGoModel with a memo shared by the two sides of one run (GitHub issue #976)", func() {
	When("the second revision differs from the first in one file", func() {
		It("analyses the bytes of the unchanged files once and the changed file's own bytes", func() {
			memo := projectmodel.NewGoAnalysisMemo()
			head := memoSnapshot(map[string]string{"pkg/a/a.go": importsFmt, "pkg/b/b.go": importsOS, "pkg/c/c.go": importsStrings})
			base := memoSnapshot(map[string]string{"pkg/a/a.go": importsFmt, "pkg/b/b.go": importsBufio, "pkg/c/c.go": importsStrings})

			buildWithMemo(head, memo)
			second := buildWithMemo(base, memo)

			Expect(memo.Analyses()).To(Equal(4), "three files for the first revision and one changed file for the second")
			Expect(memo.Reused()).To(Equal(2))
			Expect(importTargets(second, "pkg/b/b.go:")).To(Equal([]string{"bufio"}), "the changed file is read from its own bytes")
		})
	})

	When("a path holds different bytes in the two revisions", func() {
		It("never takes the first revision's analysis for the second's", func() {
			memo := projectmodel.NewGoAnalysisMemo()

			first := buildWithMemo(memoSnapshot(map[string]string{"pkg/a/a.go": importsFmt}), memo)
			second := buildWithMemo(memoSnapshot(map[string]string{"pkg/a/a.go": importsOS}), memo)

			Expect(importTargets(first, "pkg/a/a.go:")).To(Equal([]string{"fmt"}))
			Expect(importTargets(second, "pkg/a/a.go:")).To(Equal([]string{"os"}))
			Expect(memo.Reused()).To(Equal(0))
		})
	})

	When("two paths hold the same bytes", func() {
		It("analyses them once, and each file's edges carry its own package and site", func() {
			memo := projectmodel.NewGoAnalysisMemo()

			model := buildWithMemo(memoSnapshot(map[string]string{"pkg/a/a.go": importsFmt, "pkg/b/b.go": importsFmt}), memo)

			Expect(memo.Analyses()).To(Equal(1))
			Expect(memo.Reused()).To(Equal(1))
			Expect(model.ImportEdges).To(ConsistOf(
				projectmodel.ImportEdge{From: "package:pkg/a", To: "fmt", Kind: "stdlib", Site: "pkg/a/a.go:3"},
				projectmodel.ImportEdge{From: "package:pkg/b", To: "fmt", Kind: "stdlib", Site: "pkg/b/b.go:3"},
			))
		})
	})

	When("a file does not parse", func() {
		It("is analysed again by the second revision, because a failed analysis is not stored", func() {
			memo := projectmodel.NewGoAnalysisMemo()
			snapshot := memoSnapshot(map[string]string{"pkg/a/a.go": brokenGoSource})

			first := buildWithMemo(snapshot, memo)
			second := buildWithMemo(snapshot, memo)

			Expect(memo.Reused()).To(Equal(0))
			Expect(memo.Analyses()).To(Equal(2))
			Expect(second.Coverage.Diagnostics).To(Equal(first.Coverage.Diagnostics))
			Expect(second.Coverage.Diagnostics).To(ContainElement(HaveField("Code", projectmodel.DiagFileSyntaxError)))
		})
	})

	When("a model is built with a memo that already holds the same bytes", func() {
		It("is the model that is built with no memo", func() {
			snapshot := memoSnapshot(map[string]string{"pkg/a/a.go": importsFmt, "pkg/b/b.go": importsOS, "pkg/c/c.go": brokenGoSource})
			memo := projectmodel.NewGoAnalysisMemo()
			buildWithMemo(snapshot, memo)

			withMemo := buildWithMemo(snapshot, memo)
			without := buildWithMemo(snapshot, nil)

			Expect(withMemo).To(Equal(without))
		})
	})

	When("several calls share one memo at the same time", func() {
		It("each builds the model that a call with no memo builds", func() {
			snapshot := memoSnapshot(map[string]string{"pkg/a/a.go": importsFmt, "pkg/b/b.go": importsOS, "pkg/c/c.go": importsFmt})
			want := buildWithMemo(snapshot, nil)
			memo := projectmodel.NewGoAnalysisMemo()
			models := make(chan projectmodel.Model, 8)

			for range 8 {
				go func() {
					defer GinkgoRecover()
					models <- buildWithMemo(snapshot, memo)
				}()
			}

			for range 8 {
				Expect(<-models).To(Equal(want))
			}
			Expect(memo.Analyses() + memo.Reused()).To(Equal(8 * 3))
		})
	})
})
