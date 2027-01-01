package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const initShopText = `coach codesignal --init: status proposed (commit REVISION, Go)
Nothing was written and nothing is in effect.

A policy is a file that lists your layers (named groups of directories) and the imports
between them that are not allowed.

Always on: 8 file checks. They need no policy.

Proposed: 6 import rules. Each records a direction your imports already follow.
All 6 are imports the Go compiler already rejects today, so adopting them adds no check
until the current imports change.
  internal/store must not import:
    cmd                 cmd -> internal/httpapi -> internal/usecases -> internal/store. Weak: one import.
    internal/httpapi    internal/httpapi -> internal/usecases -> internal/store. Weak: one import.
    internal/usecases   internal/usecases -> internal/store. Weak: one import.
  internal/usecases must not import:
    cmd                 cmd -> internal/httpapi -> internal/usecases. Weak: one import.
    internal/httpapi    internal/httpapi -> internal/usecases. Weak: one import.
  internal/httpapi must not import:
    cmd                 cmd -> internal/httpapi. Weak: one import.

Off: required layer (a layer that every route handler must pass through to reach the database).
  Why: imports do not show which layer every handler must pass through.
  Until it is set, a handler that calls the database directly is not reported.
  Turn on: add "required_layer": "<name>" to the policy file. Names: cmd, internal-httpapi, internal-store, internal-usecases.

Rule breaks at this commit: 0. That is expected, because the rules copy today's imports.
They can forbid an import you want, or miss one you do not want.

Next: a person decides whether to adopt these rules. If you are an agent, show this list and stop.
To adopt (the rules take effect as soon as the file exists):
  coach codesignal --init --output .lousy-agents/coach.json
  git add .lousy-agents/coach.json && git commit -m "Add Coach policy"
`

type initFullReport struct {
	FileRules []string `json:"file_rules"`
	Rules     []struct {
		ID               string   `json:"id"`
		State            string   `json:"state"`
		From             string   `json:"from"`
		To               string   `json:"to"`
		Chain            []string `json:"chain"`
		Weak             *bool    `json:"weak"`
		CompilerEnforced *bool    `json:"compiler_enforced"`
		Reason           string   `json:"reason"`
		TurnOn           string   `json:"turn_on"`
	} `json:"rules"`
	Unproposed *struct {
		Cycle     struct{ Count int } `json:"cycle"`
		Unrelated struct {
			Count  int         `json:"count"`
			Sample [][2]string `json:"sample"`
		} `json:"unrelated"`
	} `json:"unproposed"`
	Findings []struct {
		RuleID string `json:"rule_id"`
		Path   string `json:"path"`
		From   string `json:"from"`
		To     string `json:"to"`
	} `json:"findings"`
	Verification *struct {
		Complete bool     `json:"complete"`
		Causes   []string `json:"causes"`
	} `json:"verification"`
}

func initFullJSON(repo string) initFullReport {
	stdout, stderr, exitCode := runCoachInit(repo, "--format", "json")
	ExpectWithOffset(1, exitCode).To(Equal(0), "stderr: %s", stderr)
	var report initFullReport
	ExpectWithOffset(1, json.Unmarshal(stdout, &report)).To(Succeed(), "stdout: %s", stdout)
	return report
}

func initText(repo string) string {
	stdout, stderr, exitCode := runCoachInit(repo)
	ExpectWithOffset(1, exitCode).To(Equal(0), "stderr: %s", stderr)
	return string(stdout)
}

// documentedGoFileRules is the file rules the CLI contract lists, without the TypeScript-only ones.
func documentedGoFileRules() []string {
	contract, err := os.ReadFile(filepath.Join("..", "..", "docs", "cli-codesignal.md"))
	Expect(err).NotTo(HaveOccurred())
	_, table, found := strings.Cut(string(contract), "File-local (no project policy selected):")
	Expect(found).To(BeTrue())
	table, _, found = strings.Cut(table, "For TypeScript,")
	Expect(found).To(BeTrue())
	var rules []string
	for line := range strings.Lines(table) {
		id, source, ok := strings.Cut(strings.TrimPrefix(line, "| `"), "` | ")
		if ok && id != "rule_id" && !strings.HasPrefix(source, "TypeScript/TSX") && !strings.HasPrefix(source, "TS/TSX") {
			rules = append(rules, id)
		}
	}
	return rules
}

const initUsecasesSource = "package usecases\n\nimport \"example.com/shop/internal/store\"\n\nfunc Orders() { store.Orders() }\n"

var _ = Describe("the report of coach codesignal --init", func() {
	It("AC-1.5, AC-1.7, AC-1.10, AC-2.7: prints the chains, every rule and who decides", func() {
		repo := newShopRepo()

		text := initText(repo)

		revision := initFullRevision(repo)
		Expect(text).To(Equal(strings.Replace(initShopText, "REVISION", revision[:7], 1)))
	})

	It("AC-1.5, AC-1.7, AC-1.10: gives the same in JSON, listing each rule ID", func() {
		report := initFullJSON(newShopRepo())

		Expect(report.FileRules).To(ConsistOf(documentedGoFileRules()))
		Expect(report.FileRules).To(HaveLen(8))
		Expect(report.Rules).To(HaveLen(7))
		storeHTTP := report.Rules[5]
		for _, rule := range report.Rules[:6] {
			Expect(rule.ID).To(Equal("architecture.layer_violation"))
			Expect(rule.State).To(Equal("proposed"))
			Expect(rule.Weak).To(HaveValue(BeTrue()))
			Expect(rule.CompilerEnforced).To(HaveValue(BeTrue()))
			if rule.From == "internal-store" && rule.To == "internal-httpapi" {
				storeHTTP = rule
			}
		}
		Expect(storeHTTP.Chain).To(Equal([]string{"internal/httpapi", "internal/usecases", "internal/store"}))
		bypass := report.Rules[6]
		Expect(bypass.ID).To(Equal("architecture.layer_bypass"))
		Expect(bypass.State).To(Equal("off"))
		Expect(bypass.Reason).NotTo(BeEmpty())
		Expect(bypass.TurnOn).To(ContainSubstring("required_layer"))
		Expect(report.Unproposed.Cycle.Count).To(BeZero())
		Expect(report.Unproposed.Unrelated.Count).To(BeZero())
		Expect(report.Findings).NotTo(BeNil())
		Expect(report.Findings).To(BeEmpty())
		Expect(report.Verification.Complete).To(BeTrue())
		Expect(report.Verification.Causes).NotTo(BeNil())
		Expect(report.Verification.Causes).To(BeEmpty())
	})

	DescribeTable("AC-1.10: marks a rule only when the compiler rejects every import it forbids",
		func(extra map[string]string, from, to string, enforced bool) {
			repo := newShopRepo()
			for name, contents := range extra {
				commitFile(repo, name, contents)
			}

			for _, rule := range initFullJSON(repo).Rules {
				if rule.From == from && rule.To == to {
					Expect(rule.CompilerEnforced).To(HaveValue(Equal(enforced)))
					return
				}
			}
			Fail("no rule from " + from + " to " + to)
		},
		Entry("a second package of the forbidding layer that nothing imports",
			map[string]string{"internal/store/cache/cache.go": "package cache\n"},
			"internal-store", "internal-usecases", false),
		Entry("a forbidden layer of main packages only",
			map[string]string{"internal/store/cache/cache.go": "package cache\n"},
			"internal-store", "cmd", true),
		Entry("a main file that no build includes beside an importable package",
			map[string]string{
				"internal/usecases/sub/sub.go": "package sub\n",
				"internal/usecases/sub/gen.go": "//go:build ignore\n\npackage main\n\nfunc main() {}\n",
			},
			"internal-store", "internal-usecases", false),
		Entry("an import that only a build tag compiles",
			map[string]string{"internal/usecases/orders.go": "//go:build integration\n\n" + initUsecasesSource},
			"internal-store", "internal-usecases", false),
		Entry("an import that only one operating system compiles",
			map[string]string{
				"internal/usecases/orders.go":         "package usecases\n\nfunc Orders() {}\n",
				"internal/usecases/orders_windows.go": "package usecases\n\nimport _ \"example.com/shop/internal/store\"\n",
			},
			"internal-store", "internal-usecases", false),
		Entry("an import that only cgo builds compile",
			map[string]string{"internal/usecases/orders.go": "package usecases\n\nimport \"C\"\n\nimport _ \"example.com/shop/internal/store\"\n"},
			"internal-store", "internal-usecases", false),
	)

	It("AC-1.4: names the pairs that get no rule", func() {
		repo := newShopRepo()
		commitFile(repo, "internal/clock/clock.go", "package clock\n")

		report := initFullJSON(repo)

		Expect(report.Unproposed.Unrelated.Count).To(Equal(4))
		Expect(report.Unproposed.Unrelated.Sample).To(ContainElement([2]string{"cmd", "internal/clock"}))
		Expect(initText(repo)).To(ContainSubstring("No rule for 4 pairs with no direct dependency found between them: cmd and internal/clock, "))
	})

	It("AC-1.8: prints the same bytes for the same commit", func() {
		repo := newShopRepo()

		for _, format := range []string{"text", "json"} {
			first, _, _ := runCoachInit(repo, "--format", format)
			second, _, _ := runCoachInit(repo, "--format", format)
			Expect(string(first)).To(ContainSubstring("internal/usecases"), "the chains must be in the output compared")
			Expect(second).To(Equal(first))
		}
	})

	// A file the proposal's own analysis cannot read is one the derivation cannot read either, so nothing is proposed.
	When("the analysis of the proposal would be incomplete", func() {
		It("AC-3.3: names the cause and does not report zero rule breaks", func() {
			repo := newShopRepo()
			commitFile(repo, "internal/store/broken.go", "package store\n\nfunc {\n")

			text := initText(repo)

			Expect(text).To(ContainSubstring("internal/store/broken.go"))
			Expect(text).NotTo(ContainSubstring("Proposed: "))
			Expect(text).NotTo(ContainSubstring("Rule breaks at this commit"))
		})
	})

	When("a directory left out of derivation imports upward", func() {
		It("AC-3.4: prints the finding and says the rule it breaks is not adopted", func() {
			repo := newShopRepo()
			commitFile(repo, "internal/store/testutil/server.go", "package testutil\n\nimport _ \"example.com/shop/internal/httpapi\"\n")

			report := initFullJSON(repo)
			text := initText(repo)

			Expect(report.Findings).To(HaveLen(1))
			Expect(report.Findings[0].RuleID).To(Equal("architecture.layer_violation"))
			Expect(report.Findings[0].Path).To(Equal("internal/store/testutil/server.go"))
			Expect(report.Findings[0].From).To(Equal("internal-store"))
			Expect(report.Findings[0].To).To(Equal("internal-httpapi"))
			Expect(text).To(ContainSubstring("Rule breaks at this commit: 1."))
			Expect(text).To(ContainSubstring("internal/store/testutil/server.go"))
			Expect(text).To(ContainSubstring("The rule it breaks is proposed and not adopted."))
		})
	})

	It("says nothing was checked where nothing was proposed", func() {
		report := initFullJSON(newSinglePackageRepo())

		Expect(report.Verification).To(BeNil())
		Expect(report.Findings).NotTo(BeNil())
		Expect(report.Findings).To(BeEmpty())
		Expect(report.FileRules).To(HaveLen(8))
		Expect(report.Rules).To(HaveLen(2))
	})
})
