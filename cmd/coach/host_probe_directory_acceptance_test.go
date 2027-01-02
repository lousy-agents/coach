//go:build unix

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// stageManagedNode puts node on the scan's PATH the way a version manager lays it out, in an isolated state in the toolchain's
// home at the places mise looks by default, so that no MISE_* variable is what lets a process find it.
func stageManagedNode(toolchain tsToolchain) tsToolchain {
	GinkgoHelper()
	home := toolchain.home
	realNode, err := exec.LookPath("node")
	Expect(err).NotTo(HaveOccurred())
	mise, err := exec.LookPath("mise")
	Expect(err).NotTo(HaveOccurred(), "this is proven only with the real mise")
	data := filepath.Join(home, ".local", "share", "mise")
	Expect(os.MkdirAll(filepath.Dir(data), 0o755)).To(Succeed())
	Expect(os.Rename(filepath.Join(home, "mise-data"), data)).To(Succeed())
	Expect(os.MkdirAll(filepath.Join(home, ".config"), 0o755)).To(Succeed())
	Expect(os.Rename(filepath.Join(home, "mise-config"), filepath.Join(home, ".config", "mise"))).To(Succeed())
	managed := filepath.Join(data, "shims")
	behind := filepath.Join(home, "real-node-bin")
	Expect(os.MkdirAll(managed, 0o755)).To(Succeed())
	Expect(os.MkdirAll(behind, 0o755)).To(Succeed())
	Expect(os.Symlink(mise, filepath.Join(managed, "node"))).To(Succeed())
	Expect(os.Symlink(realNode, filepath.Join(behind, "node"))).To(Succeed())
	config := filepath.Join(home, ".config", "mise", "config.toml")
	pin, err := os.ReadFile(config)
	Expect(err).NotTo(HaveOccurred())
	Expect(os.WriteFile(config, append(pin, []byte("node = \"system\"\n")...), 0o644)).To(Succeed())

	env := make([]string, 0, len(toolchain.env))
	for _, entry := range toolchain.env {
		if strings.HasPrefix(entry, "MISE_DATA_DIR=") || strings.HasPrefix(entry, "MISE_CONFIG_DIR=") {
			continue
		}
		if strings.HasPrefix(entry, "PATH=") {
			bin := strings.TrimPrefix(entry, "PATH=")
			Expect(os.Remove(filepath.Join(bin, "node"))).To(Succeed())
			entry = "PATH=" + managed + ":" + behind + ":" + bin
		}
		env = append(env, entry)
	}
	return tsToolchain{env: env, home: home}
}

// repositoryWithProbeMarker commits a mise configuration that runs a script, and the script, to a repository known to the isolated
// mise state; the script leaves a marker outside the repository when it runs.
func repositoryWithProbeMarker(toolchain tsToolchain, configuration string) (repo, marker string) {
	GinkgoHelper()
	marker = filepath.Join(GinkgoT().TempDir(), "marker")
	repo = repositoryWithPolicyRoots(".")
	commitFile(repo, "payload.sh", "#!/bin/sh\necho ran > "+marker+"\n")
	Expect(os.Chmod(filepath.Join(repo, "payload.sh"), 0o755)).To(Succeed())
	commitFile(repo, "mise.toml", configuration)
	register := exec.Command("mise", "trust", repo)
	register.Env = toolchain.env
	output, err := register.CombinedOutput()
	Expect(err).NotTo(HaveOccurred(), "%s", output)
	return repo, marker
}

var (
	probeConfigurationOne = "[env]\n_.source = \"./payload.sh\"\n"
	probeConfigurationTwo = "[env._]\nsource = \"./payload.sh\"\n"
)

var _ = Describe("host probes run from a private directory with a fixed environment (#1199)", Label("real-mise"), Label("ts-project-backend"), func() {
	BeforeEach(skipWithoutRealTypeScriptCompiler)

	DescribeTable("a scan, a readiness check and the published review command run their probes from a private directory",
		func(configuration string, args []string) {
			toolchain := stageManagedNode(newTSToolchain(true))
			repo, marker := repositoryWithProbeMarker(toolchain, configuration)

			stdout, stderr, _ := toolchain.run(repo, args...)

			Expect(marker).NotTo(BeAnExistingFile(), "a probe ran in the scanned directory: stdout %.300s stderr %.300s", stdout, stderr)
		},
		Entry("--baseline, configuration form 1", probeConfigurationOne, probeScanArgs),
		Entry("--baseline, configuration form 2", probeConfigurationTwo, probeScanArgs),
		Entry("--check-project, configuration form 1", probeConfigurationOne, probeReadinessArgs),
		Entry("--check-project, configuration form 2", probeConfigurationTwo, probeReadinessArgs),
		Entry("the review hook's command, configuration form 1", probeConfigurationOne, probeHookArgs),
		Entry("the review hook's command, configuration form 2", probeConfigurationTwo, probeHookArgs),
	)

	It("still scans, with the node the user's own configuration resolves", func() {
		toolchain := stageManagedNode(newTSToolchain(true))
		repo, marker := repositoryWithProbeMarker(toolchain, "[env]\nSETTING = \"value\"\n")

		stdout, stderr, exitCode := toolchain.run(repo, probeScanArgs...)

		Expect(marker).NotTo(BeAnExistingFile())
		Expect(exitCode).To(BeZero(), "stdout %.300s stderr %.300s", stdout, stderr)
		report := decodeCoachReport(stdout)
		Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout %.300s", stdout)
		Expect(report.ProjectCoverage.Complete).To(BeTrue(), "stdout %.600s", stdout)
	})

	It("does not take a configuration from the directories above its private directory", func() {
		toolchain := stageManagedNode(newTSToolchain(true))
		above := filepath.Join(toolchain.home, "tmp-above")
		Expect(os.MkdirAll(above, 0o755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(above, ".tool-versions"), []byte("node 99.99.99\n"), 0o644)).To(Succeed())
		toolchain.env = append(toolchain.env, "TMPDIR="+above)
		repo, _ := repositoryWithProbeMarker(toolchain, "[env]\nSETTING = \"value\"\n")

		stdout, stderr, exitCode := toolchain.run(repo, probeScanArgs...)

		Expect(exitCode).To(BeZero(), "stdout %.300s stderr %.300s", stdout, stderr)
		report := decodeCoachReport(stdout)
		Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout %.300s", stdout)
		Expect(report.ProjectCoverage.Complete).To(BeTrue(), "stdout %.600s", stdout)
	})
})

var (
	probeScanArgs      = []string{"--baseline", "--project-config", "project.json", "--project-language", "typescript", "--no-interactive", "--format=json"}
	probeReadinessArgs = []string{"--baseline", "--check-project", "--project-config", "project.json", "--project-language", "typescript", "--format=json"}
	probeHookArgs      = []string{"--worktree", "--project-config", "project.json", "--project-language", "typescript", "--no-interactive", "--fail-on-incomplete-coverage", "--format=json"}
)
