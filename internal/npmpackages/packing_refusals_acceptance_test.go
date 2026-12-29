package npmpackages_test

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("refusing to pack a release for npm", func() {
	DescribeTable("refuses a release it cannot vouch for, and leaves no package behind",
		func(damage func(archives string), reason string) {
			archives := writeReleaseArchives("1.2.3")
			damage(archives)
			out := filepath.Join(GinkgoT().TempDir(), "packages")

			result := runPack(archives, "v1.2.3", out)

			Expect(result.exitCode).To(Equal(1))
			Expect(result.stderr).To(ContainSubstring(reason))
			Expect(filesUnder(filepath.Dir(out))).To(BeEmpty())
		},
		Entry("when the archives are from another release than the tag", func(archives string) {
			for _, build := range platformBuilds {
				writeArchive(filepath.Join(archives, build.archive), releaseFiles(build, "1.2.4"))
			}
			writeChecksums(archives)
		}, "holds coach 1.2.4, not 1.2.3"),
		Entry("when an archive holds a binary for another CPU", func(archives string) {
			writeArchive(filepath.Join(archives, "coach_darwin_x86_64.tar.gz"), releaseFiles(platformBuilds[0], "1.2.3"))
			writeChecksums(archives)
		}, "coach_darwin_x86_64.tar.gz holds no binary for darwin amd64"),
		Entry("when an archive holds a binary for another operating system", func(archives string) {
			writeArchive(filepath.Join(archives, "coach_windows_x86_64.zip"), []archiveFile{
				{name: "LICENSE", mode: 0o644, body: []byte(licenseText)},
				{name: "coach.exe", mode: 0o755, body: fakeBinary{target: "darwin-x64", version: "1.2.3"}.body()},
			})
			writeChecksums(archives)
		}, "coach_windows_x86_64.zip holds no binary for windows amd64"),
		Entry("when an archive holds a binary that names no version", func(archives string) {
			writeArchive(filepath.Join(archives, "coach_linux_arm64.tar.gz"), []archiveFile{
				{name: "LICENSE", mode: 0o644, body: []byte(licenseText)}, {name: "coach", mode: 0o755, body: []byte("\x7fELF")},
			})
			writeChecksums(archives)
		}, "coach_linux_arm64.tar.gz holds coach of an unknown version"),
		Entry("when an archive holds a link in place of a file", func(archives string) {
			files := releaseFiles(platformBuilds[2], "1.2.3")
			files[0] = archiveFile{name: "LICENSE", mode: 0o777, link: "coach"}
			writeArchive(filepath.Join(archives, "coach_linux_arm64.tar.gz"), files)
			writeChecksums(archives)
		}, "LICENSE in coach_linux_arm64.tar.gz is not a regular file"),
		Entry("when checksums.txt has a line of another form", func(archives string) {
			editChecksums(archives, func(line string) string {
				return strings.Replace(line, "  coach_linux_arm64", "\tcoach_linux_arm64", 1)
			})
		}, "not a SHA-256 digest and a file name"),
		Entry("when an archive's digest is not the one in checksums.txt", func(archives string) {
			writeArchive(filepath.Join(archives, "coach_linux_arm64.tar.gz"), append(releaseFiles(platformBuilds[2], "1.2.3"), archiveFile{name: "extra", mode: 0o644}))
		}, "coach_linux_arm64.tar.gz does not match checksums.txt"),
		Entry("when checksums.txt does not list an archive", func(archives string) {
			editChecksums(archives, func(line string) string {
				if strings.HasSuffix(line, "coach_darwin_x86_64.tar.gz\n") {
					return ""
				}
				return line
			})
		}, "checksums.txt does not list coach_darwin_x86_64.tar.gz"),
		Entry("when checksums.txt lists an archive twice", func(archives string) {
			editChecksums(archives, func(line string) string {
				if strings.HasSuffix(line, "coach_darwin_x86_64.tar.gz\n") {
					return line + line
				}
				return line
			})
		}, "checksums.txt lists coach_darwin_x86_64.tar.gz more than once"),
		Entry("when an archive is missing", func(archives string) {
			Expect(os.Remove(filepath.Join(archives, "coach_windows_x86_64.zip"))).To(Succeed())
		}, "coach_windows_x86_64.zip"),
		Entry("when the release has a platform that no package covers", func(archives string) {
			editChecksums(archives, func(line string) string {
				if strings.HasSuffix(line, "coach_windows_x86_64.zip\n") {
					return line + strings.Replace(line, "windows_x86_64", "windows_arm64", 1)
				}
				return line
			})
		}, "no npm package covers coach_windows_arm64.zip"),
		Entry("when an archive holds no binary", func(archives string) {
			writeArchive(filepath.Join(archives, "coach_linux_x86_64.tar.gz"), releaseFiles(platformBuilds[3], "1.2.3")[:2])
			writeChecksums(archives)
		}, "coach_linux_x86_64.tar.gz"),
		Entry("when an archive holds no license", func(archives string) {
			writeArchive(filepath.Join(archives, "coach_windows_x86_64.zip"), releaseFiles(platformBuilds[4], "1.2.3")[1:])
			writeChecksums(archives)
		}, "coach_windows_x86_64.zip"),
	)

	DescribeTable("refuses a tag that is not v and a full version",
		func(tag string) {
			out := filepath.Join(GinkgoT().TempDir(), "packages")

			result := runPack(writeReleaseArchives("1.2.3"), tag, out)

			Expect(result.exitCode).To(Equal(1))
			Expect(result.stderr).To(ContainSubstring("is not a release tag"))
			Expect(tarballsIn(out)).To(BeEmpty())
		},
		Entry("without the v", "1.2.3"),
		Entry("without a patch number", "v1.2"),
		Entry("with text after the version", "v1.2.3 latest"),
		Entry("with a leading zero, which npm rewrites", "v1.02.3"),
	)

	It("refuses an output folder that already holds files", func() {
		out := GinkgoT().TempDir()
		stale := filepath.Join(out, "lousy-agents-coach-1.0.0.tgz")
		Expect(os.WriteFile(stale, []byte("from an earlier run"), 0o644)).To(Succeed())

		result := runPack(writeReleaseArchives("1.2.3"), "v1.2.3", out)

		Expect(result.exitCode).To(Equal(1))
		Expect(result.stderr).To(ContainSubstring("is not empty: it holds lousy-agents-coach-1.0.0.tgz"))
		Expect(tarballsIn(out)).To(ConsistOf(stale))
	})

	When("npm fails", func() {
		It("shows npm's reason and leaves nothing behind", func() {
			result, folder := packWithNpm("echo 'npm error code ENOSPC' >&2; exit 1")

			Expect(result.exitCode).To(Equal(1))
			Expect(result.stderr).To(ContainSubstring("npm error code ENOSPC"))
			Expect(filesUnder(folder)).To(BeEmpty())
		})

		It("notices when npm reports success without writing a package", func() {
			result, folder := packWithNpm("exit 0")

			Expect(result.exitCode).To(Equal(1))
			Expect(result.stderr).To(ContainSubstring("npm wrote no lousy-agents-coach-"))
			Expect(filesUnder(folder)).To(BeEmpty())
		})
	})

	It("packs even when the user's npm settings ask for a dry run", func() {
		out := filepath.Join(GinkgoT().TempDir(), "packages")
		command := packCommand(released.archives, released.tag, out)
		command.Env = append(os.Environ(), "npm_config_dry_run=true")

		result := run(command)

		Expect(result.exitCode).To(BeZero(), result.stderr)
		Expect(digestsIn(out)).To(Equal(digestsIn(released.directory)))
	})

	DescribeTable("removes its temporary files when it is stopped",
		func(signal syscall.Signal, code int) {
			folder := GinkgoT().TempDir()
			running := filepath.Join(GinkgoT().TempDir(), "npm-is-running")
			command := packCommand(released.archives, released.tag, filepath.Join(folder, "packages"))
			command.Env = withNpm("touch '" + running + "'; exec sleep 30")
			Expect(command.Start()).To(Succeed())
			DeferCleanup(func() { _ = command.Process.Kill() })
			Eventually(running, "20s").Should(BeAnExistingFile())

			stopped := time.Now()
			Expect(command.Process.Signal(signal)).To(Succeed())
			_ = command.Wait()

			Expect(time.Since(stopped)).To(BeNumerically("<", 15*time.Second), "npm must be stopped too")
			Expect(command.ProcessState.ExitCode()).To(Equal(code))
			Expect(filesUnder(folder)).To(BeEmpty())
		},
		Entry("by SIGINT", syscall.SIGINT, 130),
		Entry("by SIGTERM", syscall.SIGTERM, 143),
		Entry("by a closed terminal", syscall.SIGHUP, 129),
	)

	It("removes its temporary files when it is stopped again while it cleans up", func() {
		folder := GinkgoT().TempDir()
		running := filepath.Join(GinkgoT().TempDir(), "npm-is-running")
		command := packCommand(released.archives, released.tag, filepath.Join(folder, "packages"))
		command.Env = withNpm("touch '" + running + "'; exec sleep 30")
		Expect(command.Start()).To(Succeed())
		DeferCleanup(func() { _ = command.Process.Kill() })
		Eventually(running, "20s").Should(BeAnExistingFile())
		ended := make(chan error, 1)
		go func() { ended <- command.Wait() }()

		for stopped := false; !stopped; {
			_ = command.Process.Signal(syscall.SIGINT)
			select {
			case <-ended:
				stopped = true
			case <-time.After(time.Millisecond):
			}
		}

		Expect(command.ProcessState.ExitCode()).To(Equal(130))
		Expect(filesUnder(folder)).To(BeEmpty())
	})
})

// withNpm returns an environment in which npm is a shell script with the given body.
func withNpm(body string) []string {
	GinkgoHelper()
	bin := GinkgoT().TempDir()
	Expect(os.WriteFile(filepath.Join(bin, "npm"), []byte("#!/bin/sh\n"+body+"\n"), 0o755)).To(Succeed())
	return append(os.Environ(), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func packWithNpm(body string) (scriptResult, string) {
	GinkgoHelper()
	folder := GinkgoT().TempDir()
	command := packCommand(released.archives, released.tag, filepath.Join(folder, "packages"))
	command.Env = withNpm(body)
	return run(command), folder
}

func editChecksums(archives string, edit func(line string) string) {
	GinkgoHelper()
	body, err := os.ReadFile(checksumsPath(archives))
	Expect(err).NotTo(HaveOccurred())
	var edited strings.Builder
	for _, line := range strings.SplitAfter(string(body), "\n") {
		edited.WriteString(edit(line))
	}
	Expect(edited.String()).NotTo(Equal(string(body)), "the edit must change checksums.txt")
	Expect(os.WriteFile(checksumsPath(archives), []byte(edited.String()), 0o644)).To(Succeed())
}
