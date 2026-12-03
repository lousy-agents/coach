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
	"eval \"$(mise activate bash)\"",
	"mise exec -- coach codesignal --baseline",
}

func expectNodeRemedy(text string) {
	GinkgoHelper()
	for _, phrase := range nodeRemedyPhrases {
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
			expectNodeRemedy(lines[1])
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
			expectNodeRemedy(action.Detail)

			text, stderr, exitCode := runCoachCheckProjectEnv(repo, path(), args...)
			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			expectNodeRemedy(string(text))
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

		Expect(doc).To(ContainSubstring(strings.Join(strings.Fields(tstoolchain.NodeRuntimeRemedy(policyref.Ref{})), " ")), "documentText collapses whitespace, so the remedy is compared the same way")
		Expect(doc).To(ContainSubstring("Coach takes Node from `PATH` only."))
		Expect(doc).To(ContainSubstring("after `mise use -g node@24` alone, a scan still reports `node_missing`"))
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
