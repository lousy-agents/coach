package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/internal/codesignalcli/policyref"
	"github.com/lousy-agents/coach/internal/codesignalcli/tstoolchain"
)

// nodeRemedyPhrases are what the Node remedy has to say for a person who follows only the printed text: the cause
// (Node is read from PATH only), the supported majors, the mise route and what it changes, and the two ways a
// mise-installed Node reaches PATH (gate 6, #282).
var nodeRemedyPhrases = []string{
	"Coach looks for Node on PATH only; a mise-installed Node is not on PATH until mise is activated in the shell or the command is run through `mise exec --`.",
	"Node 24 or 26",
	"mise use -g node@24",
	"changes your global mise config and no file in this project",
	"Coach changes no files in this project",
}

// scanRemedyPhrases are what only the scan's remedy prints: it knows the scan that was run, so it names the bash
// activation line and the exact scan to run through mise exec.
var scanRemedyPhrases = []string{
	"eval \"$(mise activate bash)\"",
	"mise exec -- coach codesignal --baseline",
}

// checkProjectRemedyPhrases are what --check-project's detail prints instead: it names no command to paste, because it
// cannot name the policy the person's own scan reads.
var checkProjectRemedyPhrases = []string{
	"activate mise in your shell (https://mise.jdx.dev/getting-started.html)",
	"by putting `mise exec --` in front of the coach command",
}

func expectNodeRemedy(text string, surfacePhrases []string) {
	GinkgoHelper()
	for _, phrase := range append(append([]string{}, nodeRemedyPhrases...), surfacePhrases...) {
		Expect(text).To(ContainSubstring(phrase), "the Node remedy must say %q, got:\n%s", phrase, text)
	}
}

func nodeRemedyRepo() string {
	repo := newTempGitRepo()
	commitFile(repo, "package.json", `{"name":"example","version":"1.0.0","devDependencies":{"typescript":"7.0.2"}}`+"\n")
	writeInstalledTypescript(repo, "7.0.2")
	commitFile(repo, "project.json", `{"schema_version":"1","roots":["."]}`+"\n")
	return repo
}

var _ = Describe("a TypeScript scan whose Node cannot be used says how to provide one (gate 6, #282)", func() {
	DescribeTable("the scan keeps its gap line and adds the remedy, in text and JSON mode",
		func(code string, path func() string, format string) {
			repo := nodeRemedyRepo()

			_, stderr, exitCode := runCoachCodesignalBaselineEnv(repo, path(), "--project-config", "project.json", "--project-language", "typescript", "--format="+format)
			Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
			lines := strings.SplitN(strings.TrimSpace(string(stderr)), "\n", 2)
			Expect(lines[0]).To(Equal(code + ": run coach codesignal --baseline --check-project --project-language typescript --project-config project.json"))
			Expect(lines).To(HaveLen(2), "the gap line alone names no remedy: %s", stderr)
			Expect(lines[1]).To(HavePrefix("coach codesignal: "))
			expectNodeRemedy(lines[1], scanRemedyPhrases)
			Expect(lines[1]).To(ContainSubstring("mise exec -- coach codesignal --baseline --project-config project.json"), "the mise exec form names the scan the person ran")
		},
		Entry("node_missing, text", "node_missing", pathWithoutNode, "text"),
		Entry("node_missing, JSON", "node_missing", pathWithoutNode, "json"),
		Entry("node_unsupported, text", "node_unsupported", func() string { return pathWithStubNode("v22.10.0") }, "text"),
		Entry("node_unsupported, JSON", "node_unsupported", func() string { return pathWithStubNode("v22.10.0") }, "json"),
	)

	DescribeTable("--check-project gives install_supported_runtime the remedy, in text and JSON",
		func(path func() string) {
			repo := nodeRemedyRepo()
			args := []string{"--baseline", "--check-project", "--project-language", "typescript", "--project-config", "project.json"}

			stdout, stderr, exitCode := runCoachCheckProjectEnv(repo, path(), append(args, "--format", "json")...)
			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			var doc readinessResultDoc
			Expect(json.Unmarshal(stdout, &doc)).To(Succeed(), "stdout: %s", stdout)
			action, found := nextActionOfKind(doc, "install_supported_runtime")
			Expect(found).To(BeTrue(), "stdout: %s", stdout)
			expectNodeRemedy(action.Detail, checkProjectRemedyPhrases)
			expectNoRunnableCommand(action.Detail)
			Expect(action.Detail).NotTo(ContainSubstring("coach codesignal"), "the detail cannot name the policy the person's scan reads, so it names no scan")

			text, stderr, exitCode := runCoachCheckProjectEnv(repo, path(), args...)
			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			expectNodeRemedy(string(text), checkProjectRemedyPhrases)
		},
		Entry("node_missing", pathWithoutNode),
		Entry("node_unsupported", func() string { return pathWithStubNode("v22.10.0") }),
	)

	DescribeTable("every next action on the first-run path carries text a person can follow, in JSON and in text",
		func(packageJSON string, installed bool, path func() string) {
			repo := newTempGitRepo()
			commitFile(repo, "package.json", packageJSON)
			if installed {
				writeInstalledTypescript(repo, "7.0.2")
			}
			commitFile(repo, "project.json", `{"schema_version":"1","roots":["."]}`+"\n")
			args := []string{"--baseline", "--check-project", "--project-language", "typescript", "--project-config", "project.json"}

			stdout, stderr, exitCode := runCoachCheckProjectEnv(repo, path(), append(args, "--format", "json")...)
			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			var doc readinessResultDoc
			Expect(json.Unmarshal(stdout, &doc)).To(Succeed(), "stdout: %s", stdout)
			Expect(doc.NextActions).NotTo(BeEmpty(), "the fixture must leave a step to take: %s", stdout)

			text, _, _ := runCoachCheckProjectEnv(repo, path(), args...)
			for _, action := range doc.NextActions {
				Expect(strings.TrimSpace(action.Detail)).NotTo(BeEmpty(), "%s has no text a person can follow: %s", action.Kind, stdout)
				firstLine, _, _ := strings.Cut(action.Detail, "\n")
				Expect(string(text)).To(ContainSubstring(firstLine), "the text report must print %s's text", action.Kind)
			}
		},
		Entry("Node missing, compiler installed", `{"name":"example","version":"1.0.0","devDependencies":{"typescript":"7.0.2"}}`+"\n", true, pathWithoutNode),
		Entry("Node missing, compiler declared ^5 and absent, as a fresh scaffold", `{"name":"example","version":"1.0.0","devDependencies":{"typescript":"^5"}}`+"\n", false, pathWithoutNode),
		Entry("Node unsupported, compiler installed", `{"name":"example","version":"1.0.0","devDependencies":{"typescript":"7.0.2"}}`+"\n", true, func() string { return pathWithStubNode("v22.10.0") }),
	)

	It("documents the remedy exactly as Coach prints it, and that Node is read from PATH only", func() {
		doc := documentText("docs/cli-codesignal.md")

		Expect(doc).To(ContainSubstring(strings.Join(strings.Fields(tstoolchain.ScanNodeRuntimeRemedy(policyref.Ref{})), " ")), "documentText collapses whitespace, so the remedy is compared the same way")
		Expect(doc).To(ContainSubstring(strings.Join(strings.Fields(tstoolchain.NodeRuntimeRemedy()), " ")))
		Expect(doc).To(ContainSubstring("Coach takes Node from `PATH` only."))
		Expect(doc).To(ContainSubstring("after `mise use -g node@24` alone, a scan still reports `node_missing`"))
		Expect(doc).To(ContainSubstring("names no `coach` command to paste"), "the detail does name `mise use -g node@24`; what it cannot name is a scan")
		Expect(doc).To(ContainSubstring("The scan's `mise exec` line names a baseline scan of the same policy"), "the line is built for --baseline whatever mode was run")
		Expect(doc).To(ContainSubstring("The gap line's own `--check-project` pointer stays without `mise exec --`"))
	})

	When("no mise is on PATH, and Node 24 or 26 and the project's own TypeScript are", func() {
		BeforeEach(func() {
			skipWithoutRealTypeScriptCompiler()
		})

		It("completes the scan on the project's TypeScript, as the unverifiable mise scopes' text says", func() {
			repo := newTempGitRepo()
			commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
			commitFile(repo, "tsconfig.json", tsProjectTSConfigJSON)
			commitFile(repo, "pkg/db/d.ts", tsRealDbFile)
			commitFile(repo, "pkg/handlers/h.ts", tsRealHandlersWithoutImport)
			commitFile(repo, "project.json", goLayerPolicyConfigJSON)
			installRealTypescriptCompiler(repo, true)
			path := filepath.Dir(realHostNodeExecPath()) + string(os.PathListSeparator) + pathExcludingToolchain()
			probe := exec.Command("sh", "-c", "command -v mise")
			probe.Env = []string{"PATH=" + path}
			Expect(probe.Run()).To(HaveOccurred(), "mise must not be reachable on %q", path)

			stdout, stderr, exitCode := runCoachCodesignalBaselineEnv(repo, path, "--project-config", "project.json", "--project-language", "typescript")
			Expect(exitCode).To(Equal(0), "stderr: %s\n%s", stderr, stdout)
			Expect(string(stdout)).To(ContainSubstring("project coverage: complete"), "%s", stdout)
			Expect(string(stdout)).To(MatchRegexp(`compiler: [0-9.]+ \(project\)`), "the project's own TypeScript is the compiler: %s", stdout)
		})
	})
})

// miseInstallClause is what the install route adds when the Node Coach found is one mise installed: run through mise exec
// and npm is not on PATH, so the bare install the route names fails (gate 6, F3).
const miseInstallClause = "if your Node comes from mise and mise is not activated, put `mise exec --` in front of that install command"

// stubNodeUnderMiseData puts a stub Node 24 where mise installs one, under a mise data directory of the spec's own, and
// returns the PATH and that directory.
func stubNodeUnderMiseData() (path, dataDir string) {
	GinkgoHelper()
	dataDir, err := os.MkdirTemp("", "coach-mise-data-*")
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(os.RemoveAll, dataDir)
	return stubNodeAt(dataDir, filepath.Join("installs", "node", "24.9.9", "bin")), dataDir
}

// stubNodeAt puts a stub Node 24 at dir/sub and returns a PATH that finds it first.
func stubNodeAt(dir, sub string) string {
	GinkgoHelper()
	bin := filepath.Join(dir, sub)
	Expect(os.MkdirAll(bin, 0o755)).To(Succeed())
	stub, err := os.ReadFile(filepath.Join(writeStubNodeScript("v24.9.9"), "node"))
	Expect(err).NotTo(HaveOccurred())
	Expect(os.WriteFile(filepath.Join(bin, "node"), stub, 0o755)).To(Succeed())
	return bin + string(os.PathListSeparator) + pathExcludingToolchain()
}

// unprintablePolicy is a policy name Coach will not print, so a command naming it is withheld as a sentence.
const unprintablePolicy = "tab\tpolicy.json"

// expectEveryMiseExecIsACommand fails when `mise exec -- ` is followed by anything but a command: a withheld sentence
// pasted behind it runs `mise exec -- rerun …`, which fails (#1243 review, B1).
func expectEveryMiseExecIsACommand(text string) {
	GinkgoHelper()
	commands := strings.Count(text, "mise exec -- coach ") + strings.Count(text, "mise exec -- npm install") + strings.Count(text, "mise exec -- pnpm install") + strings.Count(text, "mise exec -- bun install")
	Expect(strings.Count(text, "mise exec -- ")).To(Equal(commands), "a mise exec line is followed by prose: %s", text)
}

var _ = Describe("the TypeScript install route says how to run the install when Node comes from mise (gate 6, F3, #282)", func() {
	It("adds the mise exec clause to the scan's route and to --check-project's prepare_compiler detail, in text and JSON", func() {
		repo := newTempGitRepo()
		commitNativePackageGapFixture(repo)
		path, dataDir := stubNodeUnderMiseData()
		env := append(stubToolchainEnv(path), "MISE_DATA_DIR="+dataDir)

		_, stderr, exitCode := runCoachBinary(commandPath, repo, env, "codesignal", "--baseline", "--project-config", "project.json", "--project-language", "typescript")
		Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
		Expect(string(stderr)).To(ContainSubstring("Run your package manager's install (npm, pnpm, or Bun); "+miseInstallClause+", then rerun: mise exec -- coach codesignal --baseline"), "a bare rerun from a shell without mise activated finds no Node again: %s", stderr)
		Expect(string(stderr)).NotTo(ContainSubstring("npm install"), "with no lockfile the package manager is unknown, so the route does not pick npm for a pnpm or Bun project (#1244): %s", stderr)
		Expect(string(stderr)).NotTo(MatchRegexp(`(^|[^-] )coach codesignal --baseline --project`), "every coach rerun printed on this path carries mise exec --: %s", stderr)

		args := []string{"codesignal", "--baseline", "--check-project", "--project-language", "typescript", "--project-config", "project.json"}
		stdout, stderr, exitCode := runCoachBinary(commandPath, repo, env, append(args, "--format", "json")...)
		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		var doc readinessResultDoc
		Expect(json.Unmarshal(stdout, &doc)).To(Succeed(), "stdout: %s", stdout)
		action, found := nextActionOfKind(doc, "prepare_compiler")
		Expect(found).To(BeTrue(), "stdout: %s", stdout)
		Expect(action.Detail).To(ContainSubstring(miseInstallClause))
		Expect(action.Detail).To(ContainSubstring("rerun this command (through `mise exec --` if you ran the install that way)"))

		text, _, _ := runCoachBinary(commandPath, repo, env, args...)
		Expect(string(text)).To(ContainSubstring(miseInstallClause))
	})

	It("leaves the route exactly as it was when Node is on PATH from anywhere else", func() {
		repo := newTempGitRepo()
		commitNativePackageGapFixture(repo)
		_, dataDir := stubNodeUnderMiseData()
		env := append(stubToolchainEnv(pathWithStubNode("v24.9.9")), "MISE_DATA_DIR="+dataDir)

		stdout, stderr, exitCode := runCoachBinary(commandPath, repo, env, "codesignal", "--baseline", "--project-config", "project.json", "--project-language", "typescript", "--format=json")
		expectTypescriptCompilerMissingScan(stdout, stderr, exitCode)

		text, _, _ := runCoachBinary(commandPath, repo, env, "codesignal", "--baseline", "--check-project", "--project-language", "typescript", "--project-config", "project.json")
		Expect(string(text)).NotTo(ContainSubstring("mise exec"), "%s", text)
	})

	It("detects a Node mise runs through its shims", func() {
		repo := newTempGitRepo()
		commitNativePackageGapFixture(repo)
		dataDir, err := os.MkdirTemp("", "coach-mise-data-*")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(os.RemoveAll, dataDir)
		env := append(stubToolchainEnv(stubNodeAt(dataDir, "shims")), "MISE_DATA_DIR="+dataDir)

		_, stderr, _ := runCoachBinary(commandPath, repo, env, "codesignal", "--baseline", "--project-config", "project.json", "--project-language", "typescript")
		Expect(string(stderr)).To(ContainSubstring(miseInstallClause))
	})

	It("detects a Node under mise's data directory when MISE_DATA_DIR is a symlink to it (#1244)", func() {
		repo := newTempGitRepo()
		commitNativePackageGapFixture(repo)
		_, realDataDir := stubNodeUnderMiseData()
		linkParent, err := os.MkdirTemp("", "coach-mise-link-*")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(os.RemoveAll, linkParent)
		linkedDataDir := filepath.Join(linkParent, "mise")
		Expect(os.Symlink(realDataDir, linkedDataDir)).To(Succeed())
		path := filepath.Join(realDataDir, "installs", "node", "24.9.9", "bin") + string(os.PathListSeparator) + pathExcludingToolchain()
		env := append(stubToolchainEnv(path), "MISE_DATA_DIR="+linkedDataDir)

		_, stderr, _ := runCoachBinary(commandPath, repo, env, "codesignal", "--baseline", "--project-config", "project.json", "--project-language", "typescript")
		Expect(string(stderr)).To(ContainSubstring(miseInstallClause))
	})

	It("detects a Node reached on PATH through a symlink into mise's data directory (#1244)", func() {
		repo := newTempGitRepo()
		commitNativePackageGapFixture(repo)
		_, dataDir := stubNodeUnderMiseData()
		linkParent, err := os.MkdirTemp("", "coach-node-link-*")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(os.RemoveAll, linkParent)
		linkedBin := filepath.Join(linkParent, "bin")
		Expect(os.Symlink(filepath.Join(dataDir, "installs", "node", "24.9.9", "bin"), linkedBin)).To(Succeed())
		env := append(stubToolchainEnv(linkedBin+string(os.PathListSeparator)+pathExcludingToolchain()), "MISE_DATA_DIR="+dataDir)

		_, stderr, _ := runCoachBinary(commandPath, repo, env, "codesignal", "--baseline", "--project-config", "project.json", "--project-language", "typescript")
		Expect(string(stderr)).To(ContainSubstring(miseInstallClause))
	})

	DescribeTable("runs the Node probe with the mise directory variable the shim needs (#1244)",
		func(variable string, shimsUnder func(dir string) string, dirEnv func(dir string) []string) {
			repo := newTempGitRepo()
			commitNativePackageGapFixture(repo)
			dir, err := os.MkdirTemp("", "coach-mise-var-*")
			Expect(err).NotTo(HaveOccurred())
			DeferCleanup(os.RemoveAll, dir)
			shims := shimsUnder(dir)
			Expect(os.MkdirAll(shims, 0o755)).To(Succeed())
			shim := "#!/bin/sh\n[ \"$" + variable + "\" = \"" + dir + "\" ] || exit 1\nif [ \"$1\" = \"--version\" ]; then echo v24.9.9; exit 0; fi\nif [ \"$1\" = \"-p\" ]; then echo \"$0\"; exit 0; fi\necho v24.9.9\n"
			Expect(os.WriteFile(filepath.Join(shims, "node"), []byte(shim), 0o755)).To(Succeed())
			env := append(stubToolchainEnv(shims+string(os.PathListSeparator)+pathExcludingToolchain()), dirEnv(dir)...)

			_, stderr, _ := runCoachBinary(commandPath, repo, env, "codesignal", "--baseline", "--project-config", "project.json", "--project-language", "typescript")
			Expect(string(stderr)).NotTo(ContainSubstring("node_unverifiable"), "the shim could not find %s: %s", variable, stderr)
			Expect(string(stderr)).To(ContainSubstring(miseInstallClause))
		},
		Entry("MISE_DATA_DIR", "MISE_DATA_DIR",
			func(dir string) string { return filepath.Join(dir, "shims") },
			func(dir string) []string { return []string{"MISE_DATA_DIR=" + dir} }),
		Entry("XDG_DATA_HOME", "XDG_DATA_HOME",
			func(dir string) string { return filepath.Join(dir, "mise", "shims") },
			func(dir string) []string { return []string{"XDG_DATA_HOME=" + dir} }),
	)

	It("runs the Node probe with XDG_CONFIG_HOME, which alone decides whether the shim runs (#1244)", func() {
		repo := newTempGitRepo()
		commitNativePackageGapFixture(repo)
		dataDir, err := os.MkdirTemp("", "coach-mise-data-*")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(os.RemoveAll, dataDir)
		configHome, err := os.MkdirTemp("", "coach-xdg-config-*")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(os.RemoveAll, configHome)
		shims := filepath.Join(dataDir, "shims")
		Expect(os.MkdirAll(shims, 0o755)).To(Succeed())
		shim := "#!/bin/sh\n[ \"$XDG_CONFIG_HOME\" = \"" + configHome + "\" ] || exit 1\nif [ \"$1\" = \"--version\" ]; then echo v24.9.9; exit 0; fi\nif [ \"$1\" = \"-p\" ]; then echo \"$0\"; exit 0; fi\necho v24.9.9\n"
		Expect(os.WriteFile(filepath.Join(shims, "node"), []byte(shim), 0o755)).To(Succeed())
		path := shims + string(os.PathListSeparator) + pathExcludingToolchain()
		runScan := func(extraEnv ...string) string {
			env := append(stubToolchainEnv(path), "MISE_DATA_DIR="+dataDir)
			_, stderr, _ := runCoachBinary(commandPath, repo, append(env, extraEnv...), "codesignal", "--baseline", "--project-config", "project.json", "--project-language", "typescript")
			return string(stderr)
		}

		Expect(runScan()).NotTo(ContainSubstring(miseInstallClause), "without XDG_CONFIG_HOME the shim exits 1, so the Node cannot be verified")
		Expect(runScan("XDG_CONFIG_HOME=" + configHome)).To(ContainSubstring(miseInstallClause))
	})

	It("does not read a Node as mise's when a linked PATH entry resolves into a sibling directory sharing mise's name prefix (#1244)", func() {
		repo := newTempGitRepo()
		commitNativePackageGapFixture(repo)
		parent, err := os.MkdirTemp("", "coach-mise-sibling-*")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(os.RemoveAll, parent)
		dataDir := filepath.Join(parent, "mise")
		Expect(os.MkdirAll(dataDir, 0o755)).To(Succeed())
		otherBin := stubNodeAt(filepath.Join(parent, "mise-other"), filepath.Join("installs", "node", "bin"))
		otherBin = strings.SplitN(otherBin, string(os.PathListSeparator), 2)[0]
		linkedBin := filepath.Join(parent, "linked-bin")
		Expect(os.Symlink(otherBin, linkedBin)).To(Succeed())
		env := append(stubToolchainEnv(linkedBin+string(os.PathListSeparator)+pathExcludingToolchain()), "MISE_DATA_DIR="+dataDir)

		_, stderr, _ := runCoachBinary(commandPath, repo, env, "codesignal", "--baseline", "--project-config", "project.json", "--project-language", "typescript")
		Expect(string(stderr)).NotTo(ContainSubstring("mise exec"), "%s", stderr)
	})

	It("reads package.json's packageManager field: a pnpm project with no lockfile is never sent to npm (#1244)", func() {
		repo := newTempGitRepo()
		commitNativePackageGapFixture(repo)
		commitFile(repo, "package.json", `{"name":"example","version":"1.0.0","packageManager":"pnpm@9.15.0","devDependencies":{"typescript":"7.0.2"}}`+"\n")
		path, dataDir := stubNodeUnderMiseData()
		pnpmBin, err := os.MkdirTemp("", "coach-pnpm-stub-*")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(os.RemoveAll, pnpmBin)
		Expect(os.WriteFile(filepath.Join(pnpmBin, "pnpm"), []byte("#!/bin/sh\necho 9.15.0\n"), 0o755)).To(Succeed())
		env := append(stubToolchainEnv(pnpmBin+string(os.PathListSeparator)+path), "MISE_DATA_DIR="+dataDir)

		_, stderr, _ := runCoachBinary(commandPath, repo, env, "codesignal", "--baseline", "--project-config", "project.json", "--project-language", "typescript")
		Expect(string(stderr)).NotTo(ContainSubstring("npm install"), "%s", stderr)
		Expect(string(stderr)).NotTo(ContainSubstring("Run "), "a pnpm project with no lockfile cannot have its install verified, so no install route is printed: %s", stderr)
		text, _, _ := runCoachBinary(commandPath, repo, env, "codesignal", "--baseline", "--check-project", "--project-config", "project.json", "--project-language", "typescript")
		Expect(string(text)).To(ContainSubstring("package_manager: fail (package_manager_config_unverifiable) kind=pnpm pinned_version=9.15.0"), "%s", text)
		Expect(string(text)).NotTo(ContainSubstring("npm install"), "%s", text)
	})

	It("finds mise's data directory under XDG_DATA_HOME when MISE_DATA_DIR is unset", func() {
		repo := newTempGitRepo()
		commitNativePackageGapFixture(repo)
		xdg, err := os.MkdirTemp("", "coach-xdg-data-*")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(os.RemoveAll, xdg)
		env := append(stubToolchainEnv(stubNodeAt(xdg, filepath.Join("mise", "installs", "node", "24.9.9", "bin"))), "XDG_DATA_HOME="+xdg)

		_, stderr, _ := runCoachBinary(commandPath, repo, env, "codesignal", "--baseline", "--project-config", "project.json", "--project-language", "typescript")
		Expect(string(stderr)).To(ContainSubstring(miseInstallClause))
	})

	It("does not take a directory that only begins with installs for mise's installs", func() {
		repo := newTempGitRepo()
		commitNativePackageGapFixture(repo)
		dataDir, err := os.MkdirTemp("", "coach-mise-data-*")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(os.RemoveAll, dataDir)
		env := append(stubToolchainEnv(stubNodeAt(dataDir, filepath.Join("installs2", "node", "bin"))), "MISE_DATA_DIR="+dataDir)

		stdout, stderr, exitCode := runCoachBinary(commandPath, repo, env, "codesignal", "--baseline", "--project-config", "project.json", "--project-language", "typescript", "--format=json")
		expectTypescriptCompilerMissingScan(stdout, stderr, exitCode)
	})

	It("does not take a sibling directory whose name begins with the data directory's for mise's data directory", func() {
		repo := newTempGitRepo()
		commitNativePackageGapFixture(repo)
		parent, err := os.MkdirTemp("", "coach-mise-parent-*")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(os.RemoveAll, parent)
		dataDir := filepath.Join(parent, "mise")
		Expect(os.MkdirAll(dataDir, 0o755)).To(Succeed())
		env := append(stubToolchainEnv(stubNodeAt(parent, filepath.Join("mise-other", "installs", "node", "bin"))), "MISE_DATA_DIR="+dataDir)

		stdout, stderr, exitCode := runCoachBinary(commandPath, repo, env, "codesignal", "--baseline", "--project-config", "project.json", "--project-language", "typescript", "--format=json")
		expectTypescriptCompilerMissingScan(stdout, stderr, exitCode)
	})

	It("puts no withheld sentence behind mise exec when the named policy cannot be printed", func() {
		repo := newTempGitRepo()
		commitNativePackageGapFixture(repo)
		commitFile(repo, unprintablePolicy, goLayerPolicyConfigJSON)
		path, dataDir := stubNodeUnderMiseData()
		env := append(stubToolchainEnv(path), "MISE_DATA_DIR="+dataDir)

		_, stderr, exitCode := runCoachBinary(commandPath, repo, env, "codesignal", "--baseline", "--project-config", unprintablePolicy, "--project-language", "typescript")
		Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
		Expect(string(stderr)).To(ContainSubstring(miseInstallClause), "the route must be the one under test: %s", stderr)
		expectEveryMiseExecIsACommand(string(stderr))
	})
})

var _ = Describe("the Node remedy names no withheld sentence as a command (#1243 review, B1)", func() {
	It("puts no withheld sentence behind mise exec when the named policy cannot be printed", func() {
		repo := nodeRemedyRepo()
		commitFile(repo, unprintablePolicy, `{"schema_version":"1","roots":["."]}`+"\n")

		_, stderr, exitCode := runCoachCodesignalBaselineEnv(repo, pathWithoutNode(), "--project-config", unprintablePolicy, "--project-language", "typescript")
		Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
		Expect(string(stderr)).To(ContainSubstring(nodeRemedyPhrases[0]), "the remedy must be printed: %s", stderr)
		expectEveryMiseExecIsACommand(string(stderr))
		Expect(string(stderr)).To(ContainSubstring("by putting `mise exec --` in front of the coach command"), "the remedy still says how to use mise exec: %s", stderr)
	})
})

var _ = Describe("the compiler route's rerun runs through mise exec when Node comes from mise (#1243 re-review)", func() {
	It("prints the scan to rerun after the mise pin with mise exec -- in front of it", func() {
		repo := newTempGitRepo()
		commitFile(repo, "project.json", `{"schema_version":"1","roots":["."]}`+"\n")
		commitFile(repo, "package.json", `{"name":"example","version":"1.0.0"}`+"\n")
		commitFile(repo, "tsconfig.json", `{"compilerOptions":{}}`+"\n")
		dataDir, err := os.MkdirTemp("", "coach-mise-data-*")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(os.RemoveAll, dataDir)
		nodeBin := filepath.Join(dataDir, "installs", "node", "24.9.9", "bin")
		Expect(os.MkdirAll(nodeBin, 0o755)).To(Succeed())
		stub, err := os.ReadFile(filepath.Join(writeStubNodeScript("v24.9.9"), "node"))
		Expect(err).NotTo(HaveOccurred())
		Expect(os.WriteFile(filepath.Join(nodeBin, "node"), stub, 0o755)).To(Succeed())
		path := nodeBin + string(os.PathListSeparator) + writeStatefulStubMiseScript(tstoolchain.NewestSupportedTypescriptVersion()) + string(os.PathListSeparator) + pathExcludingToolchain()
		env := append(stubToolchainEnv(path), "MISE_DATA_DIR="+dataDir)

		_, stderr, exitCode := runCoachBinary(commandPath, repo, env, "codesignal", "--baseline", "--project-config", "project.json", "--project-language", "typescript")
		Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
		Expect(string(stderr)).To(ContainSubstring("  mise use -g npm:typescript@7.1.2"), "the route under test is the mise compiler route: %s", stderr)
		Expect(string(stderr)).To(ContainSubstring("\nThen rerun: mise exec -- coach codesignal --baseline --project-config project.json --project-language typescript"), "from a shell without mise activated a bare rerun finds no Node: %s", stderr)
		expectEveryMiseExecIsACommand(string(stderr))
	})
})
