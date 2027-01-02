package policyproposal_test

import (
	"path"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/internal/policyproposal"
)

// inPackage is one TypeScript file of the package pkg, in dir, with one import statement per entry of imports.
func inPackage(pkg, dir string, imports ...string) policyproposal.File {
	file := typeScript(dir, imports...)
	file.Package = pkg
	return file
}

func typeScript(dir string, imports ...string) policyproposal.File {
	return policyproposal.File{Path: path.Join(dir, "index.ts"), Imports: imports}
}

func prefixes(proposal policyproposal.Proposal) []string {
	var all []string
	for _, layer := range proposal.Layers {
		all = append(all, layer.Prefixes...)
	}
	return all
}

var _ = Describe("Proposing layers in a repository that holds npm packages", func() {
	It("MONO-1: makes each package a layer where packages import each other, and follows the imports between them", func() {
		proposal := policyproposal.Derive([]policyproposal.File{
			inPackage("apps/web", "apps/web/src/pages", "packages/ui/src", "packages/core/src"),
			inPackage("packages/ui", "packages/ui/src", "packages/core/src"),
			inPackage("packages/core", "packages/core/src"),
		})

		Expect(forbidden(proposal)).To(Equal([]string{"packages-core -> apps-web", "packages-core -> packages-ui", "packages-ui -> apps-web"}))
		Expect(prefixes(proposal)).To(Equal([]string{"apps/web", "packages/core", "packages/ui"}))
	})

	It("MONO-1: makes each package a layer where code outside every package imports one", func() {
		proposal := policyproposal.Derive([]policyproposal.File{
			typeScript("src/routes", "packages/ui/src"),
			inPackage("packages/ui", "packages/ui/src"),
		})

		Expect(forbidden(proposal)).To(Equal([]string{"packages-ui -> src-routes"}))
		Expect(prefixes(proposal)).To(Equal([]string{"packages/ui", "src/routes"}))
	})

	It("MONO-1: makes each package a layer where a package imports code outside every package", func() {
		proposal := policyproposal.Derive([]policyproposal.File{
			inPackage("packages/ui", "packages/ui/src", "shared"),
			typeScript("shared"),
		})

		Expect(forbidden(proposal)).To(Equal([]string{"shared -> packages-ui"}))
	})

	It("takes the folders inside each package where no import crosses a package", func() {
		proposal := policyproposal.Derive([]policyproposal.File{
			inPackage("apps/a", "apps/a/src/routes", "apps/a/src/db"),
			inPackage("apps/a", "apps/a/src/db"),
			inPackage("apps/b", "apps/b/src/routes", "apps/b/src/db"),
			inPackage("apps/b", "apps/b/src/db"),
		})

		Expect(forbidden(proposal)).To(Equal([]string{"apps-a-src-db -> apps-a-src-routes", "apps-b-src-db -> apps-b-src-routes"}))
	})

	It("keeps a folder that is already finer than its package", func() {
		proposal := policyproposal.Derive([]policyproposal.File{
			inPackage("web", "web/admin/pages/list", "web/admin/store"),
			inPackage("web", "web/admin/store"),
		})

		Expect(prefixes(proposal)).To(Equal([]string{"web/admin/pages", "web/admin/store"}))
	})

	It("MONO-1: does not let a folder that holds packages become one layer over them", func() {
		proposal := policyproposal.Derive([]policyproposal.File{
			typeScript("packages"),
			typeScript("packages/config", "packages/core/src"),
			inPackage("packages/ui", "packages/ui/src", "packages/core/src"),
			inPackage("packages/core", "packages/core/src"),
		})

		Expect(prefixes(proposal)).To(Equal([]string{"packages/config", "packages/core", "packages/ui"}))
	})

	It("MONO-1: keeps a package that holds another package as one layer", func() {
		proposal := policyproposal.Derive([]policyproposal.File{
			inPackage("packages/ui", "packages/ui/src", "packages/core/src"),
			inPackage("packages/ui/icons", "packages/ui/icons", "packages/core/src"),
			inPackage("packages/core", "packages/core/src"),
		})

		Expect(prefixes(proposal)).To(Equal([]string{"packages/core", "packages/ui"}))
	})
})

var _ = Describe("Leaving scripts, examples, benchmarks and build folders out of the layers", func() {
	DescribeTable("MONO-2: proposes no layer for such a folder that only imports",
		func(dir string) {
			proposal := policyproposal.Derive([]policyproposal.File{
				typeScript(dir, "src/db"),
				typeScript("src/routes", "src/db"),
				typeScript("src/db"),
			})

			Expect(prefixes(proposal)).To(Equal([]string{"src/db", "src/routes"}))
		},
		Entry("scripts", "scripts"),
		Entry("example", "example"),
		Entry("examples", "examples"),
		Entry("bench", "bench"),
		Entry("benchmark", "benchmark"),
		Entry("benchmarks", "benchmarks"),
		Entry("build", "build"),
		Entry("dist", "dist"),
		Entry("one below src", "src/scripts"),
	)

	It("MONO-2: proposes no layer for a package of such a name that nothing imports", func() {
		proposal := policyproposal.Derive([]policyproposal.File{
			inPackage("packages/build", "packages/build/src", "src/db"),
			typeScript("src/routes", "src/db"),
			typeScript("src/db"),
		})

		Expect(prefixes(proposal)).To(Equal([]string{"src/db", "src/routes"}))
	})

	It("MONO-2: keeps such a folder as a layer where other code imports it", func() {
		proposal := policyproposal.Derive([]policyproposal.File{
			typeScript("src/routes", "build/pages"),
			typeScript("build/pages"),
		})

		Expect(forbidden(proposal)).To(Equal([]string{"build -> src-routes"}))
	})

	It("MONO-2: keeps a package of such a name where another package imports it", func() {
		proposal := policyproposal.Derive([]policyproposal.File{
			inPackage("apps/web", "apps/web/src", "packages/build/src"),
			inPackage("packages/build", "packages/build/src"),
		})

		Expect(forbidden(proposal)).To(Equal([]string{"packages-build -> apps-web"}))
	})

	DescribeTable("MONO-2: does not take as evidence an import from",
		func(importer string) {
			proposal := policyproposal.Derive([]policyproposal.File{
				typeScript(importer, "scripts"),
				typeScript("scripts", "src/db"),
				typeScript("src/routes", "src/db"),
				typeScript("src/db"),
			})

			Expect(prefixes(proposal)).To(Equal([]string{"src/db", "src/routes"}))
		},
		Entry("another such folder", "examples"),
		Entry("the folder itself", "scripts/release"),
		Entry("test support code", "src/testutil"),
		Entry("generated code", "gen"),
	)

	It("keeps a unit whose folder of such a name lies below it", func() {
		proposal := policyproposal.Derive([]policyproposal.File{
			typeScript("src/app/build", "src/db"),
			typeScript("src/db"),
		})

		Expect(prefixes(proposal)).To(Equal([]string{"src/app", "src/db"}))
	})

	It("MONO-2: does not let such a package join the other packages into layers", func() {
		proposal := policyproposal.Derive([]policyproposal.File{
			inPackage("examples/demo", "examples/demo", "apps/a/src/db"),
			inPackage("apps/a", "apps/a/src/routes", "apps/a/src/db"),
			inPackage("apps/a", "apps/a/src/db"),
		})

		Expect(prefixes(proposal)).To(Equal([]string{"apps/a/src/db", "apps/a/src/routes"}))
	})

	It("leaves Go folders of such names as they were", func() {
		proposal := policyproposal.Derive([]policyproposal.File{
			source("scripts", "build"),
			source("build"),
		})

		Expect(forbidden(proposal)).To(Equal([]string{"build -> scripts"}))
	})
})

var _ = Describe("Proposing layers where a scan does not follow an import by name", func() {
	unseen := func(file policyproposal.File, dirs ...string) policyproposal.File {
		file.Unseen = dirs
		return file
	}

	It("MONO-1: proposes no rule that such an import already breaks", func() {
		proposal := policyproposal.Derive([]policyproposal.File{
			unseen(inPackage("packages/core", "packages/core/src"), "packages/db"),
			inPackage("packages/db", "packages/db/src", "packages/core/src"),
		})

		Expect(proposal.Rules).To(BeEmpty())
		Expect(proposal.Cycles.Count).To(Equal(1))
	})

	It("MONO-1: proposes no rule that rests on such an import", func() {
		proposal := policyproposal.Derive([]policyproposal.File{
			unseen(inPackage("packages/core", "packages/core/src"), "packages/db"),
			inPackage("packages/db", "packages/db/src"),
		})

		Expect(proposal.Rules).To(BeEmpty())
	})
})
