//go:build windows

package windowslauncher_test

import (
	"bufio"
	"io"
	"os"
	"os/exec"
	"strconv"
	"syscall"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const createNewConsole = 0x10

var _ = Describe("a real Windows console that runs the coach command from the npm packages", func() {
	DescribeTable("lets coach clean up and end by itself",
		func(event, received string, exitCode int) {
			sender := build(GinkgoT().TempDir(), "consoleevent.exe", "./testdata/consoleevent")
			command := exec.Command("node", installWithFakeCoach(GinkgoT().TempDir()))
			command.Env = append(os.Environ(), "FAKECOACH_MODE=handle-signal", "FAKECOACH_CLEANUP=1s", "FAKECOACH_PATIENCE=30s")
			command.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNewConsole, HideWindow: true}
			stdout, err := command.StdoutPipe()
			Expect(err).NotTo(HaveOccurred())
			Expect(command.Start()).To(Succeed())
			DeferCleanup(func() { _ = command.Process.Kill() })
			output := bufio.NewReader(stdout)
			Expect(output.ReadString('\n')).To(Equal("ready\n"))

			sent, err := exec.Command(sender, event, strconv.Itoa(command.Process.Pid)).CombinedOutput()
			rest, readError := io.ReadAll(output)
			_ = command.Wait()

			Expect(err).NotTo(HaveOccurred(), string(sent))
			Expect(readError).NotTo(HaveOccurred())
			Expect(string(rest)).To(Equal(received + "\ncleaned up\n"))
			Expect(command.ProcessState.ExitCode()).To(Equal(exitCode))
		},
		Entry("on Ctrl+C", "ctrl-c", "interrupt", 7),
		Entry("on Ctrl+Break", "ctrl-break", "interrupt", 7),
		Entry("when the console closes", "close", "terminated", 7),
	)
})
