package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("coach codesignal --init flags", func() {
	DescribeTable("AC-2.9: refuses a scan or setup flag and names the unattended command",
		func(flags ...string) {
			repo := newShopRepo()

			stdout, stderr, exitCode := runCoachInit(repo, flags...)

			Expect(exitCode).To(Equal(2))
			Expect(stdout).To(BeEmpty())
			Expect(string(stderr)).To(HavePrefix(initErrorPrefix + flags[0] + " cannot be used with --init"))
			Expect(string(stderr)).To(ContainSubstring("coach codesignal --init --no-interactive --format json"))
			Expect(gitStatusOf(repo)).To(BeEmpty())
		},
		Entry("--base", "--base", "HEAD"),
		Entry("--baseline", "--baseline"),
		Entry("--worktree", "--worktree"),
		Entry("--project-config", "--project-config", "x.json"),
		Entry("--fail-on-incomplete-coverage", "--fail-on-incomplete-coverage"),
		Entry("--scope", "--scope", "all"),
		Entry("--suggest-project-config", "--suggest-project-config"),
	)

	DescribeTable("refuses an unusable invocation",
		func(args ...string) {
			stdout, stderr, exitCode := runCoachInit(newShopRepo(), args...)

			Expect(exitCode).To(Equal(2))
			Expect(stdout).To(BeEmpty())
			Expect(string(stderr)).To(HavePrefix(initErrorPrefix))
		},
		Entry("an unknown format", "--format", "yaml"),
		Entry("an unknown language", "--project-language", "rust"),
		Entry("a positional argument", "here"),
	)

	// Until TypeScript is supported, a TypeScript project is told the one thing that works today.
	DescribeTable("sends a TypeScript project to guided authoring",
		func(args []string, arrange func() string) {
			repo := arrange()

			stdout, stderr, exitCode := runCoachInit(repo, args...)

			Expect(exitCode).To(Equal(2))
			Expect(stdout).To(BeEmpty())
			Expect(string(stderr)).To(HavePrefix("coach codesignal --init: TypeScript policies are not proposed yet. Next: "))
			Expect(string(stderr)).To(ContainSubstring("coach codesignal --baseline --suggest-project-config --project-language typescript"))
			Expect(gitStatusOf(repo)).To(BeEmpty())
		},
		Entry("asked for by flag", []string{"--project-language", "typescript"}, newShopRepo),
		Entry("a repository with TypeScript and no Go module", []string(nil), func() string {
			repo := newTempGitRepo()
			commitFile(repo, "tsconfig.json", "{}\n")
			commitFile(repo, "src/index.ts", "export const one = 1\n")
			return repo
		}),
	)

	It("AC-1.1: is listed in --help with its own usage line and what it writes", func() {
		stdout, stderr, exitCode := runCoachRaw("codesignal", "--help")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		Expect(string(stdout)).To(ContainSubstring("or: coach codesignal --init [--format text|json] [--no-interactive] [--project-language go|typescript] [--output <path>]"))
		Expect(string(stdout)).To(MatchRegexp(`(?m)^  -init$\n\s+propose an architecture policy from the repository's Go imports .*writes nothing without --output`))
		Expect(string(stdout)).To(MatchRegexp(`(?m)^  -output value$\n\s+write the --suggest-project-config candidate or the --init proposal to `))
	})
})
