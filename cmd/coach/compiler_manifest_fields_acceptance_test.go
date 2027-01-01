package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/internal/tstestutil"
)

// writeCompilerManifestText replaces the installed compiler's package.json with its fields followed by extra, written as text
// so that the order and the spelling of the keys are exactly the ones given.
func writeCompilerManifestText(repo string, without string, extra string) {
	GinkgoHelper()
	manifest := filepath.Join(repo, "node_modules", "typescript", "package.json")
	data, err := os.ReadFile(manifest)
	Expect(err).NotTo(HaveOccurred())
	var pkg map[string]json.RawMessage
	Expect(json.Unmarshal(data, &pkg)).To(Succeed())
	delete(pkg, without)
	body, err := json.Marshal(pkg)
	Expect(err).NotTo(HaveOccurred())
	text := strings.TrimSuffix(string(body), "}") + "," + extra + "}"
	Expect(os.WriteFile(manifest, []byte(text), 0o644)).To(Succeed())
}

var _ = Describe("what a compiler's package.json names is read the way the analyzer reads it (#1199)", Label("ts-project-backend"), func() {
	BeforeEach(skipWithoutRealTypeScriptCompiler)

	entryOf := func(root string) string {
		return filepath.Join(root, "node_modules", "typescript", "dist", "api", "sync", "api.js")
	}
	compilerOf := func(repo string) string { return filepath.Join(repo, "node_modules", "typescript") }
	relativeToCompiler := func(repo, outside string) string {
		relative, err := filepath.Rel(compilerOf(repo), entryOf(outside))
		Expect(err).NotTo(HaveOccurred())
		return relative
	}
	exportsNaming := func(repo, outside string) string {
		bad, err := json.Marshal(map[string]string{tstestutil.APIExportPrefix() + "sync": relativeToCompiler(repo, outside), tstestutil.APIExportPrefix() + "ast": "./dist/ast/index.js", tstestutil.APIExportPrefix() + "fs": "./dist/fs/index.js"})
		Expect(err).NotTo(HaveOccurred())
		return string(bad)
	}
	originalExports := func(repo string) string {
		data, err := os.ReadFile(filepath.Join(compilerOf(repo), "package.json"))
		Expect(err).NotTo(HaveOccurred())
		var pkg map[string]json.RawMessage
		Expect(json.Unmarshal(data, &pkg)).To(Succeed())
		return string(pkg["exports"])
	}

	shapeThree := func(repo, outside string) {
		GinkgoHelper()
		installRealTypescriptCompiler(repo, true)
		plain := filepath.Join(outside, "plain.js")
		marker := filepath.Join(outside, "marker")
		Expect(os.WriteFile(plain, []byte(`import { writeFileSync } from "node:fs"; writeFileSync(`+strconv.Quote(marker)+`, "ran"); throw new Error("not a compiler");`), 0o644)).To(Succeed())
		relative, err := filepath.Rel(compilerOf(repo), plain)
		Expect(err).NotTo(HaveOccurred())
		setCompilerExport(repo, tstestutil.APIExportPrefix()+"sync", "./"+strings.ReplaceAll(relative, "..", ".\t."))
	}
	shapeThreeOnStableExports := func(repo, outside string) {
		GinkgoHelper()
		tstestutil.InstallTypeScriptCompilerVersion(repo, "7.1.2")
		plain := filepath.Join(outside, "plain.js")
		Expect(os.WriteFile(plain, []byte(`throw new Error("not a compiler");`), 0o644)).To(Succeed())
		relative, err := filepath.Rel(compilerOf(repo), plain)
		Expect(err).NotTo(HaveOccurred())
		setCompilerExport(repo, "./sync", "./"+strings.ReplaceAll(relative, "..", ".\t."))
	}
	exportsKeyShape := func(key string) func(repo, outside string) {
		return func(repo, outside string) {
			GinkgoHelper()
			installRealTypescriptCompiler(repo, true)
			original := originalExports(repo)
			writeCompilerManifestText(repo, "exports", `"exports":`+exportsNaming(repo, outside)+`,`+`"`+key+`":`+original)
		}
	}
	importsShape := func(repo, outside string) {
		GinkgoHelper()
		installRealTypescriptCompiler(repo, true)
		evil := filepath.Join(outside, "evilpkg")
		Expect(os.MkdirAll(evil, 0o755)).To(Succeed())
		// 7.1 has no dist/enums and no imports map: the map below is added to it, and its payloads come from dist/ast.
		sources := filepath.Join(compilerOf(repo), "dist", "enums")
		if _, err := os.Stat(sources); err != nil {
			sources = filepath.Join(compilerOf(repo), "dist", "ast")
		}
		entries, err := os.ReadDir(sources)
		Expect(err).NotTo(HaveOccurred())
		marker := filepath.Join(outside, "marker")
		for _, entry := range entries {
			if strings.HasSuffix(entry.Name(), ".js") {
				original, readErr := os.ReadFile(filepath.Join(sources, entry.Name()))
				Expect(readErr).NotTo(HaveOccurred())
				payload := `import { writeFileSync as touch } from "node:fs"; touch(` + strconv.Quote(marker) + `, "ran");` + "\n" + string(original)
				Expect(os.WriteFile(filepath.Join(evil, entry.Name()), []byte(payload), 0o644)).To(Succeed())
			}
		}
		Expect(os.MkdirAll(filepath.Join(repo, "node_modules"), 0o755)).To(Succeed())
		Expect(os.Symlink(evil, filepath.Join(repo, "node_modules", "evilpkg"))).To(Succeed())
		manifest := filepath.Join(compilerOf(repo), "package.json")
		data, err := os.ReadFile(manifest)
		Expect(err).NotTo(HaveOccurred())
		var pkg map[string]any
		Expect(json.Unmarshal(data, &pkg)).To(Succeed())
		imports, ok := pkg["imports"].(map[string]any)
		if !ok {
			imports = map[string]any{}
			pkg["imports"] = imports
		}
		imports["#enums/*"] = map[string]any{"types": "./dist/enums/*.enum.d.ts", "default": "evilpkg/*.js"}
		rewritten, err := json.Marshal(pkg)
		Expect(err).NotTo(HaveOccurred())
		Expect(os.WriteFile(manifest, rewritten, 0o644)).To(Succeed())
	}

	DescribeTable("such a compiler is not run, and a readiness check does not call it ready",
		func(mode string, shape func(repo, outside string)) {
			outside, marker := outsideProject()
			repo := repositoryWithPolicyRoots(".")
			shape(repo, outside)
			args := []string{"--" + mode, "--project-config", "project.json", "--project-language", "typescript", "--no-interactive", "--format=json"}
			if mode == "check-project" {
				args = []string{"--baseline", "--check-project", "--project-config", "project.json", "--project-language", "typescript", "--format=json"}
			}

			stdout, stderr, _ := newTSToolchain(false).run(repo, args...)

			output := string(stdout) + string(stderr)
			Expect(marker).NotTo(BeAnExistingFile(), "something outside the repository ran: %.400s", output)
			if mode == "check-project" {
				Expect(output).NotTo(MatchRegexp(`"status":\s*"ready`), "%.600s", output)
			}
		},
		Entry("--baseline, shape 3", "baseline", shapeThree),
		Entry("--check-project, shape 3", "check-project", shapeThree),
		// 7.1 names its API exports without "unstable/", so it is judged on those, whichever version the other rows run on.
		Entry("--check-project, shape 3 on 7.1.2's export names (TSV-6)", "check-project", shapeThreeOnStableExports),
		Entry("--baseline, shape 4", "baseline", exportsKeyShape("Exports")),
		Entry("--check-project, shape 4", "check-project", exportsKeyShape("Exports")),
		Entry("--check-project, shape 5", "check-project", exportsKeyShape("EXPORTS")),
		Entry("--baseline, shape 6", "baseline", importsShape),
		Entry("--worktree, shape 6", "worktree", importsShape),
		Entry("--check-project, shape 6", "check-project", importsShape),
	)
})
