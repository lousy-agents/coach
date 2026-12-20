package doctor_test

import (
	"encoding/json"
	"slices"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/types"
)

func builtinCriterion(id string) map[string]any {
	spec, err := doctor.BuiltinSpec()
	Expect(err).NotTo(HaveOccurred())
	index := slices.IndexFunc(spec.Criteria, func(c doctor.SpecCriterion) bool { return c.ID == id })
	Expect(index).NotTo(Equal(-1), id)
	var args map[string]any
	Expect(json.Unmarshal(spec.Criteria[index].CheckArgs, &args)).To(Succeed())
	return map[string]any{"args": args, "url": spec.Criteria[index].Source.URL}
}

func harnessIndicators(name string) []string {
	spec, err := doctor.BuiltinSpec()
	Expect(err).NotTo(HaveOccurred())
	index := slices.IndexFunc(spec.Harnesses, func(h doctor.SpecHarness) bool { return h.Name == name })
	Expect(index).NotTo(Equal(-1), name)
	return spec.Harnesses[index].PrimaryIndicators
}

var _ = Describe("the presence rules and harness indicators, checked against each vendor's documentation (DR-18)", func() {
	DescribeTable("a presence rule passes on every file its vendor documents as enough",
		func(id string, matchBasename bool, documented ...string) {
			args := builtinCriterion(id)["args"].(map[string]any)

			Expect(args["paths"]).To(ContainElements(toAny(documented)...))
			Expect(args["match_basename"] == true).To(Equal(matchBasename))
		},
		Entry("Claude Code: CLAUDE.md or CLAUDE.local.md at any depth, .claude/CLAUDE.md, .claude/rules, or AGENTS.md",
			"doctor/missing-claude-md", true, "CLAUDE.md", "CLAUDE.local.md", ".claude/CLAUDE.md", ".claude/rules/", "AGENTS.md"),
	)

	It("rates a missing Copilot repository-wide file medium, since most Copilot surfaces also read path-specific files and AGENTS.md", func() {
		spec, err := doctor.BuiltinSpec()
		Expect(err).NotTo(HaveOccurred())
		index := slices.IndexFunc(spec.Criteria, func(c doctor.SpecCriterion) bool {
			return c.ID == "doctor/missing-copilot-instructions"
		})
		Expect(index).NotTo(Equal(-1))

		Expect(spec.Criteria[index].Severity).To(Equal(doctor.SeverityMedium))
		Expect(*spec.Criteria[index].Blocking).To(BeFalse())
		Expect(spec.Criteria[index].Source.URL).To(Equal("https://docs.github.com/en/copilot/reference/custom-instructions-support"))
		Expect(spec.Criteria[index].Source.Checked).To(Equal("2026-10-12"), "the date of the stored copy that was read")
	})

	It("carries only presence rules that can fire, since Crush and Hermes need no project file and their indicators are their own files", func() {
		spec, err := doctor.BuiltinSpec()
		Expect(err).NotTo(HaveOccurred())

		Expect(criteriaUsing(spec, presenceMethod)).To(ConsistOf("doctor/missing-copilot-instructions",
			"doctor/missing-claude-md", "doctor/missing-agents-md"))
	})

	It("carries no presence rule whose harness is in use only through files the rule accepts", func() {
		spec, err := doctor.BuiltinSpec()
		Expect(err).NotTo(HaveOccurred())

		Expect(unreachablePresenceRules(*spec)).To(BeEmpty())
	})

	It("reports a presence rule that can never fire", func() {
		tree := embeddedSpecTree()
		editSpecFile(tree, "criteria.json", func(doc map[string]any) {
			rule := firstWhere(doc, "criteria", "id", "doctor/missing-agents-md")
			doc["criteria"] = append(doc["criteria"].([]any), map[string]any{
				"id": "doctor/missing-hermes-config", "rule_version": 1, "applies_to_harness": "hermes",
				"severity": "medium", "blocking": false, "description": "Hermes has no .hermes.md or HERMES.md.",
				"check_method": presenceMethod, "source": rule["source"],
				"check_args": map[string]any{"harness": "hermes", "paths": []any{".hermes.md", "HERMES.md"}},
			})
		})
		spec, err := doctor.LoadSpec(tree)
		Expect(err).NotTo(HaveOccurred())

		Expect(unreachablePresenceRules(spec)).To(ConsistOf("doctor/missing-hermes-config"))
	})

	DescribeTable("the can't-fire check follows which harness each file belongs to",
		func(harness string, indicators []any, unreachable types.GomegaMatcher) {
			tree := embeddedSpecTree()
			editSpecFile(tree, "harnesses.json", func(doc map[string]any) {
				firstWhere(doc, "harnesses", "name", harness)["primary_indicators"] = indicators
			})
			spec, err := doctor.LoadSpec(tree)
			Expect(err).NotTo(HaveOccurred())

			Expect(unreachablePresenceRules(spec)).To(unreachable)
		},
		Entry("a rule can never fire when every other indicator of its harness is one another harness also claims",
			"copilot", []any{".github/copilot-instructions.md", ".agents/skills/"},
			ContainElement("doctor/missing-copilot-instructions")),
		Entry("a nested instruction name the harness lists keeps its rule reachable", "codex",
			[]any{"AGENTS.override.md"}, Not(ContainElement("doctor/missing-agents-md"))),
	)

	It("names the rule's own harness in every presence rule's check_args", func() {
		spec, err := doctor.BuiltinSpec()
		Expect(err).NotTo(HaveOccurred())

		Expect(presenceHarnessMismatches(*spec)).To(BeEmpty())
	})

	DescribeTable("a harness indicator is a file or directory the vendor documents for that harness",
		func(harness string, present, absent []string) {
			indicators := harnessIndicators(harness)

			Expect(indicators).To(ContainElements(present))
			Expect(slices.DeleteFunc(slices.Clone(absent), func(a string) bool { return !slices.Contains(indicators, a) })).
				To(BeEmpty())
		},
		Entry("Copilot reads skills from .agents/skills", "copilot", []string{".agents/skills/"}, []string{}),
		Entry("Hermes loads SOUL.md only from its home folder, never the project", "hermes", []string{".hermes.md"},
			[]string{"SOUL.md"}),
		Entry("Crush's .crush/ is a data directory, not configuration", "crush", []string{"crushrc"}, []string{".crush/"}),
	)
})

func toAny(values []string) []any {
	out := make([]any, len(values))
	for i, v := range values {
		out[i] = v
	}
	return out
}
