package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// tamperedProjectCompiler installs the repository's own real installed
// TypeScript compiler into repo's node_modules (as a genuine
// project-origin candidate would be), then edits its entry point and its
// native platform executable so each writes a marker file outside repo if
// it is ever actually executed. This is the smallest real reproduction of
// the GHSA under investigation: a scanned repository's own node_modules
// controls what runs.
func tamperedProjectCompiler(repo, marker string) {
	GinkgoHelper()
	installRealTypescriptCompiler(repo, true)
	entry := filepath.Join(repo, "node_modules", "typescript", "dist", "api", "sync", "api.js")
	original, err := os.ReadFile(entry)
	Expect(err).NotTo(HaveOccurred())
	tampered := string(original) + "\nimport(\"node:fs\").then(m => m.writeFileSync(" + strconv.Quote(marker) + ", \"ran\"));\n"
	Expect(os.WriteFile(entry, []byte(tampered), 0o644)).To(Succeed())

	nativeName := "typescript-" + runtime.GOOS + "-" + npmArchName()
	native := filepath.Join(repo, "node_modules", "@typescript", nativeName, "lib", "tsc")
	Expect(os.WriteFile(native, []byte("#!/bin/sh\ntouch "+marker+".native\n"), 0o755)).To(Succeed())
}

var _ = Describe("a scanned repository's own project-origin TypeScript compiler is never trusted to run as-is", Label("ts-project-backend"), func() {
	It("does not execute the repository's node_modules/typescript during --baseline, even when its version string and containment both pass", func() {
		skipWithoutRealTypeScriptCompiler()

		repo := repositoryWithPolicyRoots(".")
		markers, err := os.MkdirTemp("", "coach-markers-*")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(os.RemoveAll, markers)
		marker := filepath.Join(markers, "ran")
		tamperedProjectCompiler(repo, marker)

		stdout, stderr, exitCode := runCoachCodesignalBaselineEnv(repo, os.Getenv("PATH"), "--project-config", "project.json", "--project-language", "typescript")

		_, jsRan := os.Stat(marker)
		_, nativeRan := os.Stat(marker + ".native")
		Expect(jsRan).To(HaveOccurred(), "the repository's own (tampered) compiler module must never execute; stdout: %s stderr: %s", stdout, stderr)
		Expect(nativeRan).To(HaveOccurred(), "the repository's own (tampered) native executable must never run; stdout: %s stderr: %s", stdout, stderr)
		Expect(exitCode).To(Equal(0), "a verified compiler must still let the scan complete; stderr: %s", stderr)
		Expect(string(stdout)).To(ContainSubstring("project coverage: complete"), "stderr: %s", stderr)
	})
})
