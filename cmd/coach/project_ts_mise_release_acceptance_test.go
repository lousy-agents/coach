package main

import (
	"os"
	"path/filepath"
	"regexp"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/internal/tstestutil"
)

const (
	miseAcceptedPhrase  = "This Coach accepts mise 2026 and 2027"
	misePinStep         = "mise use -g npm:typescript"
	miseInstallStep     = "mise install npm:typescript"
	miseNotInstalledSay = "mise is not installed"
	misePolicyFlag      = "--project-config project.json"
	miseCheckRerun      = "coach codesignal --baseline --check-project --project-language typescript " + misePolicyFlag
	miseScanRerun       = "coach codesignal --baseline " + misePolicyFlag + " --project-language typescript"
)

// provenMiseRelease is the release the real-mise-2027 job pins, which is the one Coach must tell a user to install. It is
// read from ci.yml so that a Renovate bump of that pin and of Coach's constant needs no edit here.
var provenMiseRelease = func() string {
	workflow, err := os.ReadFile(filepath.Join("..", "..", ".github", "workflows", "ci.yml"))
	if err != nil {
		panic(err)
	}
	pin := regexp.MustCompile(`(?s)\n  real-mise-2027:\n.*?version: "([^"]+)"`).FindSubmatch(workflow)
	if pin == nil {
		panic("ci.yml: job real-mise-2027 pins no mise release")
	}
	return string(pin[1])
}()

var (
	miseSelfUpdateStep  = "run `mise self-update " + provenMiseRelease + "`"
	miseReleaseDownload = "https://github.com/jdx/mise/releases/tag/v" + provenMiseRelease
	miseNewerAdvice     = ", so `mise use` will not change this result. Upgrade Coach if a newer release accepts mise 2028. Otherwise install mise " + provenMiseRelease + ", then rerun: `"
	miseOlderAdvice     = ". Install mise " + provenMiseRelease + ", then rerun: `"
)

var _ = Describe("coach codesignal with a TypeScript project and the mise release on PATH (MISE-1, MISE-2)", func() {
	repoWith := func(manifest string) string {
		repo := newTempGitRepo()
		commitFile(repo, "package.json", manifest+"\n")
		commitFile(repo, "tsconfig.json", `{"compilerOptions":{}}`+"\n")
		commitFile(repo, "project.json", singleRootPolicyJSON)
		return repo
	}
	declaring := func(declared string) string {
		return repoWith(`{"name":"example","version":"1.0.0","devDependencies":{"typescript":"` + declared + `"}}`)
	}
	scan := func(repo, path string) string {
		GinkgoHelper()
		_, stderr, exitCode := runCoachBinary(commandPath, repo, stubToolchainEnv(path), "codesignal", "--baseline", "--project-language", "typescript", "--project-config", "project.json", "--no-interactive")
		Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
		return string(stderr)
	}

	DescribeTable("MISE-1: an accepted mise release supplies the pinned compiler",
		func(release string) {
			path, _ := pathWithVersionedStubMise("v24.9.9", "7.1.2", release, "[]", "7.1.2")

			doc, _ := checkProjectBothFormats(declaring("^5.6.0"), path, "--project-config", "project.json")

			Expect(doc.Checks.Compiler.State).To(Equal("pass"), "got %+v gaps=%+v", doc.Checks.Compiler, doc.Gaps)
			Expect(doc.Checks.Compiler.Version).To(Equal("7.1.2"))
		},
		Entry("the last 2026 release", "2026.12.23 linux-x64 (2026-12-31)"),
		Entry("the current 2027 release", "2027.1.1 linux-x64 (2027-01-02)"),
	)

	DescribeTable("MISE-2: a refused mise release is answered with the release to install and no pin step",
		func(release, version, advice, manifest string) {
			repo := repoWith(manifest)
			path, _ := pathWithVersionedStubMise("v24.9.9", "7.1.2", release, "[]", "7.1.2")
			found := "Coach found mise " + version + ". " + miseAcceptedPhrase + advice

			doc, text := checkProjectBothFormats(repo, path, "--project-config", "project.json")
			scanText := scan(repo, path)
			initOut, initErr, _ := runCoachBinary(commandPath, repo, stubToolchainEnv(path), "codesignal", "--init")

			for surface, said := range map[string]string{"check detail": doc.Checks.Compiler.Detail, "check text": text} {
				Expect(said).To(ContainSubstring(found+miseCheckRerun+"`"), surface)
			}
			Expect(scanText).To(ContainSubstring(found + miseScanRerun + "`"))
			for surface, said := range map[string]string{"check detail": doc.Checks.Compiler.Detail, "check text": text, "scan": scanText, "init": string(initOut) + string(initErr)} {
				Expect(said).NotTo(ContainSubstring(misePinStep), surface)
				Expect(said).NotTo(ContainSubstring(miseInstallStep), surface)
				Expect(said).NotTo(ContainSubstring(miseNotInstalledSay), surface)
			}
			for surface, said := range map[string]string{"check text": text, "scan": scanText} {
				Expect(said).To(ContainSubstring(miseSelfUpdateStep), surface)
				Expect(said).To(ContainSubstring(miseReleaseDownload), surface)
			}
		},
		Entry("newer than accepted, TypeScript 5.4 declared", "2028.1.0 linux-x64", "2028.1.0", miseNewerAdvice, `{"devDependencies":{"typescript":"^5.4.0"}}`),
		Entry("older than accepted, TypeScript 6 declared", "2025.12.1 linux-x64", "2025.12.1", miseOlderAdvice, `{"devDependencies":{"typescript":"^6.0.0"}}`),
		Entry("newer than accepted, no TypeScript declared", "2028.1.0 linux-x64", "2028.1.0", miseNewerAdvice, `{"name":"example"}`),
	)

	It("MISE-2: --prepare-compiler names itself as the command to rerun", func() {
		path, _ := pathWithVersionedStubMise("v24.9.9", "7.1.2", "2028.1.0 linux-x64", "[]", "7.1.2")

		_, stderr, _, exitCode := runCoachBinaryWithControllingTerminal(commandPath, declaring("^5.6.0"), stubToolchainEnv(path), "", "codesignal", "--baseline", "--prepare-compiler", "--project-language", "typescript", "--project-config", "project.json")

		Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
		Expect(string(stderr)).To(ContainSubstring(miseNewerAdvice + "coach codesignal --baseline --prepare-compiler --project-language typescript " + misePolicyFlag + "`"))
		Expect(string(stderr)).NotTo(ContainSubstring(misePinStep))
	})

	It("MISE-2: names the accepted releases where only a package manager install is needed", func() {
		path, _ := pathWithVersionedStubMise("v24.9.9", "7.1.2", "2028.1.0 linux-x64", "[]", "7.1.2")

		doc, text := checkProjectBothFormats(declaring("7.1.2"), path, "--project-config", "project.json")

		Expect(doc.Checks.Compiler.State).To(Equal("fail"))
		Expect(text).To(ContainSubstring("Coach found mise 2028.1.0. " + miseAcceptedPhrase))
		Expect(text).To(ContainSubstring(miseSelfUpdateStep))
		Expect(text).NotTo(ContainSubstring(misePinStep))
	})

	DescribeTable("MISE-2: an installed mise that Coach cannot use is never reported as not installed",
		func(release, configList string) {
			path, _ := pathWithVersionedStubMise("v24.9.9", "7.1.2", release, configList, "7.1.2")

			Expect(scan(declaring("^5.6.0"), path)).NotTo(ContainSubstring(miseNotInstalledSay))
		},
		Entry("its version cannot be read", "", "[]"),
		Entry("its config cannot be listed", "2027.1.1 linux-x64", "not json"),
	)

	DescribeTable("MISE-1: following the printed steps with the real mise reaches a proposed policy", Label("ts-project-backend", "real-mise"),
		func(declared string) {
			skipWithoutRealTypeScriptCompiler()
			repo := declaring(declared)
			commitFile(repo, "src/db/query.ts", "export const query = 1;\n")
			commitFile(repo, "src/domain/user.ts", "export const user = 2;\n")
			commitFile(repo, "src/db/repo.ts", "import { user } from \"../domain/user\";\nexport const repo = user;\n")
			tools := newTSToolchain(true)
			data, config := filepath.Join(tools.home, "mise-data"), filepath.Join(tools.home, "mise-config")
			Expect(os.RemoveAll(filepath.Join(data, "installs"))).To(Succeed())
			Expect(os.Remove(filepath.Join(config, "config.toml"))).To(Succeed())

			first, _ := runCoachInitLanguages(repo, tools.env)
			Expect(first.Status).To(Equal("needs_prerequisite"))
			stdout, stderr, exitCode := tools.run(repo, "--baseline", "--check-project", "--project-language", "typescript")
			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			command := regexp.MustCompile(`mise use -g npm:typescript@(\S+)`).FindStringSubmatch(string(stdout))
			Expect(command).To(HaveLen(2), "stdout: %s", stdout)
			tstestutil.StageGlobalMiseTypeScriptVersion(data, config, command[1])

			second, _ := runCoachInitLanguages(repo, tools.env)

			Expect(second.Status).To(Equal("proposed"), "got %+v", second)
		},
		Entry("TypeScript 5 declared", "^5.6.0"),
		Entry("TypeScript 6 declared", "^6.0.0"),
	)
})
