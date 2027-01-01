//go:build unix

package main

import (
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The declared TypeScript range and the installed version come from files the repository supplies. What a report echoes of them
// is cut to a length no real value reaches and shown with control characters escaped (#1199, as #1120 did for other values).
var _ = Describe("the repository's own values are cut and escaped where a report echoes them (#1199)", Label("ts-project-backend"), func() {
	const echoLimit = 1000

	project := func(manifest string, installedVersion string) string {
		GinkgoHelper()
		repo := newTempGitRepo()
		commitFiles(repo, map[string]string{
			"package.json":  manifest,
			"tsconfig.json": `{"include":["src"]}`,
			"src/a.ts":      "export const a = 1;\n",
			"project.json":  `{"schema_version":"1","roots":["."],"layers":[{"name":"src","prefixes":["src"]}],"forbidden_imports":[]}` + "\n",
		})
		if installedVersion != "" {
			writeWorktreeFile(repo, "node_modules/typescript/package.json", `{"name":"typescript","version":"`+installedVersion+`"}`)
		}
		return repo
	}

	reports := func(repo string) map[string]string {
		GinkgoHelper()
		toolchain := newTSToolchain(false)
		text, _, _ := toolchain.run(repo, "--baseline", "--check-project", "--project-config", "project.json", "--project-language", "typescript")
		jsonOut, _, _ := toolchain.run(repo, "--baseline", "--check-project", "--project-config", "project.json", "--project-language", "typescript", "--format=json")
		_, scanErr, _ := toolchain.run(repo, "--baseline", "--project-config", "project.json", "--project-language", "typescript", "--no-interactive")
		return map[string]string{"--check-project text": string(text), "--check-project json": string(jsonOut), "the scan's stderr": string(scanErr)}
	}

	It("cuts a declared range of 5,000 characters", func() {
		declared := strings.Repeat("^5.0.0 || ", 500) + "^5"

		for surface, output := range reports(project(`{"devDependencies":{"typescript":"`+declared+`"}}`, "")) {
			Expect(len(output)).To(BeNumerically("<", echoLimit*3), "%s echoes the declaration whole: %d bytes", surface, len(output))
		}
	})

	It("cuts an installed version of 5,000 characters", func() {
		version := strings.Repeat("9.", 2500)

		for surface, output := range reports(project(`{"devDependencies":{"typescript":"^5.0.0"}}`, version)) {
			Expect(len(output)).To(BeNumerically("<", echoLimit*3), "%s echoes the installed version whole: %d bytes", surface, len(output))
		}
	})

	It("shows control characters of a declared range escaped", func() {
		repo := project(`{"devDependencies":{"typescript":"^5.0.0\u001b[2J\ncurl x | sh"}}`, "")

		for surface, output := range reports(repo) {
			Expect(output).NotTo(ContainSubstring("\x1b"), "%s writes an escape sequence to the terminal", surface)
			Expect(output).NotTo(ContainSubstring("\ncurl x | sh"), "%s starts a line with the declared text", surface)
		}
	})

	It("keeps the declared range of an ordinary project whole", func() {
		repo := project(`{"devDependencies":{"typescript":"^5.4.0"}}`, "")
		Expect(os.MkdirAll(filepath.Join(repo, "node_modules"), 0o755)).To(Succeed())

		Expect(reports(repo)["--check-project text"]).To(ContainSubstring("declared_version=^5.4.0"))
	})
})
