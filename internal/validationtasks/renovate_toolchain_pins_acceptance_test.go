package validationtasks

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type renovateToolchainRule struct {
	MatchManagers          []string `json:"matchManagers"`
	MatchPackageNames      []string `json:"matchPackageNames"`
	MatchFileNames         []string `json:"matchFileNames"`
	AllowedVersions        string   `json:"allowedVersions"`
	MinimumReleaseAge      string   `json:"minimumReleaseAge"`
	AdditionalBranchPrefix string   `json:"additionalBranchPrefix"`
}

type renovateToolchainConfig struct {
	CustomManagers []struct {
		CustomType          string   `json:"customType"`
		ManagerFilePatterns []string `json:"managerFilePatterns"`
		MatchStrings        []string `json:"matchStrings"`
		DepNameTemplate     string   `json:"depNameTemplate"`
	} `json:"customManagers"`
	PackageRules []renovateToolchainRule `json:"packageRules"`
}

const (
	ciWorkflowPath = ".github/workflows/ci.yml"
	miseTomlPath   = "mise.toml"
)

func readRepoFile(path string) string {
	data, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(path)))
	Expect(err).NotTo(HaveOccurred())
	return string(data)
}

func readRenovateToolchainConfig() renovateToolchainConfig {
	var config renovateToolchainConfig
	Expect(json.Unmarshal([]byte(readRepoFile("renovate.json")), &config)).To(Succeed())
	return config
}

var exactVersion = regexp.MustCompile(`^v?\d+\.\d+\.\d+$`)

var _ = Describe("The pinned toolchain and Renovate's updates to it", func() {
	DescribeTable("mise.toml pins each tool to one exact release, which a Renovate custom manager extracts once and three days of release age gate",
		func(tool, depName string) {
			config := readRenovateToolchainConfig()
			miseToml := readRepoFile(miseTomlPath)
			pin := miseToolPin(miseToml, tool)

			Expect(pin).To(MatchRegexp(exactVersion.String()), "a range would let a laptop, CI and a cloud session install different builds")
			Expect(extractedVersions(config, miseTomlPath, miseToml)[depName]).To(Equal([]string{pin}))
			Expect(ruleValues(rulesApplying(config, depName, miseTomlPath), func(r renovateToolchainRule) string { return r.MinimumReleaseAge })).To(Equal([]string{"3 days"}),
				"a bad or hijacked release is not proposed the day it appears")
		},
		Entry("go", "go", "golang/go"),
		Entry("node", "node", "nodejs/node"),
		Entry("pnpm", "pnpm", "pnpm"),
		Entry("bun", "bun", "bun"),
		Entry("govulncheck", `"go:golang.org/x/vuln/cmd/govulncheck"`, "golang.org/x/vuln"),
	)

	DescribeTable("keeps pnpm and bun inside the major that coach's package-manager support matrix accepts",
		func(tool, allowed string, capMajor int) {
			config := readRenovateToolchainConfig()
			pin := miseToolPin(readRepoFile(miseTomlPath), tool)

			Expect(ruleValues(rulesApplying(config, tool, miseTomlPath), func(r renovateToolchainRule) string { return r.AllowedVersions })).To(Equal([]string{allowed}),
				"internal/codesignalcli/pkgmanager/version_support.go supports only this major; widening it is a code change that moves this limit too")
			Expect(majorOf(pin)).To(BeNumerically("<", capMajor), "the pin itself shall sit inside the limit")
		},
		Entry("pnpm 10", "pnpm", "<11", 11),
		Entry("bun 1", "bun", "<2", 2),
	)

	When("the Node 26 CI leg pins its own Node", func() {
		It("is extracted once and updated on its own branch, held to Node 26, so its patches neither wait for nor carry mise.toml's held Node major", func() {
			config := readRenovateToolchainConfig()
			ci := readRepoFile(ciWorkflowPath)
			written := regexp.MustCompile(`node = "([^"]+)"`).FindStringSubmatch(jobBody(ci, "ts-project-backend-node26"))
			Expect(written).NotTo(BeNil())

			Expect(extractedVersions(config, ciWorkflowPath, ci)["nodejs/node"]).To(Equal([]string{written[1]}))
			ciRules := rulesApplying(config, "nodejs/node", ciWorkflowPath)
			Expect(ruleValues(ciRules, func(r renovateToolchainRule) string { return r.AdditionalBranchPrefix })).To(HaveLen(1),
				"without its own branch prefix the CI pin shares mise.toml's nodejs/node branch, and approving one lands the other")
			Expect(ruleValues(ciRules, func(r renovateToolchainRule) string { return r.AllowedVersions })).To(Equal([]string{fmt.Sprintf("<%d", majorOf(written[1])+1)}),
				"the job asserts this major, so Renovate shall not propose another")
			Expect(ruleValues(rulesApplying(config, "nodejs/node", miseTomlPath), func(r renovateToolchainRule) string { return r.AdditionalBranchPrefix })).To(BeEmpty(),
				"the CI leg's rule shall not reach mise.toml's Node pin")
			Expect(ruleValues(ciRules, func(r renovateToolchainRule) string { return r.MinimumReleaseAge })).To(Equal([]string{"3 days"}))
		})
	})
})
