package projectmodel_test

import (
	"testing/fstest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/projectmodel"
)

var _ = Describe("the limits of Go module discovery (#1498)", func() {
	const manifest = "module example.com/m\n\ngo 1.25\n"

	// Six walk entries: the root, "a", "a/go.mod", "b", "b/go.mod" and "notes.txt".
	snapshot := fstest.MapFS{
		"a/go.mod":  {Data: []byte(manifest)},
		"b/go.mod":  {Data: []byte(manifest)},
		"notes.txt": {Data: []byte("not read")},
	}

	discover := func(budgets projectmodel.GoBudgets) projectmodel.RootDiscoveryResult {
		result, err := projectmodel.DiscoverGoRoots(snapshot, budgets)
		Expect(err).NotTo(HaveOccurred())
		return result
	}

	stopMessage := func(result projectmodel.RootDiscoveryResult) string {
		for _, diagnostic := range result.Coverage.Diagnostics {
			if diagnostic.Code == projectmodel.DiagRootIncomplete {
				return diagnostic.Message
			}
		}
		return ""
	}

	DescribeTable("is complete at each limit",
		func(budgets projectmodel.GoBudgets) {
			Expect(discover(budgets).Complete).To(BeTrue())
		},
		Entry("manifest files (SCAN-3)", projectmodel.GoBudgets{MaxManifestFiles: 2}),
		Entry("manifest bytes (SCAN-3)", projectmodel.GoBudgets{MaxManifestBytes: int64(2 * len(manifest))}),
		Entry("walk entries (SCAN-3)", projectmodel.GoBudgets{MaxWalkEntries: 6}),
		Entry("files that are not manifests count against neither (SCAN-2)", projectmodel.GoBudgets{MaxInputFiles: 1, MaxInputBytes: 1}),
	)

	DescribeTable("is incomplete one over each limit and names it",
		func(budgets projectmodel.GoBudgets, named string) {
			result := discover(budgets)

			Expect(result.Complete).To(BeFalse())
			Expect(stopMessage(result)).To(ContainSubstring(named))
		},
		Entry("manifest files (SCAN-3, SCAN-4)", projectmodel.GoBudgets{MaxManifestFiles: 1}, "more than 1 go.mod and go.work files"),
		Entry("manifest bytes (SCAN-3, SCAN-4)", projectmodel.GoBudgets{MaxManifestBytes: int64(2*len(manifest)) - 1}, "more than 59 bytes of go.mod and go.work content"),
		Entry("walk entries (SCAN-3, SCAN-4)", projectmodel.GoBudgets{MaxWalkEntries: 5}, "more than 5 files and directories"),
	)
})

var _ = Describe("the Go source byte limit (#1498)", func() {
	const source = "package p\n"

	build := func(snapshot fstest.MapFS, limit int) (complete bool, message string) {
		model, err := projectmodel.BuildGoModel(snapshot, testMeta(), projectmodel.GoBuildOptions{
			Budgets: projectmodel.GoBudgets{MaxInputBytes: int64(limit)},
		})
		Expect(err).NotTo(HaveOccurred())
		for _, diagnostic := range model.Coverage.Diagnostics {
			if diagnostic.Code == projectmodel.DiagFileBudgetExceeded {
				message = diagnostic.Message
			}
		}
		return model.Coverage.Complete, message
	}

	snapshot := fstest.MapFS{
		"a/go.mod":  {Data: []byte("module example.com/a\n\ngo 1.25\n")},
		"a/one.go":  {Data: []byte(source)},
		"a/two.go":  {Data: []byte(source)},
		"b/go.mod":  {Data: []byte("module example.com/b\n\ngo 1.25\n")},
		"b/only.go": {Data: []byte(source)},
	}

	It("is complete at the limit (SCAN-3)", func() {
		complete, _ := build(snapshot, 3*len(source))

		Expect(complete).To(BeTrue())
	})

	It("is incomplete one byte under what the sources hold, names the limit and offers a module that fits (SCAN-3, SCAN-4)", func() {
		complete, message := build(snapshot, 3*len(source)-1)

		Expect(complete).To(BeFalse())
		Expect(message).To(ContainSubstring("more than 29 bytes"))
		Expect(message).To(ContainSubstring(`narrow the policy's roots, for example to "`))
	})

	It("offers no narrowing when no module fits (SCAN-4)", func() {
		_, message := build(snapshot, len(source)-1)

		Expect(message).To(ContainSubstring("No setting or command raises this limit"))
		Expect(message).NotTo(ContainSubstring("narrow"))
	})
})
