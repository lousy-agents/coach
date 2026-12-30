//go:build windows

package windowslauncher_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// folderForPathOf returns a new folder in which coach.exe gets a path of exactly the given length.
func folderForPathOf(length int) string {
	GinkgoHelper()
	base := GinkgoT().TempDir()
	missing := length - len(filepath.Join(base, "x", installedExecutable)) + len("x")
	Expect(missing).To(BeNumerically(">", 2))
	Expect(missing).To(BeNumerically("<", 255), "the longest name that a folder can have")
	return filepath.Join(base, strings.Repeat("a", missing))
}

var _ = Describe("the coach command from the npm packages in a folder with a long path", func() {
	DescribeTable("starts coach, though Windows starts no program from an ordinary path of 260 characters or more",
		func(length int) {
			folder := folderForPathOf(length)
			launcher := installWithFakeCoach(folder)
			Expect(filepath.Join(folder, installedExecutable)).To(And(HaveLen(length), BeARegularFile()))
			command := exec.Command("node", launcher)
			command.Env = append(os.Environ(), "FAKECOACH_MODE=exit", "FAKECOACH_EXIT=7")

			output, _ := command.CombinedOutput()

			Expect(command.ProcessState.ExitCode()).To(Equal(7), string(output))
		},
		Entry("at 259 characters, the longest ordinary path", 259),
		Entry("at 260 characters", 260),
		Entry("at 300 characters", 300),
	)
})
