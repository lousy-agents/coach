package main_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("coach-eval detection: per-rule H3 from cached fixtures (#784)", func() {
	var (
		fixtures string
		log      string
	)

	BeforeEach(func() {
		fixtures = GinkgoT().TempDir()
		log = filepath.Join(GinkgoT().TempDir(), "coach.log")
	})

	writeLayerFixture := func(baseReport, mutatedReport string, rows ...string) {
		detectionFixture{key: "layer", rows: rows, base: detectionTree(baseReport, nil), mutated: detectionTree(mutatedReport, nil)}.write(fixtures)
	}

	It("passes a fixture whose mutated tree reports exactly its declared row and whose base is clean, and prints the table", func() {
		writeLayerFixture(reportOf(), reportOf(violationSignal()), violationRow("fire"))

		outcome := runDetection(fixtures, detectionCoach(""))

		Expect(outcome.exitCode).To(Equal(0), outcome.stderr)
		table := decodeDetection(outcome.stdout)
		Expect(table.Fixtures).To(HaveLen(1))
		Expect(table.Fixtures[0].ID).To(Equal("layer"))
		Expect(table.Fixtures[0].Result).To(Equal("pass"))
		Expect(table.Summary.Pass).To(Equal(1))
		rule := table.Rules[ruleOf(table, violationRule)]
		Expect(rule.Status).To(Equal("covered"))
		Expect(rule.Fire).To(Equal(1))
		Expect(rule.Result).To(Equal("pass"))
	})

	DescribeTable("exits 1 and names the fixture, the rule and the cause when the mutated tree does not match its declared rows",
		func(report string, rows []string, cause string) {
			writeLayerFixture(reportOf(), report, rows...)

			outcome := runDetection(fixtures, detectionCoach(""))

			Expect(outcome.exitCode).To(Equal(1), outcome.stderr)
			Expect(outcome.stderr).To(ContainSubstring("layer"))
			Expect(outcome.stderr).To(ContainSubstring(cause))
			Expect(decodeDetection(outcome.stdout).Summary.Fail).To(Equal(1))
		},
		Entry("a declared fire row is missing", reportOf(), []string{violationRow("fire")}, "missing "+violationRule),
		Entry("a finding fires outside the declared set", reportOf(violationSignal(), branchSignal()), []string{violationRow("fire")}, "unexpected "+branchRule),
		Entry("a must_not_fire row fires", reportOf(violationSignal()), []string{violationRow("must_not_fire")}, "must_not_fire"),
		Entry("a known_miss row fires, which says to promote the row", reportOf(violationSignal()), []string{violationRow("known_miss")}, "promote the row"),
		Entry("a fire row reports its place with another subject", reportOf(violationRule+"|"+violationPath+"|architecture.layer_violation:internal/domain->internal/other"), []string{violationRow("fire")}, "missing "+violationRule),
	)

	It("reports a known_miss that stays silent as a miss, and does not fail the run for it", func() {
		writeLayerFixture(reportOf(), reportOf(), violationRow("known_miss"))

		outcome := runDetection(fixtures, detectionCoach(""))

		Expect(outcome.exitCode).To(Equal(0), outcome.stderr)
		table := decodeDetection(outcome.stdout)
		Expect(table.Rules[ruleOf(table, violationRule)].KnownMiss).To(Equal(1))
		Expect(table.Rules[ruleOf(table, violationRule)].Result).To(Equal("miss"))
	})

	It("carries no assertion for a contested row: a finding at its place is not an unexpected one", func() {
		writeLayerFixture(reportOf(), reportOf(violationSignal()), violationRow("contested"))

		outcome := runDetection(fixtures, detectionCoach(""))

		Expect(outcome.exitCode).To(Equal(0), outcome.stderr)
		Expect(decodeDetection(outcome.stdout).Rules[ruleOf(decodeDetection(outcome.stdout), violationRule)].Contested).To(Equal(1))
	})

	It("records what coach reports on the base tree as coach_base_fp, and does not fail the run for it", func() {
		writeLayerFixture(reportOf(branchSignal()), reportOf(branchSignal(), violationSignal()), violationRow("fire"))

		outcome := runDetection(fixtures, detectionCoach(""))

		Expect(outcome.exitCode).To(Equal(0), outcome.stderr)
		Expect(*decodeDetection(outcome.stdout).Fixtures[0].BaseFP).To(ConsistOf(ContainSubstring(branchRule)))
	})

	It("holds a fire row to the count, the confidence and the advice it states, and to nothing it does not state", func() {
		stated := row("r1", violationRule, "fire", violationPath, violationSubject, `"count":2,"confidence":"high","recommendation":{"contains":["Move the import"]},"basis":"#1"`)
		writeLayerFixture(reportOf(), reportOf(violationSignal()), stated)

		outcome := runDetection(fixtures, detectionCoach(""))

		Expect(outcome.exitCode).To(Equal(1), outcome.stderr)
		Expect(outcome.stderr).To(ContainSubstring("expected 2, got 1"))
		Expect(outcome.stderr).To(ContainSubstring("confidence"))
		Expect(outcome.stderr).To(ContainSubstring("Move the import"))
	})

	Describe("exit 3, which is coach's and not a scoring mismatch's (exit 1)", func() {
		It("is the exit of a coach that crashes, whatever the fixture expects", func() {
			writeLayerFixture(reportOf(), reportOf(violationSignal()), violationRow("fire"))

			outcome := runDetection(fixtures, crashingCoach())

			Expect(outcome.exitCode).To(Equal(3), outcome.stderr)
			Expect(outcome.stderr).To(ContainSubstring("layer"))
			Expect(outcome.stderr).To(ContainSubstring("cannot read the repository"))
		})

		It("is the exit of a coach that reports incomplete coverage, even though the rows would also mismatch, since an incomplete scan proves nothing", func() {
			writeLayerFixture(reportOf(), reportOf(violationSignal()), violationRow("must_not_fire"))

			outcome := runDetection(fixtures, incompleteCoach())

			Expect(outcome.exitCode).To(Equal(3), outcome.stderr)
			Expect(outcome.stderr).To(ContainSubstring("incomplete coverage"))
			Expect(outcome.stderr).To(ContainSubstring("project_coverage_incomplete"))
		})

		It("is not the exit of a scoring mismatch on a complete scan, which is 1", func() {
			writeLayerFixture(reportOf(), reportOf(violationSignal()), violationRow("must_not_fire"))

			outcome := runDetection(fixtures, detectionCoach(""))

			Expect(outcome.exitCode).To(Equal(1), outcome.stderr)
		})
	})

	It("scans each tree with the design's command and the policy the tree holds", func() {
		writeLayerFixture(reportOf(), reportOf(violationSignal()), violationRow("fire"))

		outcome := runDetection(fixtures, detectionCoach(log))

		Expect(outcome.exitCode).To(Equal(0), outcome.stderr)
		scans, err := os.ReadFile(log)
		Expect(err).NotTo(HaveOccurred())
		var lines []string
		for _, line := range strings.Split(strings.TrimSpace(string(scans)), "\n") {
			if strings.HasPrefix(line, "ARGS ") {
				lines = append(lines, line)
			}
		}
		Expect(lines).To(Equal([]string{
			"ARGS codesignal --baseline --format json --no-interactive --fail-on-incomplete-coverage --project-config .lousy-agents/coach.json",
			"ARGS codesignal --baseline --format json --no-interactive --fail-on-incomplete-coverage --project-config .lousy-agents/coach.json",
		}), "one scan of the base and one of the mutated tree, and no TypeScript language for a Go fixture")
	})

	It("prints coach's version and the configuration it was run with", func() {
		writeLayerFixture(reportOf(), reportOf(violationSignal()), violationRow("fire"))

		outcome := runDetection(fixtures, detectionCoach(""))

		table := decodeDetection(outcome.stdout)
		Expect(table.Coach.Version).To(Equal("coach 9.9.9-canned"))
		Expect(table.Coach.Configuration.Policy).To(Equal(".lousy-agents/coach.json"))
		Expect(table.Coach.Configuration.Scan).To(Equal("codesignal --baseline --format json --no-interactive --fail-on-incomplete-coverage --project-config .lousy-agents/coach.json"))
	})

	Describe("--format markdown, the table that is pasted into the readiness page", func() {
		const header = "coach: coach 9.9.9-canned\n" +
			"scan: codesignal --baseline --format json --no-interactive --fail-on-incomplete-coverage --project-config .lousy-agents/coach.json\n" +
			"policy: .lousy-agents/coach.json\n" +
			"fixtures: 1 pass, 0 fail; rules covered: 1 of 12\n" +
			"source `seeded`: a base tree and a mutated tree, committed and scanned; a finding the base already has is coach_base_fp.\n" +
			"source `pack`: one variant scanned as a whole tree; it claims no base and mutated comparison and no coach_base_fp.\n\n" +
			"| rule | status | source | fire | must_not_fire | known_miss | contested | result | reason |\n" +
			"| --- | --- | --- | --- | --- | --- | --- | --- | --- |\n"

		notCovered := func(rule string) string {
			return "| `" + rule + "` | not_covered | - | 0 | 0 | 0 | 0 | - | no fixture row names this rule |\n"
		}

		It("prints the coach, the configuration and one line for each of the twelve rules, in the docs' order, and nothing else", func() {
			writeLayerFixture(reportOf(), reportOf(violationSignal()), violationRow("fire"))

			outcome := runDetection(fixtures, detectionCoach(""), "--format", "markdown")

			Expect(outcome.exitCode).To(Equal(0), outcome.stderr)
			var want strings.Builder
			want.WriteString(header)
			for _, rule := range []string{
				"state.hidden_input_mutation", "coupling.tight_constructor_init", "structure.constructor_density", "structure.pointer_return_density",
				"security.toctou_check_then_act", "complexity.max_nesting_depth", "complexity.branch_density", "coupling.deep_relative_import",
				"complexity.cognitive_complexity", "structure.react_component_orchestration_density",
			} {
				want.WriteString(notCovered(rule))
			}
			want.WriteString("| `architecture.layer_violation` | covered | seeded | 1 | 0 | 0 | 0 | pass | - |\n")
			want.WriteString(notCovered("architecture.layer_bypass"))
			want.WriteString("\nanti-patterns with no rule: none\n")
			Expect(outcome.stdout).To(Equal(want.String()))
		})

		It("is the same on every run, so that two pastes of one fixture set differ in nothing", func() {
			writeLayerFixture(reportOf(), reportOf(violationSignal()), violationRow("fire"))

			first := runDetection(fixtures, detectionCoach(""), "--format", "markdown")
			second := runDetection(fixtures, detectionCoach(""), "--format", "markdown")

			Expect(second.stdout).To(Equal(first.stdout))
		})

		It("gives the reason for a rule with only known_miss rows, and keeps the exit status of the run", func() {
			writeLayerFixture(reportOf(), reportOf(violationSignal()), violationRow("known_miss"))

			outcome := runDetection(fixtures, detectionCoach(""), "--format", "markdown")

			Expect(outcome.exitCode).To(Equal(1), outcome.stderr)
			Expect(outcome.stdout).To(ContainSubstring("| `architecture.layer_violation` | known_miss | seeded | 0 | 0 | 1 | 0 | now_covered | only known_miss or contested rows name this rule: a documented miss, not an expectation |"))
		})

		It("is refused with exit 2 when the format is neither json nor markdown", func() {
			writeLayerFixture(reportOf(), reportOf(violationSignal()), violationRow("fire"))

			outcome := runDetection(fixtures, detectionCoach(""), "--format", "yaml")

			Expect(outcome.exitCode).To(Equal(2), outcome.stderr)
			Expect(outcome.stderr).To(ContainSubstring("--format"))
		})
	})

	Describe("the commits of a fixture", func() {
		It("are the same on every run, so that a manifest can declare their SHAs", func() {
			writeLayerFixture(reportOf(), reportOf(violationSignal()), violationRow("fire"))

			first := decodeDetection(runDetection(fixtures, detectionCoach("")).stdout)
			second := decodeDetection(runDetection(fixtures, detectionCoach("")).stdout)

			Expect(first.Fixtures[0].BaseSHA).To(MatchRegexp(`^[0-9a-f]{40}$`))
			Expect(first.Fixtures[0].MutatedSHA).To(MatchRegexp(`^[0-9a-f]{40}$`))
			Expect(first.Fixtures[0].BaseSHA).NotTo(Equal(first.Fixtures[0].MutatedSHA))
			Expect(second.Fixtures[0].BaseSHA).To(Equal(first.Fixtures[0].BaseSHA))
			Expect(second.Fixtures[0].MutatedSHA).To(Equal(first.Fixtures[0].MutatedSHA))
		})

		It("are made with the identity and the date the design fixes, which a manifest's SHAs depend on", func() {
			base := detectionTree(reportOf(), nil)
			writeLayerFixture(reportOf(), reportOf(violationSignal()), violationRow("fire"))
			table := decodeDetection(runDetection(fixtures, detectionCoach("")).stdout)

			Expect(table.Fixtures[0].BaseSHA).To(Equal(commitShaOf(base, "base")))
		})

		It("must match the SHAs the manifest declares, and a run that reproduces them passes", func() {
			writeLayerFixture(reportOf(), reportOf(violationSignal()), violationRow("fire"))
			table := decodeDetection(runDetection(fixtures, detectionCoach("")).stdout)
			declared := detectionFixture{key: "layer", rows: []string{violationRow("fire")}, base: detectionTree(reportOf(), nil), mutated: detectionTree(reportOf(violationSignal()), nil),
				source: `"base_sha":"` + table.Fixtures[0].BaseSHA + `","mutated_sha":"` + table.Fixtures[0].MutatedSHA + `"`}
			declared.write(fixtures)

			outcome := runDetection(fixtures, detectionCoach(""))

			Expect(outcome.exitCode).To(Equal(0), outcome.stderr)
		})

		DescribeTable("make the run exit 2 when a declared SHA is not the one the tree commits to",
			func(source, member string) {
				mismatched := detectionFixture{key: "layer", rows: []string{violationRow("fire")}, base: detectionTree(reportOf(), nil), mutated: detectionTree(reportOf(violationSignal()), nil), source: source}
				mismatched.write(fixtures)

				outcome := runDetection(fixtures, detectionCoach(log))

				Expect(outcome.exitCode).To(Equal(2), outcome.stderr)
				Expect(outcome.stderr).To(ContainSubstring("layer"))
				Expect(outcome.stderr).To(ContainSubstring(member))
			},
			Entry("the base", `"base_sha":"0000000000000000000000000000000000000000"`, "base_sha"),
			Entry("the mutated tree", `"mutated_sha":"0000000000000000000000000000000000000000"`, "mutated_sha"),
		)
	})

	DescribeTable("exits 2, and scans nothing, when its input is unusable",
		func(prepare func(root string), cause string) {
			prepare(fixtures)

			outcome := runDetection(fixtures, detectionCoach(log))

			Expect(outcome.exitCode).To(Equal(2), outcome.stderr)
			Expect(outcome.stderr).To(ContainSubstring(cause))
			Expect(log).NotTo(BeAnExistingFile())
		},
		Entry("no fixture under the directory", func(string) {}, "no fixture"),
		Entry("a manifest whose expect is not one of the four", func(root string) {
			detectionFixture{key: "layer", rows: []string{row("r1", violationRule, "sometimes", violationPath, violationSubject, "")}, base: detectionTree(reportOf(), nil), mutated: detectionTree(reportOf(), nil)}.write(root)
		}, "layer"),
		Entry("a row that names a rule that is none of the twelve", func(root string) {
			detectionFixture{key: "layer", rows: []string{row("r1", "made.up_rule", "fire", violationPath, "x", "")}, base: detectionTree(reportOf(), nil), mutated: detectionTree(reportOf(), nil)}.write(root)
		}, "made.up_rule"),
		Entry("a manifest of another kind", func(root string) {
			fixture := detectionFixture{key: "layer", rows: []string{violationRow("fire")}, base: detectionTree(reportOf(), nil), mutated: detectionTree(reportOf(), nil)}
			fixture.write(root)
			manifest := strings.Replace(fixture.manifest(), "detection_fixture", "made_up_kind", 1)
			Expect(os.WriteFile(filepath.Join(root, "layer", "manifest.json"), []byte(manifest), 0o644)).To(Succeed())
		}, "made_up_kind"),
		Entry("a docs basis that names a file that does not exist", func(root string) {
			stated := row("r1", violationRule, "fire", violationPath, violationSubject, `"count":1,"basis":"docs/no-such-file.md"`)
			detectionFixture{key: "layer", rows: []string{stated}, base: detectionTree(reportOf(), nil), mutated: detectionTree(reportOf(violationSignal()), nil)}.write(root)
		}, "docs/no-such-file.md"),
		Entry("a fixture with no mutated tree", func(root string) {
			detectionFixture{key: "layer", rows: []string{violationRow("fire")}, base: detectionTree(reportOf(), nil)}.write(root)
		}, "mutated"),
	)

	It("exits 2 when it is given no coach binary", func() {
		writeLayerFixture(reportOf(), reportOf(violationSignal()), violationRow("fire"))

		outcome := runDetection(fixtures, "")

		Expect(outcome.exitCode).To(Equal(2), outcome.stderr)
		Expect(outcome.stderr).To(ContainSubstring("--coach"))
	})

	Describe("the twelve rules of the CLI contract", func() {
		docsRules := func() []string {
			docs, err := os.ReadFile(filepath.Join(repositoryRoot(), "docs", "cli-codesignal.md"))
			Expect(err).NotTo(HaveOccurred())
			section := string(docs)[strings.Index(string(docs), "## Rule IDs"):]
			var rules []string
			for _, match := range regexp.MustCompile("(?m)^\\| `([a-z_]+\\.[a-z_]+)` \\|").FindAllStringSubmatch(section[:strings.Index(section, "With a selected project policy")], -1) {
				rules = append(rules, match[1])
			}
			return append(rules, "architecture.layer_violation", "architecture.layer_bypass")
		}

		It("are the rules the docs list, each with a status, and the rules no fixture names are reported as not covered", func() {
			writeLayerFixture(reportOf(), reportOf(violationSignal()), violationRow("fire"))

			table := decodeDetection(runDetection(fixtures, detectionCoach("")).stdout)

			var reported []string
			for _, rule := range table.Rules {
				reported = append(reported, rule.RuleID)
			}
			Expect(reported).To(ConsistOf(docsRules()), "the table's rules are the rows of docs/cli-codesignal.md's Rule IDs")
			Expect(reported).To(HaveLen(12))
			Expect(table.Rules[ruleOf(table, branchRule)].Status).To(Equal("not_covered"))
			Expect(table.Rules[ruleOf(table, branchRule)].Reason).NotTo(BeEmpty(), "a rule that is not covered says why")
			Expect(table.Summary.RulesCovered).To(Equal(1))
			Expect(table.Summary.RulesNotCovered).To(HaveLen(11))
			Expect(table.Summary.RulesNotCovered).NotTo(ContainElement(violationRule))
		})

		It("does not fail the run for a rule that is not covered", func() {
			writeLayerFixture(reportOf(), reportOf(violationSignal()), violationRow("fire"))

			Expect(runDetection(fixtures, detectionCoach("")).exitCode).To(Equal(0))
		})

		It("counts a rule that has only known_miss rows as covered by an expectation, a documented miss", func() {
			writeLayerFixture(reportOf(), reportOf(), violationRow("known_miss"))

			table := decodeDetection(runDetection(fixtures, detectionCoach("")).stdout)

			Expect(table.Rules[ruleOf(table, violationRule)].Status).To(Equal("known_miss"))
			Expect(table.Rules[ruleOf(table, violationRule)].Reason).NotTo(BeEmpty())
		})

		It("exits 1 for a finding of a rule that is none of the twelve", func() {
			writeLayerFixture(reportOf(), reportOf(violationSignal(), "made.up_rule|"+violationPath+"|x"), violationRow("fire"))

			outcome := runDetection(fixtures, detectionCoach(""))

			Expect(outcome.exitCode).To(Equal(1), outcome.stderr)
			Expect(outcome.stderr).To(ContainSubstring("made.up_rule"))
		})
	})
})

// commitShaOf is the SHA that git gives a commit of files with the identity, the date and the message the design fixes for the
// base of a fixture, made here without coach-eval so that the constants are pinned by the spec and not by the code.
func commitShaOf(files map[string]string, message string) string {
	repo := GinkgoT().TempDir()
	for name, content := range files {
		target := filepath.Join(repo, name)
		Expect(os.MkdirAll(filepath.Dir(target), 0o755)).To(Succeed())
		Expect(os.WriteFile(target, []byte(content), 0o644)).To(Succeed())
	}
	env := append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=coach-eval", "GIT_AUTHOR_EMAIL=coach-eval@example.invalid", "GIT_AUTHOR_DATE=2026-01-01T00:00:00+0000",
		"GIT_COMMITTER_NAME=coach-eval", "GIT_COMMITTER_EMAIL=coach-eval@example.invalid", "GIT_COMMITTER_DATE=2026-01-01T00:00:00+0000")
	for _, args := range [][]string{{"init", "-q"}, {"add", "-A"}, {"-c", "commit.gpgsign=false", "commit", "-q", "--no-verify", "-m", message}} {
		cmd := exec.Command("git", args...)
		cmd.Dir, cmd.Env = repo, env
		output, err := cmd.CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), string(output))
	}
	cmd := exec.Command("git", "rev-parse", "HEAD")
	cmd.Dir = repo
	sha, err := cmd.Output()
	Expect(err).NotTo(HaveOccurred())
	return strings.TrimSpace(string(sha))
}
