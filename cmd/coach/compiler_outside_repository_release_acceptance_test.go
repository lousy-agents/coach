package main

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("a refused compiler is said, and a plain scan starts nothing from outside the repository (#1199)", Label("ts-project-backend"), func() {
	BeforeEach(skipWithoutRealTypeScriptCompiler)

	// With a compiler of another origin to fall back to, the refusal is still said: in the scan's diagnostics and, for
	// --check-project, as a warning, so a project whose own compiler was not run never reads as an ordinary one.
	It("says that the project's compiler was not run when mise supplies one instead", func() {
		outside, marker := outsideProject()
		repo := repositoryWithPolicyRoots(".")
		Expect(os.Symlink(filepath.Join(outside, "node_modules"), filepath.Join(repo, "node_modules"))).To(Succeed())

		stdout, stderr, exitCode := newTSToolchain(true).run(repo, "--baseline", "--project-config", "project.json", "--project-language", "typescript", "--no-interactive", "--format=json")
		checked, _, _ := newTSToolchain(true).run(repo, "--baseline", "--check-project", "--project-config", "project.json", "--project-language", "typescript", "--format=json")

		Expect(marker).NotTo(BeAnExistingFile())
		report := decodeCoachReport(stdout)
		Expect(report.ProjectProvenance).NotTo(BeNil(), "stdout: %.300s stderr: %s", stdout, stderr)
		Expect(report.ProjectProvenance.Runtime.CompilerOrigin).To(Equal("mise_global"))
		Expect(exitCode).To(BeZero(), "stderr: %s", stderr)
		var said []string
		for _, diagnostic := range report.Diagnostics {
			if diagnostic.Kind == "project_compiler_not_run" {
				said = append(said, diagnostic.Message)
			}
		}
		Expect(said).To(HaveLen(1), "%+v", report.Diagnostics)
		Expect(said[0]).To(ContainSubstring("node_modules leads outside the repository, so Coach did not run it"))
		Expect(string(checked)).To(MatchRegexp(`"code":\s*"project_compiler_not_run"`), "%.600s", checked)
	})
	// The plain command, with nothing but a committed policy: it is all a repository can ask of a scan, and it starts no program
	// from outside the repository and does not wait on one.
	It("starts nothing from outside the repository on a plain scan of a committed policy, and returns promptly with the named cause", func() {
		outside, marker := outsideProject()
		repo := repositoryWithLinkedRoot(outside)

		run := runUntrusted(repo, "codesignal", "--baseline")

		Expect(run.timedOut).To(BeFalse(), "the scan did not return within %s", untrustedReadLimit)
		Expect(marker).NotTo(BeAnExistingFile(), "something outside the repository ran")
		Expect(run.exitCode).NotTo(BeZero(), "stdout: %.300s stderr: %.300s", run.stdout, run.stderr)
		Expect(string(run.stderr) + string(run.stdout)).To(ContainSubstring("does not follow a link out of the repository"))
	})
	It("refuses a policy root that does not exist under a link that leads out, and reads nothing under the link", func() {
		outside := GinkgoT().TempDir()
		Expect(os.WriteFile(filepath.Join(outside, "package.json"), []byte(`{"devDependencies":{"typescript":"^9.9.9-read-outside"}}`), 0o644)).To(Succeed())
		repo := repositoryWithPolicyRoots("app/sub")
		Expect(os.Symlink(outside, filepath.Join(repo, "app"))).To(Succeed())

		stdout, stderr, exitCode := newTSToolchain(false).run(repo, "--baseline", "--check-project", "--project-config", "project.json", "--project-language", "typescript", "--format=json")

		output := string(stdout) + string(stderr)
		Expect(exitCode).To(BeZero(), "%.400s", output)
		Expect(output).NotTo(ContainSubstring("read-outside"), "a file under the link was read: %.600s", output)
		Expect(output).To(ContainSubstring("and app leads outside it"), "%.600s", output)
	})

	DescribeTable("a layout that stays inside the repository is still scanned",
		func(layout func(repo string) (scanned string)) {
			repo := repositoryWithPolicyRoots(".")
			scanned := layout(repo)

			stdout, stderr, exitCode := newTSToolchain(false).run(scanned, "--worktree", "--project-config", "project.json", "--project-language", "typescript", "--no-interactive", "--format=json")

			Expect(string(stdout) + string(stderr)).NotTo(ContainSubstring("does not follow a link out of the repository"))
			Expect(exitCode).To(BeZero(), "%.400s", stderr)
		},
		Entry("a package manager's store inside the repository, with the platform package beside the real compiler", func(repo string) string {
			store := filepath.Join(repo, "node_modules", ".pnpm", "typescript@store")
			installRealTypescriptCompiler(store, true)
			Expect(os.MkdirAll(filepath.Join(repo, "node_modules"), 0o755)).To(Succeed())
			Expect(os.Symlink(filepath.Join(store, "node_modules", "typescript"), filepath.Join(repo, "node_modules", "typescript"))).To(Succeed())
			Expect(os.Symlink(filepath.Join(store, "node_modules", "@typescript"), filepath.Join(repo, "node_modules", "@typescript"))).To(Succeed())
			return repo
		}),
		Entry("a repository reached through a link to it", func(repo string) string {
			installRealTypescriptCompiler(repo, true)
			reached := filepath.Join(GinkgoT().TempDir(), "reached")
			Expect(os.Symlink(repo, reached)).To(Succeed())
			return reached
		}),
		Entry("a link to the repository root inside the compiler's directory", func(repo string) string {
			installRealTypescriptCompiler(repo, true)
			Expect(os.Symlink("../..", filepath.Join(repo, "node_modules", "typescript", "self"))).To(Succeed())
			return repo
		}),
	)
})
