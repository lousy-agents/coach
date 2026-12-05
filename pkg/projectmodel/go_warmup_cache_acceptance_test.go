package projectmodel_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// writeWarmupFixture writes a two-package module: a package that imports fmt, and a main that imports it.
func writeWarmupFixture(dir string) {
	GinkgoHelper()
	files := map[string]string{
		"go.mod":     "module example.com/app\n\ngo 1.25\n",
		"pkg/s/s.go": "package s\n\nimport \"fmt\"\n\nfunc S() string { return fmt.Sprint(1) }\n",
		"main.go":    "package main\n\nimport \"example.com/app/pkg/s\"\n\nfunc main() { _ = s.S() }\n",
	}
	for name, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		Expect(os.MkdirAll(filepath.Dir(path), 0o755)).To(Succeed())
		Expect(os.WriteFile(path, []byte(content), 0o644)).To(Succeed())
	}
}

// warmupBuildCommand is a `go build -x` in dir with the given build cache. GOFLAGS is cleared, so an ambient flag cannot
// change the cache keys the rows compare.
func warmupBuildCommand(dir, cache string) *exec.Cmd {
	cmd := exec.Command("go", "build", "-x", "./...")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOCACHE="+cache, "GOFLAGS=")
	return cmd
}

// warmupCompileCount runs cmd and counts the packages it compiled, one "compile -o" line each.
func warmupCompileCount(cmd *exec.Cmd) int {
	GinkgoHelper()
	output, err := cmd.CombinedOutput()
	Expect(err).NotTo(HaveOccurred(), "go build: %s", output)
	return strings.Count(string(output), "compile -o")
}

var _ = Describe("a plain warm-up caches the standard library and dependencies, and a copied project recompiles only its own packages (#1016)", func() {
	It("compiles the project's own two packages in a copy, and none in the directory the warm-up ran in", func() {
		base := GinkgoT().TempDir()
		cache := GinkgoT().TempDir()
		writeWarmupFixture(base)

		warm := warmupBuildCommand(base, cache)
		output, err := warm.CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), "the warm-up: %s", output)

		copyDir := GinkgoT().TempDir()
		writeWarmupFixture(copyDir)
		Expect(warmupCompileCount(warmupBuildCommand(copyDir, cache))).To(Equal(2), "a copy compiles its own packages, and only them: fmt is cached")

		Expect(warmupCompileCount(warmupBuildCommand(base, cache))).To(BeZero(), "the directory the warm-up ran in is served from the cache")
	})
})
