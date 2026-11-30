package main_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// runDetectionPacks runs the command over hand-authored packs and no cached fixtures: its cache directory is empty.
func runDetectionPacks(coach string, packs ...string) generateOutcome {
	return runDetectionPacksWith(nil, coach, packs...)
}

func runDetectionPacksWith(env []string, coach string, packs ...string) generateOutcome {
	args := []string{"detection"}
	if coach != "" {
		args = append(args, "--coach", coach)
	}
	for _, pack := range packs {
		args = append(args, "--pack", pack)
	}
	cmd := exec.Command(coachEvalBinary, args...)
	cmd.Env = append(os.Environ(), "XDG_CACHE_HOME="+GinkgoT().TempDir())
	cmd.Env = append(cmd.Env, env...)
	return runGenerateCommand(cmd)
}

const (
	bypassRule = "architecture.layer_bypass"
	// packMissExpect is a known miss that names no rule of the contract.
	packMissExpect = `{"id":"global","name":"Global mutable state","source":"none","seed":"none","status":"not_covered",
 "expect":{"bad":"none","good":"none"}}`
	// noRuleMiss is a known miss that no rule of the contract claims.
	noRuleMiss = `{"id":"god","name":"God struct","source":"One type with many unrelated fields. Known miss: Coach has no rule for it","seed":"none","status":"not_covered",
 "expect":{"bad":"none","good":"none"}}`
	// bypassMiss is a known miss that names the rule it is a miss of.
	bypassMiss = `{"id":"bypass","name":"Bypass","source":"none","seed":"none","status":"not_covered","rule_id":"architecture.layer_bypass",
 "expect":{"bad":"none","good":"none"}}`
)

var _ = Describe("coach-eval detection: the hand-authored pack is a row source (#784)", func() {
	var pack string

	BeforeEach(func() { pack = GinkgoT().TempDir() })

	It("scores a covered fixture's expected findings as fire rows and its silent good variant as nothing-may-fire, labelled pack", func() {
		writeFixture(pack, "layer", layerExpect, variantFiles(reportOf(layerSignal), nil), variantFiles(reportOf(), nil))

		outcome := runDetectionPacks(detectionCoach(""), pack)

		Expect(outcome.exitCode).To(Equal(0), outcome.stderr)
		table := decodeDetection(outcome.stdout)
		Expect(table.Fixtures).To(HaveLen(1))
		Expect(table.Fixtures[0].ID).To(Equal("layer"))
		Expect(table.Fixtures[0].Source).To(Equal("pack"))
		Expect(table.Fixtures[0].Result).To(Equal("pass"))
		Expect(table.Fixtures[0].Variants).To(Equal(map[string]string{"bad": "pass", "good": "pass"}))
		rule := table.Rules[ruleOf(table, violationRule)]
		Expect(rule.Status).To(Equal("covered"))
		Expect(rule.Fire).To(Equal(1))
		Expect(rule.MustNotFire).To(Equal(1), "the good variant of a covered fixture says nothing may fire")
		Expect(rule.Source).To(Equal("pack"))
		Expect(rule.Result).To(Equal("pass"))
	})

	It("scores a good variant that lists a finding as a fire row and not as nothing-may-fire, since that variant is not silent", func() {
		bothListed := strings.Replace(layerExpect, `"good":"none"`, `"good":[{"rule_id":"`+violationRule+`","path":"`+violationPath+`","subject":"`+violationSubject+`"}]`, 1)
		writeFixture(pack, "layer", bothListed, variantFiles(reportOf(layerSignal), nil), variantFiles(reportOf(layerSignal), nil))

		outcome := runDetectionPacks(detectionCoach(""), pack)

		Expect(outcome.exitCode).To(Equal(0), outcome.stderr)
		rule := decodeDetection(outcome.stdout)
		row := rule.Rules[ruleOf(rule, violationRule)]
		Expect(row.Fire).To(Equal(2), "one expected finding in each variant")
		Expect(row.MustNotFire).To(Equal(0), "a variant that lists a finding is not one that says nothing may fire")
	})

	It("claims no base and mutated comparison for a pack row: it has no commits and no coach_base_fp", func() {
		writeFixture(pack, "layer", layerExpect, variantFiles(reportOf(layerSignal), nil), variantFiles(reportOf(), nil))

		table := decodeDetection(runDetectionPacks(detectionCoach(""), pack).stdout)

		Expect(table.Fixtures[0].BaseSHA).To(BeEmpty())
		Expect(table.Fixtures[0].MutatedSHA).To(BeEmpty())
		Expect(table.Fixtures[0].BaseFP).To(BeNil())
	})

	DescribeTable("exits 1 and names the fixture, the variant and the rule when a covered fixture's variant fails",
		func(bad, good map[string]string, variant string) {
			writeFixture(pack, "layer", layerExpect, bad, good)

			outcome := runDetectionPacks(detectionCoach(""), pack)

			Expect(outcome.exitCode).To(Equal(1), outcome.stderr)
			Expect(outcome.stderr).To(ContainSubstring("layer " + variant))
			Expect(outcome.stderr).To(ContainSubstring(violationRule))
			table := decodeDetection(outcome.stdout)
			Expect(table.Fixtures[0].Result).To(Equal("fail"))
			Expect(table.Rules[ruleOf(table, violationRule)].Result).To(Equal("fail"))
		},
		Entry("the bad variant is silent", variantFiles(reportOf(), nil), variantFiles(reportOf(), nil), "bad"),
		Entry("the good variant reports the rule", variantFiles(reportOf(layerSignal), nil), variantFiles(reportOf(layerSignal), nil), "good"),
	)

	It("attributes a known miss to the rule its fixture names, and does not fail the run for it", func() {
		writeFixture(pack, "layer", layerExpect, variantFiles(reportOf(layerSignal), nil), variantFiles(reportOf(), nil))
		writeFixture(pack, "bypass", bypassMiss, variantFiles(reportOf(), nil), variantFiles(reportOf(), nil))

		outcome := runDetectionPacks(detectionCoach(""), pack)

		Expect(outcome.exitCode).To(Equal(0), outcome.stderr)
		table := decodeDetection(outcome.stdout)
		rule := table.Rules[ruleOf(table, bypassRule)]
		Expect(rule.Status).To(Equal("known_miss"))
		Expect(rule.KnownMiss).To(Equal(1))
		Expect(rule.Result).To(Equal("miss"))
		Expect(rule.Source).To(Equal("pack"))
	})

	It("says so, without failing, when Coach starts to report on a known miss, as eval-antipatterns does", func() {
		writeFixture(pack, "bypass", bypassMiss, variantFiles(reportOf(bypassRule+"|main.go|x"), nil), variantFiles(reportOf(), nil))

		outcome := runDetectionPacks(detectionCoach(""), pack)

		Expect(outcome.exitCode).To(Equal(0), outcome.stderr)
		table := decodeDetection(outcome.stdout)
		Expect(table.Rules[ruleOf(table, bypassRule)].Result).To(Equal("now_covered"))
	})

	It("lists a known miss that names no rule among the fixtures and attributes it to no rule", func() {
		writeFixture(pack, "global", packMissExpect, variantFiles(reportOf(), nil), variantFiles(reportOf(), nil))
		writeFixture(pack, "layer", layerExpect, variantFiles(reportOf(layerSignal), nil), variantFiles(reportOf(), nil))

		table := decodeDetection(runDetectionPacks(detectionCoach(""), pack).stdout)

		Expect(table.Fixtures).To(HaveLen(2))
		Expect(table.Summary.RulesCovered).To(Equal(1))
		for _, rule := range table.Rules {
			Expect(rule.KnownMiss).To(BeZero(), rule.RuleID)
		}
	})

	It("reads more than one pack, and the default pack only when it is there", func() {
		other := GinkgoT().TempDir()
		writeFixture(pack, "layer", layerExpect, variantFiles(reportOf(layerSignal), nil), variantFiles(reportOf(), nil))
		writeFixture(other, "bypass", bypassMiss, variantFiles(reportOf(), nil), variantFiles(reportOf(), nil))

		table := decodeDetection(runDetectionPacks(detectionCoach(""), pack, other).stdout)

		Expect(table.Fixtures).To(HaveLen(2))
	})

	It("labels a rule that both a seeded fixture and a pack fixture name with both sources, and each fixture with its own", func() {
		fixtures := GinkgoT().TempDir()
		detectionFixture{key: "seeded", rows: []string{violationRow("fire")}, base: detectionTree(reportOf(), nil), mutated: detectionTree(reportOf(violationSignal()), nil)}.write(fixtures)
		writeFixture(pack, "layer", layerExpect, variantFiles(reportOf(layerSignal), nil), variantFiles(reportOf(), nil))

		outcome := runDetection(fixtures, detectionCoach(""), "--pack", pack)

		Expect(outcome.exitCode).To(Equal(0), outcome.stderr)
		table := decodeDetection(outcome.stdout)
		Expect(table.Rules[ruleOf(table, violationRule)].Source).To(Equal("pack, seeded"))
		for run := 0; run < 6; run++ {
			again := decodeDetection(runDetection(fixtures, detectionCoach(""), "--pack", pack).stdout)
			Expect(again.Rules[ruleOf(again, violationRule)].Source).To(Equal("pack, seeded"), "the sources are in one order whatever the map order, so that two pastes agree")
		}
		Expect(table.Rules[ruleOf(table, violationRule)].Fire).To(Equal(2))
		sources := map[string]string{}
		for _, fixture := range table.Fixtures {
			sources[fixture.ID] = fixture.Source
		}
		Expect(sources).To(Equal(map[string]string{"seeded": "seeded", "layer": "pack"}))
	})

	It("exits 2 with no fixture at all: no cached fixture and no pack", func() {
		outcome := runDetectionPacks(detectionCoach(""))

		Expect(outcome.exitCode).To(Equal(2), outcome.stderr)
		Expect(outcome.stderr).To(ContainSubstring("no fixture"))
	})

	It("exits 2 for a pack that is named and cannot be read", func() {
		outcome := runDetectionPacks(detectionCoach(""), filepath.Join(pack, "missing"))

		Expect(outcome.exitCode).To(Equal(2), outcome.stderr)
		Expect(outcome.stderr).To(ContainSubstring("missing"))
	})

	It("exits 3 when coach crashes on a pack variant, as it does on a seeded fixture", func() {
		writeFixture(pack, "layer", layerExpect, variantFiles(reportOf(layerSignal), nil), variantFiles(reportOf(), nil))

		outcome := runDetectionPacks(crashingCoach(), pack)

		Expect(outcome.exitCode).To(Equal(3), outcome.stderr)
		Expect(outcome.stderr).To(ContainSubstring("layer"))
	})

	It("exits 1 for a covered variant whose scan was incomplete, which proves nothing", func() {
		writeFixture(pack, "layer", layerExpect, variantFiles(reportOf(layerSignal), nil), incompleteVariant(reportOf()))

		outcome := runDetectionPacks(detectionCoach(""), pack)

		Expect(outcome.exitCode).To(Equal(1), outcome.stderr)
		Expect(outcome.stderr).To(ContainSubstring("incomplete"))
	})

	It("is refused with exit 2 when a TypeScript pack fixture has no pinned compiler", func() {
		writeFixture(pack, "collect", typeScriptExpect("typescript"), typeScriptVariant(typeScriptReport, nil), typeScriptVariant(reportOf(), nil))

		outcome := runDetectionPacksWith([]string{"EVAL_TSC=/nonexistent/node_modules/.bin/tsc"}, detectionCoach(""), pack)

		Expect(outcome.exitCode).To(Equal(2), outcome.stderr)
		Expect(outcome.stderr).To(ContainSubstring("EVAL_TSC"))
		Expect(outcome.stderr).To(ContainSubstring("collect"))
	})

	Describe("an anti-pattern that no rule claims", func() {
		It("is listed in a section of its own with its reason, and is in no rule's count", func() {
			writeFixture(pack, "god", noRuleMiss, variantFiles(reportOf(), nil), variantFiles(reportOf(), nil))
			writeFixture(pack, "layer", layerExpect, variantFiles(reportOf(layerSignal), nil), variantFiles(reportOf(), nil))

			table := decodeDetection(runDetectionPacks(detectionCoach(""), pack).stdout)

			Expect(table.WithoutRule).To(HaveLen(1))
			Expect(table.WithoutRule[0].ID).To(Equal("god"))
			Expect(table.WithoutRule[0].Reason).To(ContainSubstring("Known miss: Coach has no rule for it"))
			for _, rule := range table.Rules {
				Expect(rule.KnownMiss).To(BeZero(), rule.RuleID+": a miss that no rule claims is in no rule's count")
			}
		})

		It("is not listed when its fixture names a rule, which counts it as a documented miss on that rule's row", func() {
			writeFixture(pack, "bypass", bypassMiss, variantFiles(reportOf(), nil), variantFiles(reportOf(), nil))

			table := decodeDetection(runDetectionPacks(detectionCoach(""), pack).stdout)

			Expect(table.WithoutRule).To(BeEmpty())
			Expect(table.Rules[ruleOf(table, bypassRule)].KnownMiss).To(Equal(1))
		})

		It("is never a covered fixture: a covered fixture is judged by its rules, and is listed nowhere else", func() {
			writeFixture(pack, "layer", layerExpect, variantFiles(reportOf(layerSignal), nil), variantFiles(reportOf(), nil))

			Expect(decodeDetection(runDetectionPacks(detectionCoach(""), pack).stdout).WithoutRule).To(BeEmpty())
		})

		It("has a section of its own in the markdown table, with the fixture and its reason, or says there is none", func() {
			writeFixture(pack, "god", noRuleMiss, variantFiles(reportOf(), nil), variantFiles(reportOf(), nil))
			other := GinkgoT().TempDir()
			writeFixture(other, "layer", layerExpect, variantFiles(reportOf(layerSignal), nil), variantFiles(reportOf(), nil))

			with := runDetectionPacksFormat(detectionCoach(""), pack).stdout
			without := runDetectionPacksFormat(detectionCoach(""), other).stdout

			Expect(with).To(ContainSubstring("\nanti-patterns with no rule:\n\n| fixture | reason |\n| --- | --- |\n| `god` | One type with many unrelated fields. Known miss: Coach has no rule for it |\n"))
			Expect(without).To(HaveSuffix("\nanti-patterns with no rule: none\n"))
		})
	})

	Describe("the rule_id of a known miss", func() {
		DescribeTable("is refused with exit 2, by detection and by antipatterns, when it is not usable",
			func(expect string, cause string) {
				writeFixture(pack, "bypass", expect, variantFiles(reportOf(), nil), variantFiles(reportOf(), nil))

				for _, outcome := range []generateOutcome{runDetectionPacks(detectionCoach(""), pack), runAntipatterns(pack, cannedCoach())} {
					Expect(outcome.exitCode).To(Equal(2), outcome.stderr)
					Expect(outcome.stderr).To(ContainSubstring("bypass"))
					Expect(outcome.stderr).To(ContainSubstring(cause))
				}
			},
			Entry("a rule that is none of the twelve", strings.Replace(bypassMiss, "architecture.layer_bypass", "made.up_rule", 1), "made.up_rule"),
			Entry("a covered fixture, which is not a known miss", strings.Replace(bypassMiss, `"not_covered"`, `"covered"`, 1), "rule_id"),
		)

		It("is accepted by antipatterns, which scans the fixture as before", func() {
			writeFixture(pack, "bypass", bypassMiss, variantFiles(reportOf(), nil), variantFiles(reportOf(), nil))

			Expect(runAntipatterns(pack, cannedCoach()).exitCode).To(Equal(0))
		})
	})

	Describe("the markdown table of a pack", func() {
		It("has a source column and a legend that says a pack row claims no base and mutated comparison and no coach_base_fp", func() {
			writeFixture(pack, "layer", layerExpect, variantFiles(reportOf(layerSignal), nil), variantFiles(reportOf(), nil))

			markdown := runDetectionPacksFormat(detectionCoach(""), pack)

			Expect(markdown.exitCode).To(Equal(0), markdown.stderr)
			Expect(markdown.stdout).To(ContainSubstring("| rule | status | source | fire | must_not_fire | known_miss | contested | result | reason |"))
			Expect(markdown.stdout).To(ContainSubstring("source `pack`: one variant scanned as a whole tree; it claims no base and mutated comparison and no coach_base_fp."))
			Expect(markdown.stdout).To(ContainSubstring("| `architecture.layer_violation` | covered | pack | 1 | 1 | 0 | 0 | pass | - |"))
		})
	})
})

func runDetectionPacksFormat(coach string, packs ...string) generateOutcome {
	args := []string{"detection", "--coach", coach, "--format", "markdown"}
	for _, pack := range packs {
		args = append(args, "--pack", pack)
	}
	cmd := exec.Command(coachEvalBinary, args...)
	cmd.Env = append(os.Environ(), "XDG_CACHE_HOME="+GinkgoT().TempDir())
	return runGenerateCommand(cmd)
}

// The committed pack, scanned by the coach built from this checkout, as `mise run eval-detection` reads it.
var _ = Describe("coach-eval detection: the committed hand-authored pack, with the coach built from this checkout (#784)", func() {
	It("passes, and covers each rule that has a hand-authored fixture, with a known miss attributed to the rule it names", func() {
		pack := filepath.Join(repositoryRoot(), "eval", "fixtures", "antipatterns")
		cmd := exec.Command(coachEvalBinary, "detection", "--coach", antipatternCoach(), "--pack", pack, "--repo", repositoryRoot())
		cmd.Env = append(os.Environ(), "XDG_CACHE_HOME="+GinkgoT().TempDir())

		outcome := runGenerateCommand(cmd)

		Expect(outcome.exitCode).To(Equal(0), outcome.stderr)
		table := decodeDetection(outcome.stdout)
		for _, rule := range []string{
			"state.hidden_input_mutation", "security.toctou_check_then_act", "complexity.max_nesting_depth", "complexity.branch_density",
			"complexity.cognitive_complexity", "architecture.layer_violation", "architecture.layer_bypass",
		} {
			covered := table.Rules[ruleOf(table, rule)]
			Expect(covered.Status).To(Equal("covered"), rule)
			Expect(covered.Result).To(Equal("pass"), rule)
			Expect(covered.Source).To(ContainSubstring("pack"), rule)
		}
		Expect(table.Rules[ruleOf(table, "architecture.layer_bypass")].KnownMiss).To(BeNumerically(">=", 1), "bypass-without-required-layer names layer_bypass")
	})
})
