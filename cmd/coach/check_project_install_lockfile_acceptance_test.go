package main

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// --check-project lists every uncommitted path under the roots, lockfiles included: a lockfile on disk changes which package
// manager the check finds, so a check that failed on one must point at the file (prd.md section 8.4).
var _ = Describe("coach codesignal --check-project: dirty_worktree lists an untracked lockfile, and the ambiguity names the files", func() {
	setup := func() string {
		repo := newTempGitRepo()
		commitFile(repo, "package.json", `{"name":"example","version":"1.0.0"}`+"\n")
		commitFile(repo, "tsconfig.json", `{"compilerOptions":{}}`+"\n")
		commitFile(repo, "src/a.ts", "export const a = 1\n")
		return repo
	}

	DescribeTable("an untracked lockfile is listed, whichever package manager wrote it",
		func(name string) {
			repo := setup()
			Expect(os.WriteFile(filepath.Join(repo, name), []byte("left behind\n"), 0o644)).To(Succeed())

			doc := expectCheckProject(repo, "--project-language", "typescript")

			Expect(doc.DirtyWorktree.Paths).To(ContainElement(name))
			Expect(doc.DirtyWorktree.RelevantChanges).To(BeTrue())
		},
		Entry("npm", "package-lock.json"),
		Entry("pnpm", "pnpm-lock.yaml"),
		Entry("yarn", "yarn.lock"),
		Entry("bun", "bun.lock"),
	)

	It("lists a lockfile that is tracked and modified, because that changes what an install resolves", func() {
		repo := setup()
		commitFile(repo, "package-lock.json", `{"lockfileVersion":3}`+"\n")
		Expect(os.WriteFile(filepath.Join(repo, "package-lock.json"), []byte(`{"lockfileVersion":3,"changed":true}`+"\n"), 0o644)).To(Succeed())

		doc := expectCheckProject(repo, "--project-language", "typescript")

		Expect(doc.DirtyWorktree.Paths).To(ContainElement("package-lock.json"))
	})

	It("names both lockfiles in the ambiguity, and lists the untracked one, when a committed lockfile meets an untracked one of another kind", func() {
		repo := setup()
		commitFile(repo, "package-lock.json", `{"lockfileVersion":3}`+"\n")
		Expect(os.WriteFile(filepath.Join(repo, "bun.lock"), []byte("{}\n"), 0o644)).To(Succeed())

		doc := expectCheckProject(repo, "--project-language", "typescript")

		Expect(doc.Checks.PackageManager.Code).To(Equal("package_manager_ambiguous"))
		Expect(doc.Checks.PackageManager.Detail).To(And(ContainSubstring("package-lock.json"), ContainSubstring("bun.lock")))
		Expect(doc.DirtyWorktree.Paths).To(ContainElement("bun.lock"))
	})
})
