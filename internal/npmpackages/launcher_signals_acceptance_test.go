package npmpackages_test

import (
	"bufio"
	"io"
	"os/exec"
	"syscall"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// startedCoach is a running coach command whose fake binary has printed that it is ready.
type startedCoach struct {
	command *exec.Cmd
	output  *bufio.Reader
}

// signalRightAfterSpawn sends SIGTERM to the launcher before it runs anything that follows its call to spawn.
const signalRightAfterSpawn = `
const childProcess = require("node:child_process");
const { spawn } = childProcess;
childProcess.spawn = (...options) => {
	const child = spawn(...options);
	process.kill(process.pid, "SIGTERM");
	return child;
};`

func startCoach(preload, mode string, environment ...string) startedCoach {
	GinkgoHelper()
	command := installedPackages(released).coach(preload)
	command.Env = append(command.Env, "FAKECOACH_MODE="+mode)
	command.Env = append(command.Env, environment...)
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	stdout, err := command.StdoutPipe()
	Expect(err).NotTo(HaveOccurred())
	Expect(command.Start()).To(Succeed())
	DeferCleanup(func() { _ = syscall.Kill(-command.Process.Pid, syscall.SIGKILL) })
	started := startedCoach{command: command, output: bufio.NewReader(stdout)}
	line, err := started.output.ReadString('\n')
	Expect(err).NotTo(HaveOccurred())
	Expect(line).To(Equal("ready\n"))
	return started
}

// signalled sends the signal to the launcher's process alone, and returns the rest of the output and how it ended.
func (started startedCoach) signalled(signal syscall.Signal) (string, syscall.WaitStatus) {
	GinkgoHelper()
	Expect(started.command.Process.Signal(signal)).To(Succeed())
	output, err := io.ReadAll(started.output)
	Expect(err).NotTo(HaveOccurred())
	_ = started.command.Wait()
	return string(output), started.command.ProcessState.Sys().(syscall.WaitStatus)
}

var _ = Describe("signals sent to the coach command from the npm packages", func() {
	DescribeTable("reach coach, whose own exit code is the result",
		func(preload string, signal syscall.Signal) {
			output, status := startCoach(preload, "handle-signal").signalled(signal)

			Expect(output).To(Equal(signal.String() + "\n"))
			Expect(status.ExitStatus()).To(Equal(7))
		},
		Entry("SIGINT, when Node can replace its process", "", syscall.SIGINT),
		Entry("SIGTERM, when Node can replace its process", "", syscall.SIGTERM),
		Entry("SIGHUP, when Node can replace its process", "", syscall.SIGHUP),
		Entry("SIGQUIT, when Node can replace its process", "", syscall.SIGQUIT),
		Entry("SIGQUIT, when Node starts coach as a child", withoutExecve, syscall.SIGQUIT),
		Entry("SIGINT, when Node starts coach as a child", withoutExecve, syscall.SIGINT),
		Entry("SIGTERM, when Node starts coach as a child", withoutExecve, syscall.SIGTERM),
		Entry("SIGHUP, when Node starts coach as a child", withoutExecve, syscall.SIGHUP),
	)

	DescribeTable("are not repeated to coach on Windows, whose console sends them to both processes",
		func(signal syscall.Signal) {
			started := startCoach(onPlatform("win32", "x64"), "handle-signal", "FAKECOACH_PATIENCE=2s")

			output, status := started.signalled(signal)

			Expect(output).To(Equal("no signal arrived\n"))
			Expect(status.ExitStatus()).To(BeZero())
		},
		Entry("Ctrl+C", syscall.SIGINT),
		Entry("a closed console", syscall.SIGHUP),
	)

	It("leave the launcher waiting for coach after Ctrl+Break on Windows, which ends a process that has no handler", func() {
		breakAfterSpawn := `
const childProcess = require("node:child_process");
const { spawn } = childProcess;
childProcess.spawn = (...options) => {
	const child = spawn(...options);
	if (!process.emit("SIGBREAK")) process.exit(149);
	return child;
};`
		command := installedPackages(released).coach(onPlatform("win32", "x64") + breakAfterSpawn)
		command.Env = append(command.Env, "FAKECOACH_MODE=exit", "FAKECOACH_EXIT=3")

		Expect(run(command).exitCode).To(Equal(3))
	})

	When("a signal ends coach", func() {
		It("ends the command with that signal when Node can replace its process", func() {
			_, status := startCoach("", "wait").signalled(syscall.SIGTERM)

			Expect(status.Signaled()).To(BeTrue())
			Expect(status.Signal()).To(Equal(syscall.SIGTERM))
		})

		DescribeTable("exits with 128 plus the signal's number when Node starts coach as a child",
			func(signal syscall.Signal, code int) {
				_, status := startCoach(withoutExecve, "wait").signalled(signal)

				Expect(status.ExitStatus()).To(Equal(code))
			},
			Entry("SIGINT", syscall.SIGINT, 130),
			Entry("SIGTERM", syscall.SIGTERM, 143),
			Entry("SIGHUP", syscall.SIGHUP, 129),
		)

		It("still reports the signal when it arrives as soon as the child starts", func() {
			command := installedPackages(released).coach(withoutExecve + signalRightAfterSpawn)
			command.Env = append(command.Env, "FAKECOACH_MODE=wait")

			Expect(run(command).exitCode).To(Equal(143))
		})
	})
})
