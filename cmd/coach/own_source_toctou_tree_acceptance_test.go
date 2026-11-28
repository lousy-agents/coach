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
	cleanGoSource = "package clean\n\nfunc F() int { return 1 }\n"
)

func writeGoFileAt(path, source string) {
	GinkgoHelper()
	Expect(os.MkdirAll(filepath.Dir(path), 0o755)).To(Succeed())
	Expect(os.WriteFile(path, []byte(source), 0o600)).To(Succeed())
}

// The live tree has no race, so the spec over it can only pass; this one gives the walk and the workers a tree that has
// some. Every worker gets work, the last path is a racy one, and the files the walk promises to leave out hold races
// too, so a walk that drops findings, skips a path or includes them cannot pass.
var _ = Describe("the walk and the workers of the tree-wide toctou spec", func() {
	It("report exactly the racy production files of a tree, and none of the files it leaves out", func() {
		root := GinkgoT().TempDir()
		var want []string
		for index := 0; index < 2*runtime.NumCPU()+3; index++ {
			path := filepath.Join(root, fmt.Sprintf("pkg%02d", index), "race.go")
			writeGoFileAt(path, racyGoSource)
			want = append(want, path+": os.Stat(p) ... os.Create(p)")
		}
		writeGoFileAt(filepath.Join(root, "clean", "clean.go"), cleanGoSource)
		writeGoFileAt(filepath.Join(root, "pkg00", "race_test.go"), racyGoSource)
		writeGoFileAt(filepath.Join(root, ".git", "hooks", "race.go"), racyGoSource)
		writeGoFileAt(filepath.Join(root, "node_modules", "dep", "race.go"), racyGoSource)

		reported := toctouEvidenceIn(productionGoFilesOfTree(root))

		Expect(reported).To(ConsistOf(want))
	})
})
