package main

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// initContract is the section of the CLI contract about --init.
func initContract() string {
	contract, err := os.ReadFile(filepath.Join("..", "..", "docs", "cli-codesignal.md"))
	Expect(err).NotTo(HaveOccurred())
	_, section, found := strings.Cut(string(contract), "### Propose a policy (`--init`)")
	Expect(found).To(BeTrue())
	section, _, found = strings.Cut(section, "\n### Write a policy")
	Expect(found).To(BeTrue())
	return section
}

// jsonFields adds the name of every field at any depth of value.
func jsonFields(value any, into map[string]bool) {
	switch typed := value.(type) {
	case map[string]any:
		for name, child := range typed {
			into[name] = true
			jsonFields(child, into)
		}
	case []any:
		for _, child := range typed {
			jsonFields(child, into)
		}
	}
}

var _ = Describe("the CLI contract of coach codesignal --init", func() {
	It("AC-4.2: states each status with its exit code and next action", func() {
		section := initContract()

		for _, row := range []string{
			"| `proposed` | `0` | `review_and_adopt` | `null` | `true` |",
			"| `proposed`, with `--output` | `0` | `commit` | `null` | `true` |",
			"| `no_rules` | `0` | `scan` | `coach codesignal --baseline` | `false` |",
			"| `no_rules`, part of the code unread | `0` | `fix_and_rerun` | `coach codesignal --init` | `false` |",
			"| `needs_prerequisite` | `0` | `add_tsconfig`, `install_node`, `add_compiler` or `fetch_compiler` | `null` | `true` |",
			"| `already_configured` | `0` | `scan` | the scan that reads the policy | `false` |",
			"| `already_configured`, the file missing from disk | `0` | `restore_policy` | `git restore` of the file | `false` |",
		} {
			Expect(section).To(ContainSubstring(row))
		}
	})

	It("AC-4.2: states the exit codes of a run that reports no status", func() {
		section := initContract()

		Expect(section).To(ContainSubstring("| `1` |"))
		Expect(section).To(ContainSubstring("| `2` |"))
	})

	It("AC-4.2: names every field of the JSON report", func() {
		repo := newShopRepo()
		commitFile(repo, "internal/store/testutil/server.go", "package testutil\n\nimport _ \"example.com/shop/internal/httpapi\"\n")
		stdout, stderr, exitCode := runCoachInit(repo, "--format", "json")
		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		var report map[string]any
		Expect(json.Unmarshal(stdout, &report)).To(Succeed())
		// The proposed policy is a policy file, which the contract describes on its own.
		delete(report, "policy")
		fields := map[string]bool{"policy": true}
		jsonFields(report, fields)
		section := initContract()

		for _, name := range slices.Sorted(maps.Keys(fields)) {
			Expect(section).To(ContainSubstring("`" + name + "`"))
		}
	})
})

var _ = Describe("the CLI contract of the --init report where it says less than it seems", func() {
	It("AC-4.2: says an existing policy is not checked, so empty lists say nothing about it", func() {
		section := initContract()

		Expect(section).To(ContainSubstring("`rules` is empty for `already_configured`."))
		Expect(section).To(ContainSubstring("`findings` is empty unless `status` is `proposed`, so an empty list says nothing about an existing policy."))
	})

	It("AC-4.2: says which output paths and repositories exit 2", func() {
		section := initContract()

		Expect(section).To(ContainSubstring("under a missing directory when there is a file to write (`--init` creates `.lousy-agents`)"))
		Expect(section).NotTo(ContainSubstring("a TypeScript request"))
	})

	It("AC-3.1, AC-3.5: says how the language is chosen and what a first TypeScript proposal downloads", func() {
		section := initContract()

		Expect(section).To(ContainSubstring("the language with more source files, Go on a tie"))
		Expect(section).To(ContainSubstring("downloads it with npm"))
	})

	It("AC-3.1: says where a needs_prerequisite report puts the step", func() {
		Expect(initContract()).To(ContainSubstring("the step is the `turn_on` of the `architecture.layer_violation` entry"))
	})

	It("AC-4.2: says the file written can differ from policy_path", func() {
		Expect(initContract()).To(ContainSubstring("`written` is the file this run created, else `null`, and can differ from `policy_path`."))
	})
})

var _ = Describe("the README section that adds a policy", func() {
	It("AC-4.1: gives --init and defines policy, layer and required layer where each is first used", func() {
		readme, err := os.ReadFile(filepath.Join("..", "..", "README.md"))
		Expect(err).NotTo(HaveOccurred())
		_, section, found := strings.Cut(string(readme), "## Check your layers\n")
		Expect(found).To(BeTrue())
		section, _, found = strings.Cut(section, "\n## ")
		Expect(found).To(BeTrue())

		Expect(section).To(ContainSubstring("coach codesignal --init"))
		for term, definition := range map[string]string{
			"policy":         "A *policy* is a file that lists your *layers* and the imports between them that are not allowed.",
			"layer":          "A *layer* is a named group of directories.",
			"required layer": "a *required layer*, the layer every route handler must call through to reach the database",
		} {
			Expect(section).To(ContainSubstring(definition), term)
		}
		Expect(strings.Index(section, "A *policy* is a file")).To(BeNumerically("<", strings.Index(section, "```")))
		Expect(strings.Index(section, "required")).To(Equal(strings.Index(section, "required layer*")))
		Expect(section).NotTo(ContainSubstring("not proposed yet"))
		Expect(section).To(ContainSubstring("the first proposal for a TypeScript project downloads"))
	})
})

var _ = Describe("what the CLI contract says about --init outside its own section", func() {
	It("AC-4.2: gives --init for Go and TypeScript wherever the contract introduces it", func() {
		contract, err := os.ReadFile(filepath.Join("..", "..", "docs", "cli-codesignal.md"))
		Expect(err).NotTo(HaveOccurred())

		Expect(string(contract)).To(ContainSubstring("| `--init` | | Propose a policy for a Go or TypeScript repository from its committed imports."))
		Expect(string(contract)).To(ContainSubstring("so a coding agent starts from `--init` (TypeScript: after v0.19.0). This example is a Go service"))
		Expect(string(contract)).NotTo(ContainSubstring("for TypeScript writes the file by hand"))
	})

	It("AC-4.2: says that v0.19.0 does not propose for TypeScript, here and in the README", func() {
		readme, err := os.ReadFile(filepath.Join("..", "..", "README.md"))
		Expect(err).NotTo(HaveOccurred())

		Expect(initContract()).To(ContainSubstring("A TypeScript proposal needs a Coach version after v0.19.0."))
		Expect(string(readme)).To(ContainSubstring("A TypeScript proposal needs a Coach version after v0.19.0."))
	})
})

var _ = Describe("what the CLI contract says about the versions that propose for TypeScript", func() {
	It("AC-4.2: qualifies the flags table and the mixed-repository paragraph", func() {
		contract, err := os.ReadFile(filepath.Join("..", "..", "docs", "cli-codesignal.md"))
		Expect(err).NotTo(HaveOccurred())

		Expect(string(contract)).To(ContainSubstring("[Propose a policy](#propose-a-policy---init). TypeScript: after v0.19.0. |"))
		Expect(initContract()).To(ContainSubstring("Mixed-language choices and listings also need a Coach version after v0.19.0."))
	})
})
