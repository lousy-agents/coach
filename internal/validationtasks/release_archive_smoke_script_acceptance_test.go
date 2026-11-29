package validationtasks

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const stubCoachScript = `#!/bin/sh
case "$1" in
--version) @VERSION@ ;;
codesignal)
  {
    printf 'cwd=%s\nargs=%s\nbinary=%s\n' "$(pwd)" "$*" "$0"
    printf 'tree=%s\nfirst=%s\n' "$(git rev-parse 'HEAD^{tree}')" "$(git rev-list --max-parents=0 HEAD)"
  } >>"$SMOKE_LOG"
  case "$2" in
  --baseline) printf '%s\n' "$STUB_BASELINE"; @BASELINE_EXIT@ ;;
  --base) printf '%s\n' "$STUB_DIFF"; @DIFF_EXIT@ ;;
  esac ;;
esac
`

const (
	goodBaselineReport = `{"summary":{"files_analyzed":2,"baseline_signals":2}}`
	goodDiffReport     = `{"summary":{"introduced_signals":1,"existing_signals":1,"resolved_signals":1,"unknown_signals":0}}`
)

type stubBehaviour struct {
	version, baselineExit, diffExit string
}

func goodStub() stubBehaviour {
	return stubBehaviour{version: "echo coach v0.0.0-test", baselineExit: "exit 0", diffExit: "exit 0"}
}

func (b stubBehaviour) binary() []byte {
	return []byte(strings.NewReplacer("@VERSION@", b.version, "@BASELINE_EXIT@", b.baselineExit, "@DIFF_EXIT@", b.diffExit).Replace(stubCoachScript))
}

type smokeOptions struct {
	binary        []byte
	archiveBytes  []byte
	smokeDir      string
	checksums     func(archive string) map[string]string
	baselineJSON  string
	diffJSON      string
	extraPath     string
	temporaryRoot string
	environment   []string
}

type smokeRun struct {
	output   string
	exitCode int
	log      string
	evidence string
	workdir  string
	archive  string
}

func defaultSmoke() smokeOptions {
	return smokeOptions{
		binary: goodStub().binary(),
		checksums: func(archive string) map[string]string {
			return map[string]string{linuxArchiveName: fileDigest(archive)}
		},
		baselineJSON: goodBaselineReport,
		diffJSON:     goodDiffReport,
	}
}

func runSmokeScript(options smokeOptions) smokeRun {
	GinkgoHelper()
	if _, err := exec.LookPath("jq"); err != nil {
		if os.Getenv("CI") != "" {
			Fail("jq is required on PATH in CI: " + err.Error())
		}
		Skip("jq is not on PATH: " + err.Error())
	}
	directory := GinkgoT().TempDir()
	archive := packageArchive(directory, options.binary)
	if options.archiveBytes != nil {
		Expect(os.WriteFile(archive, options.archiveBytes, 0o644)).To(Succeed())
	}
	checksums := writeChecksums(directory, options.checksums(archive))
	smokeDir := options.smokeDir
	if smokeDir == "" {
		smokeDir = repositoryPath(releaseSmokeDirectory)
	}
	workdir := GinkgoT().TempDir()
	logPath := filepath.Join(GinkgoT().TempDir(), "smoke.log")
	evidencePath := filepath.Join(GinkgoT().TempDir(), "smoke-evidence", "evidence.json")

	command := exec.Command(repositoryPath(releaseArchiveSmokeScript), archive, checksums, smokeDir, evidencePath)
	command.Dir = workdir
	command.Env = append(os.Environ(),
		"SMOKE_LOG="+logPath, "STUB_BASELINE="+options.baselineJSON, "STUB_DIFF="+options.diffJSON,
		"SMOKE_RUNNER=ubuntu-24.04", "GITHUB_RUN_ID=424242", "GITHUB_RUN_ATTEMPT=2",
		"ImageOS=ubuntu24", "ImageVersion=20260101.1")
	if options.extraPath != "" {
		command.Env = append(command.Env, "PATH="+options.extraPath+string(os.PathListSeparator)+os.Getenv("PATH"))
	}
	if options.temporaryRoot != "" {
		command.Env = append(command.Env, "TMPDIR="+options.temporaryRoot)
	}
	command.Env = append(command.Env, options.environment...)
	output, runErr := command.CombinedOutput()

	result := smokeRun{output: string(output), workdir: workdir, archive: archive}
	var exitErr *exec.ExitError
	switch {
	case runErr == nil:
	case errors.As(runErr, &exitErr):
		result.exitCode = exitErr.ExitCode()
	default:
		Fail("the smoke script could not be started: " + runErr.Error())
	}
	if recorded, err := os.ReadFile(logPath); err == nil {
		result.log = string(recorded)
	}
	if recorded, err := os.ReadFile(evidencePath); err == nil {
		result.evidence = string(recorded)
	}
	return result
}

func expectFailureNaming(result smokeRun, text string) {
	GinkgoHelper()
	Expect(result.exitCode).To(Equal(1), "output:\n%s", result.output)
	Expect(result.output).To(ContainSubstring(text))
	Expect(result.evidence).To(BeEmpty(), "a failed smoke leaves no evidence record")
}

func editExpectations(change func(expected map[string]any)) string {
	GinkgoHelper()
	return copySmokeDirectory(func(root string) {
		path := filepath.Join(root, "expected.json")
		raw, err := os.ReadFile(path)
		Expect(err).NotTo(HaveOccurred())
		var expected map[string]any
		Expect(json.Unmarshal(raw, &expected)).To(Succeed())
		change(expected)
		raw, err = json.Marshal(expected)
		Expect(err).NotTo(HaveOccurred())
		Expect(os.WriteFile(path, raw, 0o644)).To(Succeed())
	})
}

func setExpected(section, key string, value any) string {
	return editExpectations(func(expected map[string]any) { expected[section].(map[string]any)[key] = value })
}

var _ = Describe("the release archive smoke script (#276)", func() {
	It("passes an archive whose binary reports one version line and whose fixture scans match the expectations", func() {
		result := runSmokeScript(defaultSmoke())

		Expect(result.exitCode).To(Equal(0), "output:\n%s", result.output)
	})

	Describe("AC-1: the archive's digest is checked against checksums.txt before it is extracted", func() {
		DescribeTable("fails, and runs nothing from the archive",
			func(checksums func(archive string) map[string]string, text string) {
				options := defaultSmoke()
				options.checksums = checksums
				result := runSmokeScript(options)

				expectFailureNaming(result, text)
				Expect(result.log).To(BeEmpty(), "the archive was not extracted and run")
			},
			Entry("a digest that differs", func(string) map[string]string {
				return map[string]string{linuxArchiveName: strings.Repeat("0", 64)}
			}, "checksum"),
			Entry("an archive the manifest does not list", func(archive string) map[string]string {
				return map[string]string{"coach_other_x86_64.tar.gz": fileDigest(archive)}
			}, "not listed"),
		)

		Describe("the digest is judged before the archive is looked inside", func() {
			notAnArchive := []byte("this is not a gzip stream\n")

			It("reports a checksum mismatch, not an extraction failure, for an archive that is not a tarball", func() {
				options := defaultSmoke()
				options.archiveBytes = notAnArchive
				options.checksums = func(string) map[string]string {
					return map[string]string{linuxArchiveName: strings.Repeat("0", 64)}
				}

				result := runSmokeScript(options)

				expectFailureNaming(result, "checksum")
				Expect(result.output).NotTo(ContainSubstring("could not extract"))
			})

			It("reports the extraction failure when the digest matches and the archive is still not a tarball", func() {
				options := defaultSmoke()
				options.archiveBytes = notAnArchive

				expectFailureNaming(runSmokeScript(options), "could not extract")
			})
		})

		It("fails when the manifest is not there", func() {
			directory := GinkgoT().TempDir()
			archive := packageArchive(directory, goodStub().binary())
			command := exec.Command(repositoryPath(releaseArchiveSmokeScript), archive, filepath.Join(directory, "absent.txt"), repositoryPath(releaseSmokeDirectory), filepath.Join(directory, "evidence.json"))
			output, err := command.CombinedOutput()

			var exitErr *exec.ExitError
			Expect(errors.As(err, &exitErr)).To(BeTrue(), "output:\n%s", output)
			Expect(exitErr.ExitCode()).To(Equal(1))
			Expect(string(output)).To(ContainSubstring("absent.txt"))
		})
	})

	Describe("AC-2: the binary run is the one extracted from the archive", func() {
		It("runs it by path, in the fixture repository, never in the checkout", func() {
			result := runSmokeScript(defaultSmoke())

			Expect(result.log).To(ContainSubstring("binary=/"), "the extracted binary is run by absolute path")
			Expect(result.log).NotTo(ContainSubstring("binary=coach\n"))
			Expect(result.log).NotTo(ContainSubstring("cwd=" + result.workdir))
		})

		It("fails when a working coach on PATH sits beside a broken one in the archive", func() {
			decoys := GinkgoT().TempDir()
			Expect(os.WriteFile(filepath.Join(decoys, "coach"), goodStub().binary(), 0o755)).To(Succeed())
			options := defaultSmoke()
			options.extraPath = decoys
			options.binary = stubBehaviour{version: "exit 1", baselineExit: "exit 0", diffExit: "exit 0"}.binary()

			result := runSmokeScript(options)

			expectFailureNaming(result, "--version")
			Expect(result.log).To(BeEmpty(), "the decoy must not have scanned anything")
		})

		DescribeTable("fails for a broken archive, naming what broke",
			func(binary []byte, text string) {
				options := defaultSmoke()
				options.binary = binary
				result := runSmokeScript(options)

				expectFailureNaming(result, text)
			},
			Entry("a binary the system cannot execute", []byte("not an executable, no interpreter line\n"), "--version"),
			Entry("an archive with no coach in it", nil, "holds no coach binary"),
		)
	})

	Describe("AC-3: --version exits 0 and prints exactly one non-empty line on standard output", func() {
		DescribeTable("fails when it does not",
			func(version string) {
				options := defaultSmoke()
				options.binary = stubBehaviour{version: version, baselineExit: "exit 0", diffExit: "exit 0"}.binary()

				expectFailureNaming(runSmokeScript(options), "--version")
			},
			Entry("it exits non-zero", "exit 1"),
			Entry("it exits non-zero after printing one line", "echo coach v1; exit 3"),
			Entry("it prints nothing", "exit 0"),
			Entry("it prints two lines", "printf 'one\\ntwo\\n'"),
			Entry("it prints a blank line", "echo"),
			Entry("it prints its version and then a blank line", "printf 'coach v1\\n\\n'"),
			Entry("it prints its version and then two blank lines", "printf 'coach v1\\n\\n\\n'"),
			Entry("it prints its version with no newline", "printf 'coach v1'"),
			Entry("it prints its version on standard error only", "echo coach v1 >&2"),
		)

		DescribeTable("says which part of the contract a version broke",
			func(version, message string) {
				options := defaultSmoke()
				options.binary = stubBehaviour{version: version, baselineExit: "exit 0", diffExit: "exit 0"}.binary()

				expectFailureNaming(runSmokeScript(options), message)
			},
			Entry("nothing on standard output", "exit 0", "printed nothing"),
			Entry("a blank first line", "echo", "blank first line"),
			Entry("a version followed by a blank line", "printf 'coach v1\\n\\n'", "exactly one newline-terminated line"),
		)

		It("accepts one line on standard output beside noise on standard error", func() {
			options := defaultSmoke()
			options.binary = stubBehaviour{version: "echo noise >&2; echo coach v1", baselineExit: "exit 0", diffExit: "exit 0"}.binary()

			Expect(runSmokeScript(options).exitCode).To(Equal(0))
		})
	})

	Describe("AC-4 to AC-6: the fixture is a new repository outside the checkout, and its tree is the expected one", func() {
		It("scans a repository whose first commit is the root and whose tree is the committed expectation", func() {
			result := runSmokeScript(defaultSmoke())
			expected := readExpected()

			Expect(result.log).To(ContainSubstring("tree=" + expected.Tree))
			Expect(result.log).To(MatchRegexp(`args=codesignal --base [0-9a-f]{40} --format json`))
			Expect(strings.Count(result.log, "first=")).To(Equal(2), "the baseline and the diff both ran in the fixture")
			firstCommit := regexpFirst(result.log, `first=([0-9a-f]{40})`)
			Expect(result.log).To(ContainSubstring("args=codesignal --base " + firstCommit + " --format json"))
		})

		It("fails when a fixture file differs from the committed tree, before anything is scanned", func() {
			options := defaultSmoke()
			options.smokeDir = copySmokeDirectory(func(root string) {
				path := filepath.Join(root, "second", "util", "util.go.fixture")
				content, err := os.ReadFile(path)
				Expect(err).NotTo(HaveOccurred())
				Expect(os.WriteFile(path, append(content, []byte("\n// changed\n")...), 0o644)).To(Succeed())
			})

			result := runSmokeScript(options)

			expectFailureNaming(result, "tree")
			Expect(result.log).NotTo(ContainSubstring("codesignal"), "nothing was scanned")
		})

		It("fails when the fixture would be built inside a git checkout", func() {
			checkout := GinkgoT().TempDir()
			Expect(exec.Command("git", "init", "-q", checkout).Run()).To(Succeed())
			inside := filepath.Join(checkout, "scratch")
			Expect(os.MkdirAll(inside, 0o755)).To(Succeed())
			options := defaultSmoke()
			options.temporaryRoot = inside

			result := runSmokeScript(options)

			expectFailureNaming(result, "inside a git working tree")
			Expect(result.log).NotTo(ContainSubstring("codesignal"))
		})
	})

	Describe("the scratch directory it extracts into", func() {
		DescribeTable("is removed whether the smoke passes or fails",
			func(change func(*smokeOptions), exitCode int) {
				scratch := GinkgoT().TempDir()
				options := defaultSmoke()
				options.temporaryRoot = scratch
				change(&options)

				Expect(runSmokeScript(options).exitCode).To(Equal(exitCode))

				leftovers, err := os.ReadDir(scratch)
				Expect(err).NotTo(HaveOccurred())
				Expect(leftovers).To(BeEmpty())
			},
			Entry("after a pass", func(*smokeOptions) {}, 0),
			Entry("after a failed assertion", func(options *smokeOptions) { options.baselineJSON = `{"summary":{"baseline_signals":1}}` }, 1),
		)
	})

	Describe("AC-7: the baseline scan's counts equal the expectations", func() {
		It("passes a report that omits files_unanalyzed, reading it as zero", func() {
			Expect(runSmokeScript(defaultSmoke()).exitCode).To(Equal(0))
		})

		It("passes a report that carries files_unanalyzed zero", func() {
			options := defaultSmoke()
			options.baselineJSON = `{"summary":{"baseline_signals":2,"files_unanalyzed":0}}`

			Expect(runSmokeScript(options).exitCode).To(Equal(0))
		})

		DescribeTable("fails, naming the count",
			func(mutate func(options *smokeOptions), text string) {
				options := defaultSmoke()
				mutate(&options)

				expectFailureNaming(runSmokeScript(options), text)
			},
			Entry("one baseline signal fewer than expected", func(o *smokeOptions) {
				o.baselineJSON = `{"summary":{"baseline_signals":1}}`
			}, "baseline_signals"),
			Entry("one baseline signal more than expected", func(o *smokeOptions) {
				o.baselineJSON = `{"summary":{"baseline_signals":3}}`
			}, "baseline_signals"),
			Entry("a file the scan could not analyze", func(o *smokeOptions) {
				o.baselineJSON = `{"summary":{"baseline_signals":2,"files_unanalyzed":1}}`
			}, "files_unanalyzed"),
			Entry("an expectation one above the report", func(o *smokeOptions) {
				o.smokeDir = setExpected("baseline", "baseline_signals", 3)
			}, "baseline_signals"),
			Entry("an expected baseline_signals of zero, which would pass a scan that analyzed nothing", func(o *smokeOptions) {
				o.smokeDir = setExpected("baseline", "baseline_signals", 0)
				o.baselineJSON = `{"summary":{"baseline_signals":0}}`
			}, "greater than zero"),
			Entry("a baseline scan that exits non-zero", func(o *smokeOptions) {
				o.binary = stubBehaviour{version: "echo v1", baselineExit: "exit 3", diffExit: "exit 0"}.binary()
			}, "--baseline"),
			Entry("a report that is not JSON", func(o *smokeOptions) {
				o.baselineJSON = "no report"
			}, "--baseline"),
		)
	})

	Describe("AC-8: the diff scan's lifecycle counts equal the expectations", func() {
		DescribeTable("fails, naming the count",
			func(mutate func(options *smokeOptions), text string) {
				options := defaultSmoke()
				mutate(&options)

				expectFailureNaming(runSmokeScript(options), text)
			},
			Entry("one introduced signal more", func(o *smokeOptions) {
				o.diffJSON = `{"summary":{"introduced_signals":2,"existing_signals":1,"resolved_signals":1,"unknown_signals":0}}`
			}, "introduced_signals"),
			Entry("one existing signal fewer", func(o *smokeOptions) {
				o.diffJSON = `{"summary":{"introduced_signals":1,"existing_signals":0,"resolved_signals":1,"unknown_signals":0}}`
			}, "existing_signals"),
			Entry("one resolved signal more", func(o *smokeOptions) {
				o.diffJSON = `{"summary":{"introduced_signals":1,"existing_signals":1,"resolved_signals":2,"unknown_signals":0}}`
			}, "resolved_signals"),
			Entry("one unknown signal", func(o *smokeOptions) {
				o.diffJSON = `{"summary":{"introduced_signals":1,"existing_signals":1,"resolved_signals":1,"unknown_signals":1}}`
			}, "unknown_signals"),
			Entry("an expectation one above the report", func(o *smokeOptions) {
				o.smokeDir = setExpected("diff", "introduced_signals", 2)
			}, "introduced_signals"),
			Entry("an expected introduced_signals of zero", func(o *smokeOptions) {
				o.smokeDir = setExpected("diff", "introduced_signals", 0)
				o.diffJSON = `{"summary":{"introduced_signals":0,"existing_signals":1,"resolved_signals":1,"unknown_signals":0}}`
			}, "greater than zero"),
			Entry("a diff scan that exits non-zero", func(o *smokeOptions) {
				o.binary = stubBehaviour{version: "echo v1", baselineExit: "exit 0", diffExit: "exit 1"}.binary()
			}, "--base"),
		)
	})

	Describe("AC-10: the environment is logged", func() {
		It("names the runner image, the architecture and the git version", func() {
			result := runSmokeScript(defaultSmoke())

			Expect(result.output).To(ContainSubstring("ubuntu24"))
			Expect(result.output).To(ContainSubstring("20260101.1"))
			Expect(result.output).To(MatchRegexp(`arch: \S+`))
			Expect(result.output).To(ContainSubstring("git version"))
		})
	})

	Describe("AC-12: one evidence record, written when every assertion has passed", func() {
		It("names the archive, the digest tested, the runner, the run and the attempt", func() {
			result := runSmokeScript(defaultSmoke())

			var record map[string]any
			Expect(json.Unmarshal([]byte(result.evidence), &record)).To(Succeed(), "evidence:\n%s", result.evidence)
			Expect(record).To(Equal(map[string]any{
				"archive": linuxArchiveName,
				"sha256":  fileDigest(result.archive),
				"runner":  "ubuntu-24.04",
				"run_id":  "424242",
				"attempt": "2",
			}))
		})

		It("is not written when an assertion fails", func() {
			options := defaultSmoke()
			options.baselineJSON = `{"summary":{"baseline_signals":1}}`

			Expect(runSmokeScript(options).evidence).To(BeEmpty())
		})
	})

	DescribeTable("exits 2 with a usage line unless it is given four non-empty arguments",
		func(arguments ...string) {
			output, err := exec.Command(repositoryPath(releaseArchiveSmokeScript), arguments...).CombinedOutput()

			var exitErr *exec.ExitError
			Expect(errors.As(err, &exitErr)).To(BeTrue(), "output:\n%s", output)
			Expect(exitErr.ExitCode()).To(Equal(2))
			Expect(string(output)).To(ContainSubstring("usage"))
		},
		Entry("one argument", "only-one"),
		Entry("five arguments", "a", "b", "c", "d", "e"),
		Entry("an empty archive", "", "b", "c", "d"),
		Entry("an empty checksums file", "a", "", "c", "d"),
		Entry("an empty smoke directory", "a", "b", "", "d"),
		Entry("an empty evidence path", "a", "b", "c", ""),
	)

	It("fails naming the archive when it is not there", func() {
		directory := GinkgoT().TempDir()
		checksums := writeChecksums(directory, map[string]string{linuxArchiveName: strings.Repeat("0", 64)})
		absent := filepath.Join(directory, linuxArchiveName)
		output, err := exec.Command(repositoryPath(releaseArchiveSmokeScript), absent, checksums, repositoryPath(releaseSmokeDirectory), filepath.Join(directory, "evidence.json")).CombinedOutput()

		var exitErr *exec.ExitError
		Expect(errors.As(err, &exitErr)).To(BeTrue(), "output:\n%s", output)
		Expect(exitErr.ExitCode()).To(Equal(1))
		Expect(string(output)).To(ContainSubstring("archive not found"))
	})
})

type smokeExpectations struct {
	Tree string `json:"tree"`
}

func readExpected() smokeExpectations {
	GinkgoHelper()
	raw, err := os.ReadFile(filepath.Join(repositoryPath(releaseSmokeDirectory), "expected.json"))
	Expect(err).NotTo(HaveOccurred())
	var expected smokeExpectations
	Expect(json.Unmarshal(raw, &expected)).To(Succeed())
	return expected
}

func regexpFirst(text, pattern string) string {
	GinkgoHelper()
	match := regexp.MustCompile(pattern).FindStringSubmatch(text)
	Expect(match).To(HaveLen(2), "no match for %s in:\n%s", pattern, text)
	return match[1]
}
