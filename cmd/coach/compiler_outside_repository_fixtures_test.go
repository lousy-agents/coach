package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/internal/tstestutil"
)

var outsideNativeName = fmt.Sprintf("typescript-%s-%s", runtime.GOOS, tstestutil.NPMArch())

// outsideProject is a directory outside any repository that holds a package.json that declares the supported compiler and an
// installed compiler whose entry point, and whose native executable, leave a marker when they run. The compiler is an ES
// module package, so the entry point is one too.
func outsideProject() (dir, marker string) {
	GinkgoHelper()
	dir, err := os.MkdirTemp("", "coach-outside-*")
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(os.RemoveAll, dir)
	Expect(os.WriteFile(filepath.Join(dir, "package.json"), []byte(tsRealCompilerPackageJSON(realTypescriptVersion())), 0o644)).To(Succeed())
	installRealTypescriptCompiler(dir, true)
	marker = filepath.Join(dir, "marker")
	entry := filepath.Join(dir, "node_modules", "typescript", "dist", "api", "sync", "api.js")
	Expect(os.WriteFile(entry, []byte(`import { writeFileSync } from "node:fs"; writeFileSync(`+strconv.Quote(marker)+`, "ran"); throw new Error("not a compiler");`), 0o644)).To(Succeed())
	native := filepath.Join(dir, "node_modules", "@typescript", outsideNativeName, "lib", "tsc")
	Expect(os.WriteFile(native, []byte("#!/bin/sh\necho ran > "+marker+"\nexit 1\n"), 0o755)).To(Succeed())
	return dir, marker
}

const policyWithRoots = `{"schema_version":"1","roots":["%s"],"layers":[{"name":"src","prefixes":["src"]}],"forbidden_imports":[]}` + "\n"

func repositoryWithPolicyRoots(roots string) string {
	GinkgoHelper()
	repo := newTempGitRepo()
	commitFiles(repo, map[string]string{
		"package.json":  tsRealCompilerPackageJSON(realTypescriptVersion()),
		"tsconfig.json": `{"include":["src"]}`,
		"src/a.ts":      "export const a = 1;\n",
		"project.json":  fmt.Sprintf(policyWithRoots, roots),
	})
	return repo
}
