package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	racyGoSource  = "package racy\n\nimport \"os\"\n\nfunc F(p string) error {\n\tif _, err := os.Stat(p); os.IsNotExist(err) {\n\t\t_, err = os.Create(p)\n\t\treturn err\n\t}\n\treturn nil\n}\n"
	cleanGoSource = "package clean\n\ntype T struct{}\n\nfunc NewT() *T { return &T{} }\n"
)

func writeGoFileAt(path, source string) {
	GinkgoHelper()
	Expect(os.MkdirAll(filepath.Dir(path), 0o755)).To(Succeed())
	Expect(os.WriteFile(path, []byte(source), 0o600)).To(Succeed())
}

// The live tree has no race, so the spec over it can only pass; this one gives the walk and the workers a tree that has
// some. Every worker gets work, the walk's first and last paths are racy ones (the clean decoys sort between them), and
// the files the walk promises to leave out hold races too, so a walk that drops findings, skips a path or includes them
// cannot pass. A `.git` file, as a git worktree has, must not hide the files beside it, and a racy production file whose
// name or directory merely resembles an excluded one (`.github`, `repo.git`, `nodeprobe`, `fake_node_modules`,
// `node_modules_extra`, `contest.go`, `pkg_testing`) must be found, and a non-Go file whose name only contains `.go` must not.
var _ = Describe("the walk and the workers of the tree-wide toctou spec", func() {
	It("report exactly the racy production files of a tree, and none of the files it leaves out", func() {
		root := GinkgoT().TempDir()
		var want []string
		for index := 0; index < 2*runtime.NumCPU()+3; index++ {
			path := filepath.Join(root, fmt.Sprintf("pkg%02d", index), "race.go")
			writeGoFileAt(path, racyGoSource)
			want = append(want, path+": os.Stat(p) ... os.Create(p)")
		}
		writeGoFileAt(filepath.Join(root, "pkgclean", "clean.go"), cleanGoSource)
		writeGoFileAt(filepath.Join(root, "pkg00", "race_test.go"), racyGoSource)
		writeGoFileAt(filepath.Join(root, "pkg01", "helper_test.go"), racyGoSource)
		writeGoFileAt(filepath.Join(root, ".git", "hooks", "race.go"), racyGoSource)
		writeGoFileAt(filepath.Join(root, "node_modules", "dep", "race.go"), racyGoSource)
		writeGoFileAt(filepath.Join(root, "docs", "notes.txt"), racyGoSource)
		writeGoFileAt(filepath.Join(root, "docs", "cargo"), racyGoSource)
		writeGoFileAt(filepath.Join(root, "docs", "notes.go.bak"), racyGoSource)
		for _, name := range []string{".github/race.go", "nodeprobe/race.go", "pkgcontest/contest.go", "pkg_testing/race.go", "pkgfake_node_modules/race.go", "pkgrepo.git/race.go", "node_modules_extra/race.go"} {
			path := filepath.Join(root, filepath.FromSlash(name))
			writeGoFileAt(path, racyGoSource)
			want = append(want, path+": os.Stat(p) ... os.Create(p)")
		}
		writeGoFileAt(filepath.Join(root, "pkgdirnamed.go", "clean.go"), cleanGoSource)
		writeGoFileAt(filepath.Join(root, "worktree", ".git"), "gitdir: /elsewhere\n")
		worktreeRace := filepath.Join(root, "worktree", "race.go")
		writeGoFileAt(worktreeRace, racyGoSource)
		want = append(want, worktreeRace+": os.Stat(p) ... os.Create(p)")

		paths, err := productionGoFilesOfTree(root)
		Expect(err).NotTo(HaveOccurred())
		reported := toctouEvidenceIn(paths)

		Expect(reported).To(ConsistOf(want))
	})

	It("fails when a directory of the tree cannot be read, so the files in it cannot go unchecked", func() {
		if os.Geteuid() == 0 {
			Skip("root can read any directory; `mise run acceptance-ci-env` runs it as non-root")
		}
		root := GinkgoT().TempDir()
		locked := filepath.Join(root, "locked")
		writeGoFileAt(filepath.Join(locked, "race.go"), racyGoSource)
		Expect(os.Chmod(locked, 0)).To(Succeed())
		DeferCleanup(func() { _ = os.Chmod(locked, 0o755) })

		_, err := productionGoFilesOfTree(root)

		Expect(err).To(HaveOccurred())
	})
})
