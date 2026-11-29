package projectmodel_test

import (
	"errors"
	"fmt"
	"io/fs"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/projectmodel"
)

// unreadableFS is a snapshot in which one file cannot be read.
type unreadableFS struct {
	fs.FS
	unreadable string
}

func (f unreadableFS) ReadFile(name string) ([]byte, error) {
	if name == f.unreadable {
		return nil, errors.New("the object is missing")
	}
	return fs.ReadFile(f.FS, name)
}

func mixedGoSnapshot() fs.FS {
	files := map[string]string{"pkg/broken/b.go": brokenGoSource, "pkg/gone/g.go": importsFmt}
	for i := 0; i < 30; i++ {
		switch i % 3 {
		case 0:
			files[fmt.Sprintf("pkg/f%02d/f.go", i)] = importsFmt
		case 1:
			files[fmt.Sprintf("pkg/f%02d/f.go", i)] = importsOS
		default:
			files[fmt.Sprintf("pkg/f%02d/f.go", i)] = fmt.Sprintf("package p\n\nimport \"strings\"\n\nconst N%02d = 1\n", i)
		}
	}
	return unreadableFS{FS: memoSnapshot(files), unreadable: "pkg/gone/g.go"}
}

func buildWith(snapshot fs.FS, options projectmodel.GoBuildOptions) projectmodel.Model {
	GinkgoHelper()
	model, err := projectmodel.BuildGoModel(snapshot, testMeta(), options)
	Expect(err).NotTo(HaveOccurred())
	return model
}

var _ = Describe("BuildGoModel with several workers analysing files at once (GitHub issue #976)", func() {
	DescribeTable("builds the model that one worker builds, in the same order",
		func(budgets projectmodel.GoBudgets) {
			snapshot := mixedGoSnapshot()
			one := buildWith(snapshot, projectmodel.GoBuildOptions{Workers: 1, Budgets: budgets})

			for _, workers := range []int{2, 8, 0} {
				many := buildWith(snapshot, projectmodel.GoBuildOptions{Workers: workers, Budgets: budgets})
				Expect(many).To(Equal(one), "%d workers", workers)
			}
			Expect(one.Files).NotTo(BeEmpty())
		},
		Entry("with no budget", projectmodel.GoBudgets{}),
		Entry("with a file budget that ends the list part way", projectmodel.GoBudgets{MaxInputFiles: 11}),
		Entry("with a byte budget that ends the list part way", projectmodel.GoBudgets{MaxInputBytes: 400}),
	)

	It("reports a file that does not parse and a file that cannot be read, each as the one worker reports it", func() {
		model := buildWith(mixedGoSnapshot(), projectmodel.GoBuildOptions{Workers: 8})

		Expect(model.Coverage.Diagnostics).To(ContainElement(And(HaveField("Code", projectmodel.DiagFileSyntaxError), HaveField("Path", "pkg/broken/b.go"))))
		Expect(model.Coverage.Diagnostics).To(ContainElement(And(HaveField("Code", projectmodel.DiagFileUnavailable), HaveField("Path", "pkg/gone/g.go"))))
	})

	It("shares a memo between workers without analysing a file's bytes more than once", func() {
		snapshot := mixedGoSnapshot()
		memo := projectmodel.NewGoAnalysisMemo()

		buildWith(snapshot, projectmodel.GoBuildOptions{Workers: 8, Memo: memo})

		Expect(memo.Analyses()+memo.Reused()).To(Equal(31), "each of the 31 files that can be read is analysed or reuses an analysis")
		Expect(memo.Analyses()).To(Equal(13), "one for each distinct source: ten that differ by a constant, the fmt source, the os source, and the broken one")
		Expect(memo.Reused()).To(Equal(18), "nine more of the fmt source and nine more of the os source")
	})
})
