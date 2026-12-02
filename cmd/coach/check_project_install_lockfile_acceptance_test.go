package main

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// --check-project and the scan share one definition of the uncommitted paths that matter: the lockfile that Coach's own
// install remedy writes is not one of them, so the check does not warn about what the user was told to do.
var _ = Describe("coach codesignal --check-project: dirty_worktree leaves out the lockfile the install remedy writes", func() {
	setup := func() string {
		repo := newTempGitRepo()
		commitFile(repo, "package.json", `{"name":"example","version":"1.0.0"}`+"\n")
		commitFile(repo, "tsconfig.json", `{"compilerOptions":{}}`+"\n")
		commitFile(repo, "src/a.ts", "export const a = 1\n")
		return repo
	}

	DescribeTable("an untracked lockfile is not listed, whichever package manager wrote it",
		func(name string) {
			repo := setup()
			Expect(os.WriteFile(filepath.Join(repo, name), []byte("left behind\n"), 0o644)).To(Succeed())

			doc := expectCheckProject(repo, "--project-language", "typescript")

			Expect(doc.DirtyWorktree.Paths).NotTo(ContainElement(name))
			Expect(doc.DirtyWorktree.RelevantChanges).To(BeFalse())
		},
		Entry("npm", "package-lock.json"),
		Entry("pnpm", "pnpm-lock.yaml"),
		Entry("yarn", "yarn.lock"),
		Entry("bun", "bun.lock"),
	)

	It("still lists a lockfile that is tracked and modified, because that changes what an install resolves", func() {
		repo := setup()
		commitFile(repo, "package-lock.json", `{"lockfileVersion":3}`+"\n")
		Expect(os.WriteFile(filepath.Join(repo, "package-lock.json"), []byte(`{"lockfileVersion":3,"changed":true}`+"\n"), 0o644)).To(Succeed())

		doc := expectCheckProject(repo, "--project-language", "typescript")

		Expect(doc.DirtyWorktree.Paths).To(ContainElement("package-lock.json"))
	})
})
