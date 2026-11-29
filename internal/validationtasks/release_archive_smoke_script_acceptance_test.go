package validationtasks

import (
	"archive/tar"
	"compress/gzip"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const releaseArchiveSmokeScript = ".github/scripts/smoke-release-archive.sh"

const stubCoachScript = `#!/bin/sh
case "$1" in
--version) @VERSION@ ;;
codesignal) printf 'cwd=%s\nargs=%s\nbinary=%s\n' "$(pwd)" "$*" "$0" >"$SMOKE_LOG"; @CODESIGNAL@ ;;
esac
`

type smokeRun struct {
	output   string
	exitCode int
	log      string
	repo     string
}

// packageArchive writes a .tar.gz the way .goreleaser.yaml lays one out: the binary at the root beside LICENSE and
// README.md. A nil binary leaves the binary out.
func packageArchive(directory string, binary []byte) string {
	GinkgoHelper()
	path := filepath.Join(directory, "coach_linux_x86_64.tar.gz")
	file, err := os.Create(path)
	Expect(err).NotTo(HaveOccurred())
	defer file.Close()
	gzipWriter := gzip.NewWriter(file)
	defer gzipWriter.Close()
	tarWriter := tar.NewWriter(gzipWriter)
	defer tarWriter.Close()
	entries := map[string][]byte{"LICENSE": []byte("license\n"), "README.md": []byte("readme\n")}
	if binary != nil {
		entries["coach"] = binary
	}
	for name, content := range entries {
		mode := int64(0o644)
		if name == "coach" {
			mode = 0o755
		}
		Expect(tarWriter.WriteHeader(&tar.Header{Name: name, Mode: mode, Size: int64(len(content))})).To(Succeed())
		_, err := tarWriter.Write(content)
		Expect(err).NotTo(HaveOccurred())
	}
	return path
}

func stubCoach(versionBehaviour, codesignalBehaviour string) []byte {
	return []byte(strings.NewReplacer("@VERSION@", versionBehaviour, "@CODESIGNAL@", codesignalBehaviour).Replace(stubCoachScript))
}

func runSmoke(extraPath string, arguments ...string) smokeRun {
	GinkgoHelper()
	repo := GinkgoT().TempDir()
	return runSmokeScript(repo, extraPath, append(arguments, repo)...)
}

func runSmokeScript(repo, extraPath string, arguments ...string) smokeRun {
	GinkgoHelper()
	script, err := filepath.Abs(filepath.Join("..", "..", releaseArchiveSmokeScript))
	Expect(err).NotTo(HaveOccurred())
	logPath := filepath.Join(GinkgoT().TempDir(), "codesignal.log")
	command := exec.Command(script, arguments...)
	command.Env = append(os.Environ(), "SMOKE_LOG="+logPath)
	if extraPath != "" {
		command.Env = append(command.Env, "PATH="+extraPath+string(os.PathListSeparator)+os.Getenv("PATH"))
	}
	output, runErr := command.CombinedOutput()
	result := smokeRun{output: string(output), repo: repo}
	var exitErr *exec.ExitError
	switch {
	case runErr == nil:
	case errors.As(runErr, &exitErr):
		result.exitCode = exitErr.ExitCode()
	default:
		Fail("the smoke script could not be started: " + runErr.Error())
	}
	if recorded, readErr := os.ReadFile(logPath); readErr == nil {
		result.log = string(recorded)
	}
	return result
}

var _ = Describe("the release archive smoke script (#276)", func() {
	var directory string

	BeforeEach(func() {
		directory = GinkgoT().TempDir()
	})

	It("passes an archive whose binary reports a version and scans the repository", func() {
		result := runSmoke("", packageArchive(directory, stubCoach("echo coach v0.0.0-test", "exit 0")))

		Expect(result.exitCode).To(Equal(0), "output:\n%s", result.output)
	})

	It("runs the extracted binary by path in the repository, with the arguments the release gate names", func() {
		result := runSmoke("", packageArchive(directory, stubCoach("echo coach v0.0.0-test", "exit 0")))

		Expect(result.log).To(ContainSubstring("cwd=" + result.repo))
		Expect(result.log).To(ContainSubstring("args=codesignal --baseline --fail-on-incomplete-coverage"))
		Expect(result.log).NotTo(ContainSubstring("binary=coach\n"), "a coach found on PATH would not be the archive's")
		Expect(result.log).NotTo(ContainSubstring("binary="+result.repo), "the archive is not unpacked into the scanned repository")
	})

	DescribeTable("fails, naming the step, for a broken archive",
		func(binary []byte, wantInOutput string) {
			result := runSmoke("", packageArchive(directory, binary))

			Expect(result.exitCode).To(Equal(1), "output:\n%s", result.output)
			Expect(result.output).To(ContainSubstring(wantInOutput))
		},
		Entry("a binary that exits non-zero on --version", stubCoach("exit 1", "exit 0"), "--version"),
		Entry("a binary that prints no version", stubCoach("exit 0", "exit 0"), "--version"),
		Entry("a binary the system cannot execute", []byte("not an executable, no interpreter line\n"), "--version"),
		Entry("a binary whose baseline scan exits 3 (coverage incomplete)", stubCoach("echo v1", "exit 3"), "codesignal --baseline"),
		Entry("a binary whose baseline scan exits 1", stubCoach("echo v1", "exit 1"), "codesignal --baseline"),
		Entry("an archive with no coach in it", nil, "holds no coach binary"),
	)

	Describe("keeps the job log short", func() {
		const longScan = "i=1; while [ $i -le 200 ]; do echo scan-line-$i; i=$((i+1)); done"

		It("prints only the first lines of a scan that passes", func() {
			result := runSmoke("", packageArchive(directory, stubCoach("echo v1", longScan+"; exit 0")))

			Expect(result.exitCode).To(Equal(0), "output:\n%s", result.output)
			Expect(result.output).To(ContainSubstring("scan-line-1\n"))
			Expect(result.output).To(ContainSubstring("scan-line-8\n"))
			Expect(result.output).NotTo(ContainSubstring("scan-line-9\n"))
		})

		It("prints more of a scan that fails, and still names the step", func() {
			result := runSmoke("", packageArchive(directory, stubCoach("echo v1", longScan+"; exit 3")))

			Expect(result.exitCode).To(Equal(1), "output:\n%s", result.output)
			Expect(result.output).To(ContainSubstring("scan-line-40\n"))
			Expect(result.output).NotTo(ContainSubstring("scan-line-41\n"))
			Expect(result.output).To(ContainSubstring("codesignal --baseline"))
		})
	})

	It("fails for a corrupted archive", func() {
		path := filepath.Join(directory, "coach_linux_x86_64.tar.gz")
		Expect(os.WriteFile(path, []byte("this is not gzip"), 0o644)).To(Succeed())

		result := runSmoke("", path)

		Expect(result.exitCode).To(Equal(1), "output:\n%s", result.output)
		Expect(result.output).To(ContainSubstring("extract"))
	})

	It("fails for an archive that is not there", func() {
		result := runSmoke("", filepath.Join(directory, "missing.tar.gz"))

		Expect(result.exitCode).To(Equal(1), "output:\n%s", result.output)
		Expect(result.output).To(ContainSubstring("missing.tar.gz"))
	})

	It("fails when a working coach on PATH sits beside a broken one in the archive", func() {
		decoys := GinkgoT().TempDir()
		Expect(os.WriteFile(filepath.Join(decoys, "coach"), stubCoach("echo decoy", "exit 0"), 0o755)).To(Succeed())

		result := runSmoke(decoys, packageArchive(directory, stubCoach("exit 1", "exit 0")))

		Expect(result.exitCode).To(Equal(1), "output:\n%s", result.output)
		Expect(result.log).To(BeEmpty(), "the decoy must not have scanned the repository")
	})

	It("exits 2 with a usage line when it is given no archive", func() {
		result := runSmokeScript(GinkgoT().TempDir(), "")

		Expect(result.exitCode).To(Equal(2), "output:\n%s", result.output)
		Expect(result.output).To(ContainSubstring("usage"))
	})
})
