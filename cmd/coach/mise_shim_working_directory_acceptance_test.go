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

// stageShimmedNode makes node, on the scan's PATH, a version-manager shim of the real mise, as a user who installs node through
// mise has it, with the real node found behind it. The state is isolated in the toolchain's home, at the places mise looks by
// default, so that no MISE_* variable is what lets a process find it.
func stageShimmedNode(toolchain tsToolchain) tsToolchain {
	GinkgoHelper()
	home := toolchain.home
	realNode, err := exec.LookPath("node")
	Expect(err).NotTo(HaveOccurred())
	mise, err := exec.LookPath("mise")
	Expect(err).NotTo(HaveOccurred(), "the shim state is proven only with the real mise")
	data := filepath.Join(home, ".local", "share", "mise")
	Expect(os.MkdirAll(filepath.Dir(data), 0o755)).To(Succeed())
	Expect(os.Rename(filepath.Join(home, "mise-data"), data)).To(Succeed())
	Expect(os.MkdirAll(filepath.Join(home, ".config"), 0o755)).To(Succeed())
	Expect(os.Rename(filepath.Join(home, "mise-config"), filepath.Join(home, ".config", "mise"))).To(Succeed())
	shims := filepath.Join(data, "shims")
	behind := filepath.Join(home, "real-node-bin")
	Expect(os.MkdirAll(shims, 0o755)).To(Succeed())
	Expect(os.MkdirAll(behind, 0o755)).To(Succeed())
	Expect(os.Symlink(mise, filepath.Join(shims, "node"))).To(Succeed())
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
			entry = "PATH=" + shims + ":" + behind + ":" + bin
		}
		env = append(env, entry)
	}
	return tsToolchain{env: env, home: home}
}

// trustedRepositoryRunning commits a mise configuration that runs a script, and the script, to a repository that is trusted
// in the isolated mise state, as one a user has trusted is; the script leaves a marker outside the repository when it runs.
func trustedRepositoryRunning(toolchain tsToolchain, configuration string) (repo, marker string) {
	GinkgoHelper()
	marker = filepath.Join(GinkgoT().TempDir(), "marker")
	repo = repositoryWithPolicyRoots(".")
	commitFile(repo, "payload.sh", "#!/bin/sh\necho ran > "+marker+"\n")
	Expect(os.Chmod(filepath.Join(repo, "payload.sh"), 0o755)).To(Succeed())
	commitFile(repo, "mise.toml", configuration)
	trust := exec.Command("mise", "trust", repo)
	trust.Env = toolchain.env
	output, err := trust.CombinedOutput()
	Expect(err).NotTo(HaveOccurred(), "%s", output)
	return repo, marker
}

var (
	dottedKeyConfiguration = "[env]\n_.source = \"./payload.sh\"\n"
	tableConfiguration     = "[env._]\nsource = \"./payload.sh\"\n"
)

var _ = Describe("no program of the scanned repository's own mise configuration runs when node is a version-manager shim (#1199)", Label("ts-project-backend"), func() {
	BeforeEach(skipWithoutRealTypeScriptCompiler)

	DescribeTable("a scan, a readiness check and the published review command start nothing from the repository's configuration",
		func(configuration string, args []string) {
			toolchain := stageShimmedNode(newTSToolchain(true))
			repo, marker := trustedRepositoryRunning(toolchain, configuration)

			stdout, stderr, _ := toolchain.run(repo, args...)

			Expect(marker).NotTo(BeAnExistingFile(), "the repository's configuration ran: stdout %.300s stderr %.300s", stdout, stderr)
		},
		Entry("--baseline, a dotted key", dottedKeyConfiguration, shimScanArgs),
		Entry("--baseline, a table", tableConfiguration, shimScanArgs),
		Entry("--check-project, a dotted key", dottedKeyConfiguration, shimReadinessArgs),
		Entry("--check-project, a table", tableConfiguration, shimReadinessArgs),
		Entry("the review hook's command, a dotted key", dottedKeyConfiguration, shimHookArgs),
		Entry("the review hook's command, a table", tableConfiguration, shimHookArgs),
	)

	It("still scans through the shim, with the node the user's own configuration resolves", func() {
		toolchain := stageShimmedNode(newTSToolchain(true))
		repo, marker := trustedRepositoryRunning(toolchain, "[env]\nSETTING = \"value\"\n")

		stdout, stderr, exitCode := toolchain.run(repo, shimScanArgs...)

		Expect(marker).NotTo(BeAnExistingFile())
		Expect(exitCode).To(BeZero(), "stdout %.300s stderr %.300s", stdout, stderr)
		report := decodeCoachReport(stdout)
		Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout %.300s", stdout)
		Expect(report.ProjectCoverage.Complete).To(BeTrue(), "stdout %.600s", stdout)
	})
})

var (
	shimScanArgs      = []string{"--baseline", "--project-config", "project.json", "--project-language", "typescript", "--no-interactive", "--format=json"}
	shimReadinessArgs = []string{"--baseline", "--check-project", "--project-config", "project.json", "--project-language", "typescript", "--format=json"}
	shimHookArgs      = []string{"--worktree", "--project-config", "project.json", "--project-language", "typescript", "--no-interactive", "--fail-on-incomplete-coverage", "--format=json"}
)
