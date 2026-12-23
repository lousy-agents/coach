package validationtasks

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// coachLegs are the commands that run cmd/coach's specs, by the part of the split they belong to: the rest half runs
// the plain Test functions of cmd/coach as well, and the policy half runs only the suite.
func coachLegs(toml, yml string) map[string]string {
	GinkgoHelper()
	legs := map[string]string{
		"test-rest-coach": restCommands(toml)[1],
		"test-policy":     policyCommand(toml),
	}
	for _, job := range []string{"distro-git-coach", "distro-git-policy"} {
		commands := distroCommands(yml, job)
		Expect(commands).To(HaveLen(1), "%s runs one acceptance-ci-env command", job)
		legs[job] = commands[0]
	}
	return legs
}

var restLegs = []string{"test-rest-coach", "distro-git-coach"}

// ginkgoRun is a ginkgo command split as the CLI reads it: its own flags, the packages it runs, and the arguments it
// hands every test binary it starts.
type ginkgoRun struct {
	flags, packages, binaryArgs []string
}

func parseGinkgoRun(command string) (ginkgoRun, bool) {
	cli, passthrough, ok := ginkgoCommand(command)
	if !ok {
		return ginkgoRun{}, false
	}
	run := ginkgoRun{binaryArgs: passthrough}
	for _, word := range cli {
		if strings.HasPrefix(word, "./") {
			run.packages = append(run.packages, word)
		} else {
			run.flags = append(run.flags, word)
		}
	}
	return run, true
}

// flagNamed returns the values of every flag of the run named name, with one dash or two and with `=value`, and
// whether the run spells it at all.
func (r ginkgoRun) flagNamed(name string) (values []string, present bool) {
	for _, flag := range r.flags {
		flagName, value, _ := strings.Cut(strings.TrimLeft(flag, "-"), "=")
		if flagName == name {
			values = append(values, value)
			present = true
		}
	}
	return values, present
}

// probeModule writes a module of one package that holds a plain Test function and a Ginkgo suite of more specs than
// processes, each of which appends a line to a file named for it, and returns the module and the directory of those
// files. The module requires what the repository's own does, so the ginkgo CLI and the suite build from the module
// cache at the repository's versions.
func probeModule() (module, marks string) {
	GinkgoHelper()
	module, marks = GinkgoT().TempDir(), GinkgoT().TempDir()
	goMod := strings.Replace(readRepoText("go.mod"), "module github.com/lousy-agents/coach\n", "module probe\n", 1)
	Expect(goMod).To(HavePrefix("module probe\n"))
	Expect(os.WriteFile(filepath.Join(module, "go.mod"), []byte(goMod), 0o644)).To(Succeed())
	Expect(os.WriteFile(filepath.Join(module, "go.sum"), []byte(readRepoText("go.sum")), 0o644)).To(Succeed())
	source := `package probe

import (
	"os"
	"path/filepath"
	"testing"

	. "github.com/onsi/ginkgo/v2"
)

func mark(name string) {
	f, err := os.OpenFile(filepath.Join(os.Getenv("PROBE_MARKS"), name), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if _, err := f.WriteString("ran\n"); err != nil {
		panic(err)
	}
}

func TestPlain(t *testing.T) { mark("plain") }

func TestProbeAcceptance(t *testing.T) { RunSpecs(t, "probe") }

var _ = Describe("specs", func() {
	for _, name := range []string{"a", "b", "c", "d", "e", "f", "g", "h"} {
		It(name, func() { mark("spec-" + name) })
	}
})
`
	Expect(os.WriteFile(filepath.Join(module, "probe_test.go"), []byte(source), 0o644)).To(Succeed())
	return module, marks
}

// runLegOnProbe runs the leg's own ginkgo flags and test binary arguments over the probe package, under four
// processes, and returns how many times each mark was written.
func runLegOnProbe(leg ginkgoRun) map[string]int {
	GinkgoHelper()
	module, marks := probeModule()
	var flags []string
	for _, flag := range leg.flags {
		name, _, _ := strings.Cut(strings.TrimLeft(flag, "-"), "=")
		if name == "focus-file" || name == "skip-file" {
			continue
		}
		flags = append(flags, flag)
	}
	arguments := append(append([]string{"tool", "ginkgo", "--no-color"}, flags...), "./...")
	if len(leg.binaryArgs) > 0 {
		arguments = append(arguments, "--")
		for _, argument := range leg.binaryArgs {
			arguments = append(arguments, strings.ReplaceAll(argument, "TestCoachAcceptance", "TestProbeAcceptance"))
		}
	}
	command := exec.Command("go", arguments...)
	command.Dir = module
	command.Env = append(os.Environ(), "PROBE_MARKS="+marks, "GOMAXPROCS=4", "GOFLAGS=-mod=mod", "GOPROXY=off")
	output, err := command.CombinedOutput()
	Expect(err).NotTo(HaveOccurred(), "go %v: %s", arguments, output)
	Expect(string(output)).To(ContainSubstring("Running in parallel across 4 processes"), "the leg's flags ran the probe in parallel")

	counts := map[string]int{}
	entries, err := os.ReadDir(marks)
	Expect(err).NotTo(HaveOccurred())
	for _, entry := range entries {
		content, err := os.ReadFile(filepath.Join(marks, entry.Name()))
		Expect(err).NotTo(HaveOccurred())
		counts[entry.Name()] = strings.Count(string(content), "ran\n")
	}
	return counts
}

var _ = Describe("cmd/coach's specs in parallel processes, in every leg that runs them", func() {
	var toml, yml string

	BeforeEach(func() {
		toml = readRepoText("mise.toml")
		yml = readRepoText(".github/workflows/ci.yml")
	})

	It("runs every cmd/coach leg under the ginkgo CLI with -p, over cmd/coach alone, with the process count -p takes from GOMAXPROCS", func() {
		for name, command := range coachLegs(toml, yml) {
			run, isGinkgo := parseGinkgoRun(command)
			Expect(isGinkgo).To(BeTrue(), "%s runs %q", name, command)
			Expect(run.flags).To(ContainElement("-p"), name)
			for _, override := range []string{"procs", "nodes"} {
				_, present := run.flagNamed(override)
				Expect(present).To(BeFalse(), "%s sets --%s", name, override)
			}
			Expect(run.packages).To(Equal([]string{"./cmd/coach"}), name)
		}
	})

	It("hands the test binaries of the rest legs no arguments, so the CLI runs the plain Test functions on process 1 alone", func() {
		for _, name := range restLegs {
			run, isGinkgo := parseGinkgoRun(coachLegs(toml, yml)[name])
			Expect(isGinkgo).To(BeTrue(), name)
			Expect(run.binaryArgs).To(BeEmpty(), name)
		}
	})

	It("hands the test binaries of the policy legs only the suite's entry point, so they run no plain Test function, and fails them when the pattern selects no spec", func() {
		for _, name := range []string{"test-policy", "distro-git-policy"} {
			run, isGinkgo := parseGinkgoRun(coachLegs(toml, yml)[name])
			Expect(isGinkgo).To(BeTrue(), name)
			Expect(run.binaryArgs).To(Equal([]string{"-test.run=TestCoachAcceptance"}), name)
			_, failsEmpty := run.flagNamed("fail-on-empty")
			Expect(failsEmpty).To(BeTrue(), name)
		}
	})

	DescribeTable("runs every spec once, and the plain Test functions once in a rest leg and never in a policy leg, as go test did, when the leg's own flags run a probe package",
		func(name string, plainRuns int) {
			run, isGinkgo := parseGinkgoRun(coachLegs(toml, yml)[name])
			Expect(isGinkgo).To(BeTrue(), name)

			counts := runLegOnProbe(run)

			Expect(counts["plain"]).To(Equal(plainRuns), name)
			for _, spec := range []string{"a", "b", "c", "d", "e", "f", "g", "h"} {
				Expect(counts).To(HaveKeyWithValue("spec-"+spec, 1), name)
			}
		},
		Entry("test-rest-coach", "test-rest-coach", 1),
		Entry("distro-git-coach", "distro-git-coach", 1),
		Entry("test-policy", "test-policy", 0),
		Entry("distro-git-policy", "distro-git-policy", 0),
	)
})
