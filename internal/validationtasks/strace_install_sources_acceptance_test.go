package validationtasks

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const straceInstallStep = "install file-syscall tracer"

// fakeAptGet stands in for the runner image's apt-get. It reads its sources the way apt does, from
// Dir::Etc::SourceList and every file under Dir::Etc::SourceParts (a path that names no directory, such as "-", reads
// none), over the layout actions/runner-images gives its 24.04 and 26.04 images:
// Ubuntu's archive in sources.list.d/ubuntu.sources, and a packages.microsoft.com list beside it whose refresh fails
// as it did in queue run 50730736906 ("403 Forbidden", "is no longer signed"). strace installs only from a refreshed
// Ubuntu list.
const fakeAptGet = `#!/usr/bin/env python3
import os, sys
state = os.environ["FAKE_APT_STATE"]
layout = {"/etc/apt/sources.list": [], "/etc/apt/sources.list.d": ["ubuntu.sources", "microsoft-prod.list"]}
options, words, args = {}, [], sys.argv[1:]
while args:
    word = args.pop(0)
    if word == "-o":
        key, _, value = args.pop(0).partition("=")
        options[key.lower()] = value
    else:
        words.append(word)
read = []
source_list = options.get("dir::etc::sourcelist", "/etc/apt/sources.list")
read += [os.path.basename(source_list)] if source_list.startswith("/etc/apt/sources.list.d/") else layout.get(source_list, [])
parts = options.get("dir::etc::sourceparts", "/etc/apt/sources.list.d")
if parts != "-":
    read += layout.get(parts, [])
if words[:1] == ["update"]:
    if "microsoft-prod.list" in read:
        print("E: The repository 'https://packages.microsoft.com/ubuntu/26.04/prod resolute InRelease' is no longer signed.", file=sys.stderr)
        sys.exit(100)
    open(os.path.join(state, "refreshed"), "w").write("\n".join(read))
    sys.exit(0)
if words[:1] == ["install"] and "-y" in words and "strace" in words:
    refreshed = open(os.path.join(state, "refreshed")).read().split() if os.path.exists(os.path.join(state, "refreshed")) else []
    if "ubuntu.sources" not in read or "ubuntu.sources" not in refreshed:
        print("E: Unable to locate package strace", file=sys.stderr)
        sys.exit(100)
    open(os.path.join(state, "installed"), "w").write("strace")
    sys.exit(0)
print("fake apt-get: unexpected arguments %r" % sys.argv[1:], file=sys.stderr)
sys.exit(2)
`

// runAgainstTheImageSources runs script with the shell flags Actions gives a bash run step.
func runAgainstTheImageSources(script string, env map[string]any) (installed bool, output string, err error) {
	GinkgoHelper()
	_, lookErr := exec.LookPath("python3")
	Expect(lookErr).NotTo(HaveOccurred(), "the stand-in apt-get runs on python3, which the runner image has")

	bin := GinkgoT().TempDir()
	state := GinkgoT().TempDir()
	Expect(os.WriteFile(filepath.Join(bin, "apt-get"), []byte(fakeAptGet), 0o755)).To(Succeed())
	Expect(os.WriteFile(filepath.Join(bin, "sudo"), []byte("#!/bin/sh\nexec \"$@\"\n"), 0o755)).To(Succeed())

	command := exec.Command("bash", "--noprofile", "--norc", "-eo", "pipefail", "-c", script)
	command.Env = append(os.Environ(), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"), "FAKE_APT_STATE="+state)
	for name, value := range env {
		command.Env = append(command.Env, name+"="+stringify(value))
	}
	combined, err := command.CombinedOutput()
	_, statErr := os.Stat(filepath.Join(state, "installed"))
	return statErr == nil, string(combined), err
}

// straceStep is the one step of job that runs apt, which is the one the stand-in judges: a second step that refreshed
// every source would fail the job whatever this one does.
func straceStep(yml, job string) map[string]any {
	GinkgoHelper()
	definition := workflowJob(yml, job)
	Expect(definition).NotTo(HaveKey("defaults"), "job defaults change the shell or directory every step runs in")
	var apt []map[string]any
	for _, step := range jobSteps(definition) {
		if strings.Contains(stringify(step["run"]), "apt") {
			apt = append(apt, step)
		}
	}
	Expect(apt).To(HaveLen(1), "%s runs apt in one step", job)
	Expect(apt[0]["name"]).To(Equal(straceInstallStep))
	return apt[0]
}

var _ = Describe("the strace install of the ts-project-backend jobs, run against the runner image's apt sources", func() {
	var yml string

	BeforeEach(func() {
		yml = readRepoText(".github/workflows/ci.yml")
	})

	It("is a stand-in that fails the way the image's sources failed a refresh of every source", func() {
		installed, output, err := runAgainstTheImageSources("sudo apt-get update && sudo apt-get install -y strace", nil)

		Expect(err).To(HaveOccurred())
		Expect(output).To(ContainSubstring("is no longer signed"))
		Expect(installed).To(BeFalse())
	})

	DescribeTable("installs strace from Ubuntu's archive when a third-party source of the image fails its refresh",
		func(job string) {
			step := straceStep(yml, job)
			Expect(mapKeys(step)).To(ContainElement("run"))
			Expect(mapKeys(step)).To(HaveEach(BeElementOf("name", "env", "run")), "a shell or working-directory key changes how the step runs")
			env, _ := step["env"].(map[string]any)

			installed, output, err := runAgainstTheImageSources(stringify(step["run"]), env)

			Expect(err).NotTo(HaveOccurred(), output)
			Expect(installed).To(BeTrue(), output)
		},
		Entry("ts-project-backend", "ts-project-backend"),
		Entry("ts-project-backend-node26", "ts-project-backend-node26"),
	)
})
