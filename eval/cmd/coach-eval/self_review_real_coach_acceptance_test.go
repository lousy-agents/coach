package main_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// realCoachRepo is a new git repository holding the committed files, with edited applied on top and left uncommitted.
func realCoachRepo(committed, edited map[string]string) string {
	repo := GinkgoT().TempDir()
	write := func(files map[string]string) {
		for name, content := range files {
			Expect(os.MkdirAll(filepath.Dir(filepath.Join(repo, name)), 0o755)).To(Succeed())
			Expect(os.WriteFile(filepath.Join(repo, name), []byte(content), 0o644)).To(Succeed())
		}
	}
	write(committed)
	for _, args := range [][]string{{"init", "-q"}, {"add", "-A"}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "init"}} {
		git := exec.Command("git", args...)
		git.Dir = repo
		output, err := git.CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), string(output))
	}
	write(edited)
	return repo
}

// runSelfReviewInRepo runs a copy of the hook against the coach built from this checkout, in repo.
func runSelfReviewInRepo(script, repo string, withJQ bool) hookRun {
	bin := GinkgoT().TempDir()
	tools := []string{"sh", "cat", "tr", "sed", "head", "tail", "grep", "git"}
	if withJQ {
		tools = append(tools, "jq")
	}
	for _, tool := range tools {
		found, err := exec.LookPath(tool)
		Expect(err).NotTo(HaveOccurred())
		Expect(os.Symlink(found, filepath.Join(bin, tool))).To(Succeed())
	}
	Expect(os.Symlink(builtCoach(), filepath.Join(bin, "coach"))).To(Succeed())
	cmd := exec.Command(filepath.Join(bin, "sh"), script)
	cmd.Env = []string{"PATH=" + bin, "CLAUDE_PROJECT_DIR=" + repo, "HOME=" + GinkgoT().TempDir()}
	cmd.Stdin = strings.NewReader("{}")
	var stdout, stderr strings.Builder
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	run := hookRun{}
	if err := cmd.Run(); err != nil {
		exitErr, ok := err.(*exec.ExitError)
		Expect(ok).To(BeTrue(), err.Error())
		run.exitCode = exitErr.ExitCode()
	}
	run.stdout, run.stderr = stdout.String(), stderr.String()
	return run
}

var _ = Describe("the self-review hook, run against the real coach (#944, #969)", func() {
	const service = "export function a(): number {\n  return 1;\n}\n"
	const editedService = "export function a(): number {\n  return 2;\n}\n"

	for copyName, copyPath := range selfReviewCopies {
		for modeName, withJQ := range map[string]bool{"with jq": true, "without jq": false} {
			Describe(copyName+", "+modeName, func() {
				DescribeTable("a TypeScript change the tsconfig leaves out does not block, because Coach analyzes it or excludes it as a test (#969)",
					func(tsconfig string) {
						repo := realCoachRepo(
							map[string]string{"tsconfig.json": tsconfig, "src/svc.ts": service},
							map[string]string{"src/svc.ts": editedService})

						run := runSelfReviewInRepo(copyPath(), repo, withJQ)

						Expect(run.exitCode).To(Equal(0), "stderr: %s", run.stderr)
						Expect(run.stderr).To(BeEmpty())
					},
					Entry("an empty files list", `{"files":[]}`),
					Entry("an include that names another directory", `{"include":["lib"]}`),
				)

				It("a TypeScript tests-only edit stays silent, because Coach excludes the test by name (#969)", func() {
					repo := realCoachRepo(
						map[string]string{"tsconfig.json": `{"include":["src"]}`, "src/svc.ts": service, "src/svc.test.ts": service},
						map[string]string{"src/svc.test.ts": editedService})

					run := runSelfReviewInRepo(copyPath(), repo, withJQ)

					Expect(run.exitCode).To(Equal(0), "stderr: %s", run.stderr)
					Expect(run.stderr).To(BeEmpty())
				})

				It("a Go change to _test.go files alone stays silent, because that file is correctly excluded", func() {
					repo := realCoachRepo(
						map[string]string{"go.mod": "module example.com/a\n\ngo 1.25\n", "a.go": "package a\n\nfunc F() {}\n", "a_test.go": "package a\n"},
						map[string]string{"a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestF(t *testing.T) { F() }\n"})

					run := runSelfReviewInRepo(copyPath(), repo, withJQ)

					Expect(run.exitCode).To(Equal(0), "stderr: %s", run.stderr)
					Expect(run.stderr).To(BeEmpty())
				})
			})
		}
	}
})
