package main

import (
	"fmt"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// A refusal says what is true of its cause: a compiler that holds more files than Coach checks, and one whose package.json
// names a file outside its package, are not links that lead outside the repository (#1199).
var _ = Describe("each refusal of a compiler of the project's own says its own cause (#1199)", Label("ts-project-backend"), func() {
	BeforeEach(skipWithoutRealTypeScriptCompiler)

	const leadsOutside = "leads outside"

	fillWithFiles := func(dir string, count int) {
		GinkgoHelper()
		Expect(os.MkdirAll(dir, 0o755)).To(Succeed())
		for i := 0; i < count; i++ {
			Expect(os.WriteFile(filepath.Join(dir, fmt.Sprintf("f%05d", i)), nil, 0o644)).To(Succeed())
		}
	}

	DescribeTable("the sentence names the cause and does not call it a link",
		func(prepare func(repo string), want string, mode string) {
			repo := repositoryWithPolicyRoots(".")
			installRealTypescriptCompiler(repo, true)
			prepare(repo)
			args := []string{"--" + mode, "--project-config", "project.json", "--project-language", "typescript", "--no-interactive", "--format=json"}
			if mode == "check-project" {
				args = []string{"--baseline", "--check-project", "--project-config", "project.json", "--project-language", "typescript", "--format=json"}
			}

			stdout, stderr, _ := newTSToolchain(false).run(repo, args...)

			output := string(stdout) + string(stderr)
			Expect(output).To(ContainSubstring(want), "%.600s", output)
			Expect(output).NotTo(ContainSubstring(leadsOutside), "%.600s", output)
		},
		Entry("a compiler that holds more files than Coach checks, --baseline", func(repo string) {
			fillWithFiles(filepath.Join(repo, "node_modules", "typescript", "extra"), 20001)
		}, "holds more files than Coach checks", "baseline"),
		Entry("a compiler that holds more files than Coach checks, --check-project", func(repo string) {
			fillWithFiles(filepath.Join(repo, "node_modules", "typescript", "extra"), 20001)
		}, "holds more files than Coach checks", "check-project"),
		Entry("a package.json that names a file outside its package, --baseline", func(repo string) {
			setCompilerExport(repo, "./unstable/sync", "../../outside.js")
		}, "names a file outside its package", "baseline"),
		Entry("a package.json that names a file outside its package, --check-project", func(repo string) {
			setCompilerExport(repo, "./unstable/sync", "../../outside.js")
		}, "names a file outside its package", "check-project"),
	)
})
