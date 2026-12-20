package main_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	selftestBranchRule = "complexity.branch_density"
	selftestHiddenRule = "state.hidden_input_mutation"
	// everyOverride is in every override a mutation sets, so a tree that names it answers to all of them.
	everyOverride = "{"
)

// selftestCoach is a coach that answers --version, and otherwise prints the report.json of the tree it is run in. With
// honour set it also behaves as a coach built with the eval override: an override naming the rule in the tree's
// disabled_by file makes it print report.override.json and exit with the status in exit_code.override instead, and an
// override that no rule has makes it refuse, as the real one does when it cannot read it. Without honour it ignores the
// variable, as a build without the tag does.
func selftestCoach(honour bool) string {
	script := "#!/bin/sh\nif [ \"$1\" = \"--version\" ]; then echo 'coach 9.9.9-canned'; exit 0; fi\ncat report.json\nexit $(cat exit_code 2>/dev/null || echo 0)\n"
	if honour {
		script = `#!/bin/sh
case "$COACH_EVAL_OVERRIDE" in *no.such.rule*) echo 'coach: invalid COACH_EVAL_OVERRIDE: not a rule' >&2; exit 2;; esac
if [ "$1" = "--version" ]; then echo 'coach 9.9.9-canned'; exit 0; fi
if [ -n "$COACH_EVAL_OVERRIDE" ] && [ -f disabled_by ] && case "$COACH_EVAL_OVERRIDE" in *"$(cat disabled_by)"*) true;; *) false;; esac; then
  echo 'coach: eval override active: ' >&2
  cat report.override.json
  exit $(cat exit_code.override 2>/dev/null || echo 0)
fi
cat report.json
exit $(cat exit_code 2>/dev/null || echo 0)
`
	}
	path := filepath.Join(GinkgoT().TempDir(), "coach")
	Expect(os.WriteFile(path, []byte(script), 0o755)).To(Succeed())
	return path
}

func ruleExpect(id, rule string) string {
	return `{"id":"` + id + `","name":"` + id + `","source":"Fowler","seed":"none","status":"covered",
 "expect":{"bad":[{"rule_id":"` + rule + `","path":"main.go","subject":"` + rule + `:main"}],"good":"none"}}`
}

func ruleSignal(rule string) string { return rule + "|main.go|" + rule + ":main" }

// selftestFixture writes a pack fixture whose bad variant reports rule, and, under an override that names disabledBy,
// reports overridden instead.
func selftestFixture(pack, id, rule, disabledBy, overridden string, extra map[string]string) {
	files := map[string]string{"report.override.json": overridden, "disabled_by": disabledBy}
	for name, content := range extra {
		files[name] = content
	}
	writeFixture(pack, id, ruleExpect(id, rule), variantFiles(reportOf(ruleSignal(rule)), files), variantFiles(reportOf(), nil))
}

type selftestOutput struct {
	Baseline  string `json:"baseline"`
	Mutations []struct {
		Name    string `json:"name"`
		RuleID  string `json:"rule_id"`
		Outcome string `json:"outcome"`
		Detail  string `json:"detail"`
	} `json:"mutations"`
	NoMutation []struct {
		RuleID string `json:"rule_id"`
		Reason string `json:"reason"`
	} `json:"no_mutation"`
	Summary struct {
		Killed    int `json:"killed"`
		NotKilled int `json:"not_killed"`
	} `json:"summary"`
}

func runSelftest(env []string, coach string, packs ...string) generateOutcome {
	args := []string{"detection-selftest"}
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

func decodeSelftest(stdout string) selftestOutput {
	var output selftestOutput
	ExpectWithOffset(1, json.Unmarshal([]byte(stdout), &output)).To(Succeed(), stdout)
	return output
}

func outcomes(output selftestOutput) map[string]string {
	found := map[string]string{}
	for _, mutation := range output.Mutations {
		found[mutation.Name] = mutation.Outcome
	}
	return found
}

var _ = Describe("coach-eval detection-selftest: every override mutation turns H3 red on its rule (#785)", func() {
	var pack string

	BeforeEach(func() { pack = GinkgoT().TempDir() })

	When("coach honours the override and every mutated rule's row goes red", func() {
		It("exits 0 and reports each disable and each lowered threshold of a covered rule as killed", func() {
			selftestFixture(pack, "branch", selftestBranchRule, selftestBranchRule, reportOf(), nil)
			selftestFixture(pack, "hidden", selftestHiddenRule, selftestHiddenRule, reportOf(), nil)

			outcome := runSelftest(nil, selftestCoach(true), pack)

			Expect(outcome.exitCode).To(Equal(0), outcome.stderr)
			output := decodeSelftest(outcome.stdout)
			Expect(output.Baseline).To(Equal("green"))
			Expect(outcomes(output)).To(Equal(map[string]string{
				"disable " + selftestBranchRule:         "killed",
				"lower " + selftestBranchRule + " to 3": "killed",
				"disable " + selftestHiddenRule:         "killed",
			}))
			Expect(output.Summary.Killed).To(Equal(3))
			Expect(output.Summary.NotKilled).To(Equal(0))
		})

		It("runs the baseline without the caller's own COACH_EVAL_OVERRIDE", func() {
			selftestFixture(pack, "hidden", selftestHiddenRule, selftestHiddenRule, reportOf(), nil)

			outcome := runSelftest([]string{"COACH_EVAL_OVERRIDE={\"disable\":[\"" + selftestHiddenRule + "\"]}"}, selftestCoach(true), pack)

			Expect(outcome.exitCode).To(Equal(0), outcome.stderr)
			Expect(decodeSelftest(outcome.stdout).Baseline).To(Equal("green"))
		})
	})

	When("coach ignores COACH_EVAL_OVERRIDE, as a build without the tag does", func() {
		It("exits 2 and says the override is absent, instead of reporting every mutation as survived or skipping them", func() {
			selftestFixture(pack, "branch", selftestBranchRule, selftestBranchRule, reportOf(), nil)

			outcome := runSelftest(nil, selftestCoach(false), pack)

			Expect(outcome.exitCode).To(Equal(2), outcome.stdout)
			Expect(outcome.stderr).To(ContainSubstring("override is absent"))
			Expect(outcome.stdout).To(BeEmpty())
		})
	})

	When("coach exits 2 on the invalid override for a reason that does not name the variable", func() {
		It("exits 2 as well: a refusal that is not the override's own does not show the override is there", func() {
			selftestFixture(pack, "branch", selftestBranchRule, selftestBranchRule, reportOf(), nil)
			path := filepath.Join(GinkgoT().TempDir(), "coach")
			script := "#!/bin/sh\nif [ \"$1\" = \"--version\" ]; then echo 'coach: unknown flag' >&2; exit 2; fi\ncat report.json\n"
			Expect(os.WriteFile(path, []byte(script), 0o755)).To(Succeed())

			outcome := runSelftest(nil, path, pack)

			Expect(outcome.exitCode).To(Equal(2), outcome.stdout)
			Expect(outcome.stderr).To(ContainSubstring("override is absent"))
		})
	})

	When("a mutation leaves H3 green", func() {
		It("exits 1 and names the mutation that did not turn its rule red, and only that one", func() {
			selftestFixture(pack, "branch", selftestBranchRule, selftestBranchRule, reportOf(ruleSignal(selftestBranchRule)), nil)
			selftestFixture(pack, "hidden", selftestHiddenRule, selftestHiddenRule, reportOf(), nil)

			outcome := runSelftest(nil, selftestCoach(true), pack)

			Expect(outcome.exitCode).To(Equal(1), outcome.stderr)
			Expect(outcomes(decodeSelftest(outcome.stdout))).To(Equal(map[string]string{
				"disable " + selftestBranchRule:         "survived",
				"lower " + selftestBranchRule + " to 3": "survived",
				"disable " + selftestHiddenRule:         "killed",
			}))
			Expect(outcome.stderr).To(ContainSubstring("disable " + selftestBranchRule))
			Expect(outcome.stderr).NotTo(ContainSubstring("disable " + selftestHiddenRule))
		})

		It("does not count a red result on another rule as a kill of the targeted rule", func() {
			selftestFixture(pack, "branch", selftestBranchRule, selftestBranchRule, reportOf(ruleSignal(selftestBranchRule)), nil)
			selftestFixture(pack, "hidden", selftestHiddenRule, everyOverride, reportOf(), nil)

			outcome := runSelftest(nil, selftestCoach(true), pack)

			Expect(outcome.exitCode).To(Equal(1), outcome.stderr)
			Expect(outcomes(decodeSelftest(outcome.stdout))["disable "+selftestBranchRule]).To(Equal("survived"))
		})
	})

	When("coach exits non-zero on a mutation's scan", func() {
		It("does not count it as a kill: it names the mutation as a coach failure and exits 1", func() {
			selftestFixture(pack, "hidden", selftestHiddenRule, selftestHiddenRule, reportOf(), map[string]string{"exit_code.override": "1"})

			outcome := runSelftest(nil, selftestCoach(true), pack)

			Expect(outcome.exitCode).To(Equal(1), outcome.stderr)
			output := decodeSelftest(outcome.stdout)
			Expect(outcomes(output)["disable "+selftestHiddenRule]).To(Equal("coach_failed"))
			Expect(outcome.stderr).To(ContainSubstring("disable " + selftestHiddenRule))
			Expect(outcome.stderr).To(ContainSubstring("exit status 1"))
		})
	})

	When("the baseline is not green", func() {
		It("exits 1 and says so without running a mutation, since a red baseline would make every mutation look killed", func() {
			writeFixture(pack, "hidden", ruleExpect("hidden", selftestHiddenRule),
				variantFiles(reportOf(), map[string]string{"disabled_by": selftestHiddenRule, "report.override.json": reportOf()}), variantFiles(reportOf(), nil))

			outcome := runSelftest(nil, selftestCoach(true), pack)

			Expect(outcome.exitCode).To(Equal(1))
			Expect(outcome.stderr).To(ContainSubstring("baseline is not green"))
			Expect(outcome.stdout).To(BeEmpty())
		})
	})

	When("no mutation ran, because no covered rule has one", func() {
		It("exits 2 and says so: a selftest that ran nothing has shown nothing either way, and exit 0 would read as proof", func() {
			writeFixture(pack, "global", packMissExpect, variantFiles(reportOf(), nil), variantFiles(reportOf(), nil))

			outcome := runSelftest(nil, selftestCoach(true), pack)

			Expect(outcome.exitCode).To(Equal(2), outcome.stdout)
			Expect(outcome.stderr).To(ContainSubstring("no covered rule has a mutation"))
		})

		It("exits 2 when there is no fixture and no pack at all, which detection refuses as unusable input, and names that cause", func() {
			outcome := runSelftest(nil, selftestCoach(true))

			Expect(outcome.exitCode).To(Equal(2), outcome.stdout)
			Expect(outcome.stderr).To(ContainSubstring("no mutation could run: the baseline detection refused its input (exit 2)"))
			Expect(outcome.stderr).To(ContainSubstring("no fixture"))
		})
	})

	When("a policy rule is covered", func() {
		DescribeTable("it is mutated by disabling it, and the mutation is reported killed when the stub coach turns its row red (#1044)",
			func(rule string) {
				selftestFixture(pack, "policy", rule, rule, reportOf(), nil)

				outcome := runSelftest(nil, selftestCoach(true), pack)

				Expect(outcome.exitCode).To(Equal(0), outcome.stderr)
				report := decodeSelftest(outcome.stdout)
				Expect(report.NoMutation).NotTo(ContainElement(HaveField("RuleID", rule)))
				Expect(report.Mutations).To(ConsistOf(And(
					HaveField("RuleID", rule),
					HaveField("Name", "disable "+rule),
					HaveField("Outcome", "killed"),
				)))
			},
			Entry("architecture.layer_violation", "architecture.layer_violation"),
			Entry("architecture.layer_bypass", "architecture.layer_bypass"),
		)
	})

	When("a rule has no mutation", func() {
		It("lists a rule with no fixture with its reason", func() {
			selftestFixture(pack, "hidden", selftestHiddenRule, selftestHiddenRule, reportOf(), nil)

			outcome := runSelftest(nil, selftestCoach(true), pack)

			Expect(outcome.exitCode).To(Equal(0), outcome.stderr)
			reasons := map[string]string{}
			for _, entry := range decodeSelftest(outcome.stdout).NoMutation {
				reasons[entry.RuleID] = entry.Reason
			}
			Expect(reasons).To(HaveKeyWithValue("security.toctou_check_then_act", "not covered"))
			Expect(reasons).NotTo(HaveKey(selftestHiddenRule))
		})
	})
})
