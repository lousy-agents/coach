package main

import (
	"fmt"
	"os"

	"github.com/lousy-agents/coach/internal/codesignalcli/tstoolchain"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// A stock create-vite app declares typescript as the range "~7.0.2" and ships no lockfile, so no Coach flow can install
// the compiler for it: the scan withholds project_package (the declaration is not one exact supported version, or there
// is no package manager to read), and mise is not configured. --check-project shall not call that step executable, and
// shall say what the user does themselves (#1091).
var _ = Describe("coach codesignal --check-project tells a user whose dependencies are not installed to install them (#1091)", func() {
	const withoutLockfile = "Coach cannot install TypeScript for this project. Run your package manager's install (npm, pnpm, or Bun), then rerun this command to see which TypeScript version it installed."
	withLockfile := func(manager string) string {
		return fmt.Sprintf("Coach cannot install TypeScript for this project. Run %s install, then rerun this command to see which TypeScript version it installed.", manager)
	}

	viteApp := func(lockfile, contents string) string {
		repo := newTempGitRepo()
		commitFile(repo, "package.json", `{"name":"app","private":true,"type":"module","devDependencies":{"typescript":"~7.0.2"}}`+"\n")
		commitFile(repo, "tsconfig.json", `{"compilerOptions":{}}`+"\n")
		commitFile(repo, "project.json", `{"schema_version":"1","roots":["."]}`+"\n")
		if lockfile != "" {
			commitFile(repo, lockfile, contents)
		}
		return repo
	}
	repoDeclaring := func(declared, installed, lockfile string) string {
		repo := newTempGitRepo()
		devDependencies := "{}"
		if declared != "" {
			devDependencies = fmt.Sprintf(`{"typescript":%q}`, declared)
		}
		commitFile(repo, "package.json", fmt.Sprintf(`{"name":"app","private":true,"devDependencies":%s}`+"\n", devDependencies))
		commitFile(repo, "tsconfig.json", `{"compilerOptions":{}}`+"\n")
		commitFile(repo, "project.json", `{"schema_version":"1","roots":["."]}`+"\n")
		if lockfile != "" {
			commitFile(repo, lockfile, `{"name":"app","lockfileVersion":3}`+"\n")
		}
		if installed != "" {
			writeInstalledTypescript(repo, tstoolchain.SupportedTypescriptVersions[0])
			writeWorktreeFile(repo, "node_modules/typescript/package.json", fmt.Sprintf(`{"name":"typescript","version":%q}`+"\n", installed))
		}
		return repo
	}
	pathWith := func(manager, version string) string {
		path := writeStubNodeScript("v24.9.9") + string(os.PathListSeparator) + pathExcludingToolchain()
		if manager == "" {
			return path
		}
		return writeStubNodeScript("v24.9.9") + string(os.PathListSeparator) + writeRecordingStubPackageManagerScript(manager, version) + string(os.PathListSeparator) + pathExcludingToolchain()
	}
	prepareCompiler := func(doc readinessResultDoc) (readinessNextActionDoc, bool) {
		for _, action := range doc.NextActions {
			if action.Kind == "prepare_compiler" {
				return action, true
			}
		}
		return readinessNextActionDoc{}, false
	}

	When("there is no lockfile, so no package manager is checked", func() {
		It("reports the step as not executable and tells the user to run their own install", func() {
			repo := viteApp("", "")

			doc, text := checkProjectBothFormats(repo, pathWith("", ""), "--project-config", "project.json")

			action, found := prepareCompiler(doc)
			Expect(found).To(BeTrue(), "next_actions: %+v", doc.NextActions)
			Expect(action.Executable).To(BeFalse())
			Expect(action.Detail).To(Equal(withoutLockfile))
			Expect(text).To(ContainSubstring("prepare_compiler (executable=false)"))
			Expect(text).To(ContainSubstring(withoutLockfile))
			Expect(text).NotTo(ContainSubstring("--prepare-compiler"), "no mise choice is verified, so no message may name the flag that only runs mise")
		})
	})

	DescribeTable("when a lockfile names the package manager, the detail names that manager's install",
		func(manager, version, lockfile, contents string) {
			repo := viteApp(lockfile, contents)

			doc, text := checkProjectBothFormats(repo, pathWith(manager, version), "--project-config", "project.json")

			action, found := prepareCompiler(doc)
			Expect(found).To(BeTrue(), "next_actions: %+v", doc.NextActions)
			Expect(action.Executable).To(BeFalse(), "the scan withholds project_package for a range declaration, so no flow can run the step")
			Expect(action.Detail).To(Equal(withLockfile(manager)))
			Expect(text).To(ContainSubstring(withLockfile(manager)))
		},
		Entry("npm", "npm", "11.0.0", "package-lock.json", `{"name":"app","lockfileVersion":3}`+"\n"),
		Entry("pnpm", "pnpm", "10.0.0", "pnpm-lock.yaml", "lockfileVersion: '9.0'\n"),
	)

	When("the declared pin is exact and supported, a lockfile names npm, and a different compiler is installed", func() {
		It("keeps the step executable and names the terminal scan as its route, since project_package can reinstall it", func() {
			repo := newTempGitRepo()
			commitFile(repo, "package.json", fmt.Sprintf(`{"name":"app","private":true,"devDependencies":{"typescript":%q}}`+"\n", tstoolchain.SupportedTypescriptVersions[0]))
			commitFile(repo, "package-lock.json", `{"name":"app","lockfileVersion":3}`+"\n")
			commitFile(repo, "tsconfig.json", `{"compilerOptions":{}}`+"\n")
			commitFile(repo, "project.json", `{"schema_version":"1","roots":["."]}`+"\n")
			writeInstalledTypescript(repo, tstoolchain.SupportedTypescriptVersions[0])
			writeWorktreeFile(repo, "node_modules/typescript/package.json", `{"name":"typescript","version":"5.4.0"}`+"\n")

			doc, _ := checkProjectBothFormats(repo, pathWith("npm", "11.0.0"), "--project-config", "project.json")

			Expect(gapCodes(doc)).To(ContainElement("typescript_version_mismatch"))
			action, found := prepareCompiler(doc)
			Expect(found).To(BeTrue(), "next_actions: %+v", doc.NextActions)
			Expect(action.Executable).To(BeTrue())
			Expect(action.Detail).To(ContainSubstring("offers project-package setup"))
			Expect(action.Detail).NotTo(ContainSubstring("Coach cannot install TypeScript"))
		})
	})

	When("a lockfile names a package manager Coach does not support", func() {
		It("says what was ruled out instead of telling the user to run an install Coach has no view of", func() {
			repo := viteApp("yarn.lock", "# yarn lockfile v1\n")

			doc, _ := checkProjectBothFormats(repo, pathWith("yarn", "1.22.22"), "--project-config", "project.json")

			action, found := prepareCompiler(doc)
			Expect(found).To(BeTrue(), "next_actions: %+v", doc.NextActions)
			Expect(action.Executable).To(BeFalse())
			Expect(action.Detail).To(HavePrefix("no compiler-setup choice is executable here: "))
			Expect(action.Detail).NotTo(ContainSubstring("Run yarn install"))
		})
	})

	When("the user runs the install and it yields the supported compiler", func() {
		It("reports the compiler check passing, and the step is gone", func() {
			repo := viteApp("", "")
			writeInstalledTypescript(repo, tstoolchain.SupportedTypescriptVersions[0])

			doc, _ := checkProjectBothFormats(repo, pathWith("", ""), "--project-config", "project.json")

			Expect(doc.Checks.Compiler.State).To(Equal("pass"))
			_, found := prepareCompiler(doc)
			Expect(found).To(BeFalse(), "next_actions: %+v", doc.NextActions)
		})
	})

	When("the user runs the install and it yields another 7.0 patch", func() {
		It("reports typescript_version_mismatch", func() {
			repo := viteApp("", "")
			writeInstalledTypescript(repo, "7.0.99")

			doc, _ := checkProjectBothFormats(repo, pathWith("", ""), "--project-config", "project.json")

			Expect(gapCodes(doc)).To(ContainElement("typescript_version_mismatch"))
			action, _ := prepareCompiler(doc)
			Expect(action.Detail).NotTo(ContainSubstring("Coach cannot install TypeScript"), "the installed compiler already satisfies ~7.0.2, so a second install changes nothing")
		})
	})

	DescribeTable("an install that cannot change the outcome is not asked for; the reasons are printed instead",
		func(declared, installed, lockfile string) {
			repo := repoDeclaring(declared, installed, lockfile)
			manager := ""
			if lockfile != "" {
				manager = "npm"
			}

			doc, _ := checkProjectBothFormats(repo, pathWith(manager, "11.0.0"), "--project-config", "project.json")

			action, found := prepareCompiler(doc)
			Expect(found).To(BeTrue(), "next_actions: %+v", doc.NextActions)
			Expect(action.Executable).To(BeFalse())
			Expect(action.Detail).NotTo(ContainSubstring("Coach cannot install TypeScript"), "following that instruction and rerunning would print the same thing")
			Expect(action.Detail).To(HavePrefix("no compiler-setup choice is executable here: "))
		},
		Entry("the declared ~7.0.2 is already satisfied by the installed 7.0.99, which is not supported", "~7.0.2", "7.0.99", ""),
		Entry("the declared ^5.4.0 admits no supported version, and 5.4.0 is installed", "^5.4.0", "5.4.0", "package-lock.json"),
		Entry("the declared ^5.4.0 admits no supported version, and nothing is installed", "^5.4.0", "", "package-lock.json"),
		Entry("no typescript is declared at all, so an install never adds one", "", "", "package-lock.json"),
		Entry("an exact 7.0.2 is declared but another compiler is installed, which is a mismatch, not a missing compiler", "7.0.2", "5.4.0", ""),
	)

	When("--prepare-compiler runs on a terminal for a stock app that no flow can install for", func() {
		It("says that nothing was set up and names no scan route, since the scan would offer nothing", func() {
			repo := viteApp("", "")

			stdout, stderr, _, exitCode := runCoachBinaryWithControllingTerminal(commandPath, repo, stubToolchainEnv(pathWith("", "")), "",
				"codesignal", "--baseline", "--prepare-compiler", "--project-language", "typescript", "--project-config", "project.json")

			Expect(exitCode).To(Equal(2), "stdout: %s stderr: %s", stdout, stderr)
			Expect(string(stderr)).To(ContainSubstring("nothing was set up"))
			Expect(string(stderr)).NotTo(ContainSubstring("To set up with the project package manager"))
		})
	})

	When("--prepare-compiler runs on a terminal for a repository where only project_package could install the compiler", func() {
		It("says that nothing was set up and names the terminal scan as the route", func() {
			repo := newTempGitRepo()
			commitFile(repo, "package.json", fmt.Sprintf(`{"name":"app","private":true,"devDependencies":{"typescript":%q}}`+"\n", tstoolchain.SupportedTypescriptVersions[0]))
			commitFile(repo, "package-lock.json", `{"name":"app","lockfileVersion":3}`+"\n")
			commitFile(repo, "tsconfig.json", `{"compilerOptions":{}}`+"\n")
			commitFile(repo, "project.json", `{"schema_version":"1","roots":["."]}`+"\n")

			stdout, stderr, _, exitCode := runCoachBinaryWithControllingTerminal(commandPath, repo, stubToolchainEnv(pathWith("npm", "11.0.0")), "",
				"codesignal", "--baseline", "--prepare-compiler", "--project-language", "typescript", "--project-config", "project.json")

			Expect(exitCode).To(Equal(2), "stdout: %s stderr: %s", stdout, stderr)
			Expect(string(stderr)).To(ContainSubstring("nothing was set up"))
			Expect(string(stderr)).To(ContainSubstring("To set up with the project package manager, rerun the scan on a terminal: coach codesignal"))
			Expect(string(stderr)).To(ContainSubstring("offers project-package setup"))
		})
	})
})
