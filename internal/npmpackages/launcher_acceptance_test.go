package npmpackages_test

import (
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("the coach command from the npm packages", func() {
	DescribeTable("runs the binary built for the machine",
		func(platform, architecture string) {
			report := reportFrom(run(installedPackages(released).coach(onPlatform(platform, architecture) + withoutExecve)))

			Expect(report.Platform).To(Equal(platform + "-" + architecture))
		},
		Entry("macOS on Apple silicon", "darwin", "arm64"),
		Entry("macOS on Intel", "darwin", "x64"),
		Entry("Linux on arm64", "linux", "arm64"),
		Entry("Linux on x64", "linux", "x64"),
		Entry("Windows on x64", "win32", "x64"),
	)

	DescribeTable("gives coach what the user gave the command",
		func(preload string) {
			command := installedPackages(released).coach(preload, "codesignal", "--base", "a b", "", "*", "--", "é")
			command.Dir = GinkgoT().TempDir()
			command.Env = append(command.Env, "FAKECOACH_MARKER=from the caller")
			command.Stdin = strings.NewReader("from standard input")

			result := run(command)

			report := reportFrom(result)
			directory, err := filepath.EvalSymlinks(command.Dir)
			Expect(err).NotTo(HaveOccurred())
			Expect(report.Args).To(Equal([]string{"codesignal", "--base", "a b", "", "*", "--", "é"}))
			Expect(report.Directory).To(Equal(directory))
			Expect(report.Marker).To(Equal("from the caller"))
			Expect(report.Stdin).To(Equal("from standard input"))
			Expect(result.stderr).To(Equal("written to standard error"))
		},
		Entry("when Node can replace its process", ""),
		Entry("when Node starts coach as a child", withoutExecve),
	)

	DescribeTable("exits with coach's exit code",
		func(preload string) {
			command := installedPackages(released).coach(preload)
			command.Env = append(command.Env, "FAKECOACH_MODE=exit", "FAKECOACH_EXIT=3")

			Expect(run(command).exitCode).To(Equal(3))
		},
		Entry("when Node can replace its process", ""),
		Entry("when Node starts coach as a child", withoutExecve),
	)

	When("Node has process.execve", func() {
		It("replaces the launcher's process with coach on macOS and Linux", func() {
			command := installedPackages(released).coach("")

			report := reportFrom(run(command))

			Expect(report.PID).To(Equal(command.Process.Pid))
		})

		It("starts coach as a child on Windows, where execve does not work", func() {
			command := installedPackages(released).coach(onPlatform("win32", "x64"))

			report := reportFrom(run(command))

			Expect(report.PID).NotTo(Equal(command.Process.Pid))
		})
	})

	DescribeTable("exits 1 and names the platforms that have a build when this one has none",
		func(platform, architecture string) {
			result := run(installedPackages(released).coach(onPlatform(platform, architecture)))

			Expect(result.exitCode).To(Equal(1))
			Expect(result.stdout).To(BeEmpty())
			Expect(result.stderr).To(ContainSubstring("no npm build for " + platform + "-" + architecture))
			for _, build := range platformBuilds {
				Expect(result.stderr).To(ContainSubstring(build.target))
			}
		},
		Entry("because of the operating system", "freebsd", "x64"),
		Entry("because of the CPU", "linux", "riscv64"),
	)

	When("the platform package is not installed", func() {
		It("exits 1, names the package, and gives the likely causes", func() {
			project := installedPackages(released)
			project.remove(platformPackage(hostTarget()))

			result := run(project.coach(""))

			Expect(result.exitCode).To(Equal(1))
			Expect(result.stdout).To(BeEmpty())
			Expect(result.stderr).To(And(
				ContainSubstring(platformPackage(hostTarget())+" is not installed"),
				ContainSubstring("--omit=optional"),
				ContainSubstring("another operating system or CPU"),
				ContainSubstring("delete node_modules and install again"),
				ContainSubstring("run npm install "+mainPackage+"@1.2.3, with -g if you installed coach globally"),
				Not(ContainSubstring("lockfile")),
			))
		})
	})

	When("the platform package has another version than the main package", func() {
		It("exits 1 and says how to reinstall", func() {
			project := installedPackages(released)
			project.install(laterRelease, platformPackage(hostTarget()))

			result := run(project.coach(""))

			Expect(result.exitCode).To(Equal(1))
			Expect(result.stdout).To(BeEmpty())
			Expect(result.stderr).To(And(
				ContainSubstring(platformPackage(hostTarget())+" is version 1.2.4"),
				ContainSubstring(mainPackage+" is version 1.2.3"),
				ContainSubstring("npm install"),
				ContainSubstring(mainPackage+"@1.2.3"),
			))
		})
	})

	When("the platform package is installed without its binary", func() {
		It("exits 1 and says that the file is missing, not the package", func() {
			project := installedPackages(released)
			Expect(os.Remove(project.path(platformPackage(hostTarget()), "bin", "coach"))).To(Succeed())

			result := run(project.coach(""))

			Expect(result.exitCode).To(Equal(1))
			Expect(result.stderr).To(And(
				ContainSubstring(platformPackage(hostTarget())+" is installed without its file bin/coach"),
				ContainSubstring("Delete node_modules and install again"),
				Not(ContainSubstring("--omit=optional")),
			))
		})
	})

	DescribeTable("exits 1 and names the file when the binary is not a program",
		func(preload string, content []byte) {
			project := installedPackages(released)
			binary := project.path(platformPackage(hostTarget()), "bin", "coach")
			Expect(os.WriteFile(binary, content, 0o755)).To(Succeed())

			result := run(project.coach(preload))

			Expect(result.exitCode).To(Equal(1))
			Expect(result.stderr).To(And(
				HavePrefix("coach: "),
				ContainSubstring("coach-"+hostTarget()+"/bin/coach is damaged"),
				ContainSubstring("Delete node_modules and install again"),
			))
		},
		Entry("empty, when Node can replace its process", "", nil),
		Entry("empty, when Node starts coach as a child", withoutExecve, nil),
		Entry("filled with zeros, when Node can replace its process", "", make([]byte, 4096)),
		Entry("filled with zeros, when Node starts coach as a child", withoutExecve, make([]byte, 4096)),
		Entry("text that a shell would run, when Node starts coach as a child", withoutExecve, []byte("exit 0\n")),
	)

	DescribeTable("starts a real program in the format of each platform",
		func(platform, architecture, executable string) {
			project := installedPackages(released)
			binary := project.path(platformPackage(platform+"-"+architecture), "bin", executable)
			Expect(os.WriteFile(binary, crossBuilt(platform+"-"+architecture), 0o755)).To(Succeed())
			reportSpawn := `require("node:child_process").spawn = (file) => { console.log("started " + file); process.exit(0); };`

			result := run(project.coach(onPlatform(platform, architecture) + withoutExecve + reportSpawn))

			Expect(result.exitCode).To(BeZero(), result.stderr)
			Expect(result.stdout).To(HavePrefix("started "))
			Expect(result.stdout).To(HaveSuffix("coach-" + platform + "-" + architecture + "/bin/" + executable + "\n"))
		},
		Entry("Mach-O for Apple silicon", "darwin", "arm64", "coach"),
		Entry("Mach-O for Intel", "darwin", "x64", "coach"),
		Entry("ELF for arm64", "linux", "arm64", "coach"),
		Entry("ELF for x64", "linux", "x64", "coach"),
		Entry("a Windows program", "win32", "x64", "coach.exe"),
	)

	DescribeTable("exits 1 with one message when the system refuses to start the binary",
		func(preload string) {
			result := run(installedPackages(released).coach(preload))

			Expect(result.exitCode).To(Equal(1))
			Expect(result.stderr).To(And(HavePrefix("coach: could not start "), HaveSuffix("/bin/coach: refused\n")))
		},
		Entry("when Node can replace its process", `process.execve = () => { throw new Error("refused"); };`),
		Entry("when Node starts coach as a child", withoutExecve+
			`require("node:child_process").spawn = () => { throw new Error("refused"); };`),
	)

	DescribeTable("exits 1 and names the file when the binary lost its executable bit",
		func(preload string) {
			project := installedPackages(released)
			binary := project.path(platformPackage(hostTarget()), "bin", "coach")
			Expect(os.Chmod(binary, 0o644)).To(Succeed())

			result := run(project.coach(preload))

			Expect(result.exitCode).To(Equal(1))
			Expect(result.stderr).To(And(HavePrefix("coach: "), ContainSubstring("coach-"+hostTarget()+"/bin/coach")))
		},
		Entry("when Node can replace its process", ""),
		Entry("when Node starts coach as a child", withoutExecve),
	)
})
