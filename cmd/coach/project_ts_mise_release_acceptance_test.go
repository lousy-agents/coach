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
	miseReleaseSwitch   = "mise self-update 2027.1.0"
	miseAcceptedPhrase  = "Coach accepts only mise 2026.x or 2027.x"
	misePinCommandLine  = "\n  mise use -g npm:typescript@7.1.2\n"
	miseNotInstalledSay = "and mise is not installed"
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

	DescribeTable("MISE-2: a refused mise release is answered with the accepted releases and a switch before the pin",
		func(release, version, manifest string) {
			repo := repoWith(manifest)
			path, _ := pathWithVersionedStubMise("v24.9.9", "7.1.2", release, "[]", "7.1.2")

			doc, text := checkProjectBothFormats(repo, path, "--project-config", "project.json")
			scanText := scan(repo, path)

			for surface, said := range map[string]string{"check detail": doc.Checks.Compiler.Detail, "check text": text, "scan": scanText} {
				Expect(said).To(ContainSubstring("mise on your PATH is "+version), surface)
				Expect(said).To(ContainSubstring(miseAcceptedPhrase), surface)
				Expect(said).To(MatchRegexp(regexp.QuoteMeta("\n  "+miseReleaseSwitch)+`\n\s*mise use -g npm:typescript@7\.1\.2\n`), surface)
				Expect(said).NotTo(ContainSubstring(miseNotInstalledSay), surface)
			}
		},
		Entry("newer than accepted, TypeScript 5 declared", "2028.1.0 linux-x64", "2028.1.0", `{"devDependencies":{"typescript":"^5.6.0"}}`),
		Entry("older than accepted, TypeScript 6 declared", "2025.12.1 linux-x64", "2025.12.1", `{"devDependencies":{"typescript":"^6.0.0"}}`),
		Entry("newer than accepted, no TypeScript declared", "2028.1.0 linux-x64", "2028.1.0", `{"name":"example"}`),
	)

	It("MISE-2: says which mise releases are accepted where only a package manager install is needed", func() {
		path, _ := pathWithVersionedStubMise("v24.9.9", "7.1.2", "2028.1.0 linux-x64", "[]", "7.1.2")

		doc, text := checkProjectBothFormats(declaring("7.1.2"), path, "--project-config", "project.json")

		Expect(doc.Checks.Compiler.State).To(Equal("fail"))
		Expect(text).To(ContainSubstring("mise on your PATH is 2028.1.0"))
		Expect(text).To(ContainSubstring(miseAcceptedPhrase))
		Expect(text).NotTo(ContainSubstring(misePinCommandLine))
	})

	DescribeTable("MISE-1: following the printed steps with the real mise reaches a proposed policy", Label("ts-project-backend"),
		func(declared string) {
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
