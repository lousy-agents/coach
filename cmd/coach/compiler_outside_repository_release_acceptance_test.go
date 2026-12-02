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
})
