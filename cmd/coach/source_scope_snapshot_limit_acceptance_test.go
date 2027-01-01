package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// coachWritingFilesOfAtMost runs coach so that no file it writes can pass limit KiB.
func coachWritingFilesOfAtMost(limitKiB string, repo string, args ...string) (output string, exitCode int) {
	GinkgoHelper()
	command := exec.Command("bash", append([]string{"-c", `ulimit -f "$1"; shift; exec "$@"`, "bash", limitKiB, commandPath}, args...)...)
	command.Dir = repo
	command.Env = os.Environ()
	out, err := command.CombinedOutput()
	if err != nil {
		Expect(err).To(BeAssignableToTypeOf(&exec.ExitError{}), "%s", out)
	}
	return string(out), command.ProcessState.ExitCode()
}

var _ = Describe("coach codesignal does not fill temporary storage to classify source scope", func() {
	const assetBytes = 30 << 20
	goRepo := func() string {
		repo := newTempGitRepo()
		commitFiles(repo, map[string]string{"go.mod": "module x\n\ngo 1.25\n", "main.go": "package main\n\nfunc main() {}\n"})
		return repo
	}

	It("writes no content of a file that the classification does not read", func() {
		repo := goRepo()
		commitRepeatedAsset(repo, assetBytes, 1)

		output, exitCode := coachWritingFilesOfAtMost("2048", repo, "codesignal", "--baseline")

		Expect(exitCode).To(Equal(0), output)
	})

	It("stops, and says how to scan, when the files it reads pass 512 MiB", func() {
		repo := goRepo()
		// One blob of data under 18 names, which the classification reads as it does every .json file.
		commitRepeatedAsset(repo, assetBytes, 1)
		oid := strings.TrimSpace(gitOutputIn(repo, "rev-parse", "HEAD:assets/blob-00.bin"))
		for i := range 18 {
			runGitInRepo(repo, "update-index", "--add", "--cacheinfo", fmt.Sprintf("100644,%s,data/%02d.json", oid, i))
		}
		runGitInRepo(repo, "commit", "-q", "-m", "data as JSON")

		stdout, stderr, exitCode := runCoachBinary(commandPath, repo, commitEnv, "codesignal", "--baseline")

		Expect(exitCode).NotTo(Equal(0), "%s", stdout)
		Expect(string(stderr)).To(ContainSubstring("larger than 536870912 bytes"))
		Expect(string(stderr)).To(ContainSubstring("--scope all"))
	})
})
