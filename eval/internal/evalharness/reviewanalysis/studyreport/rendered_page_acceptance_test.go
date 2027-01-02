package studyreport_test

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewanalysis"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewanalysis/recordedblocks"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewanalysis/studyreport"
)

// render runs the page's own script under Node, with just enough of a document for it, and prints what it shows.
const render = `
const page = require("fs").readFileSync(process.argv[1], "utf8");
const data = page.match(/<script type="application\/json" id="data">([^]*?)<\/script>/)[1];
const script = page.match(/<script>([^]*?)<\/script>/)[1];
const shown = { innerHTML: "" };
new Function("document", script)({ getElementById: (id) => (id === "data" ? { textContent: data } : shown) });
process.stdout.write(shown.innerHTML);`

var tags = regexp.MustCompile(`<[^>]*>`)

var _ = Describe("what a reader sees on the report page", func() {
	claim := func(label reviewanalysis.Label, treatment, comparator, estimate, low, high float64) reviewanalysis.Claim {
		return reviewanalysis.Claim{
			Label: label, Treatment: treatment, Comparator: comparator, HasInterval: true, Tasks: 10,
			Corrected: reviewanalysis.Interval{Estimate: estimate, Low: low, High: high}, Plain: reviewanalysis.Interval{Estimate: estimate, Low: low * 1.1, High: high * 0.9},
		}
	}
	var analysis studyreport.Analysis
	BeforeEach(func() {
		share := 0.8
		analysis = studyreport.Analysis{
			Phase: "confirmatory", MatcherErrors: map[string]reviewanalysis.MatcherError{"blind": {WrongMatch: 0.04}, "coach_hook": {}},
			Languages: map[string]studyreport.Language{
				"go": {
					PlannedTasks: 12, FinishedTasks: 12,
					Arms: map[string][]reviewanalysis.Summary{
						"all":       {{Arm: "blind", Tasks: 12, Exits: map[string]int{"completed": 12}}, {Arm: "coach_hook", Tasks: 12, Exits: map[string]int{"completed": 12}}},
						"synthetic": {}, "real_commit": {},
					},
					Experiments: map[string]reviewanalysis.Comparison{"A1": {
						Pair: reviewanalysis.Pair{Treatment: "coach_hook", Comparator: "blind"}, Hypothesis: reviewanalysis.Refuted, BreakEvenInsideShare: &share,
						Speed:         claim(reviewanalysis.Supported, 2_100, 630_000, 0.0033, 0.0021, 0.0052),
						Tokens:        claim(reviewanalysis.TooClose, 9_000, 10_000, 0.9, 0.5, 1.6),
						GapRate:       claim(reviewanalysis.Refuted, 0.55, 0.2, 0.35, 0.1, 0.6),
						InsideGapRate: claim("", 0.1, 0.3, -0.2, -0.4, 0), OutsideGapRate: claim("", 1, 0.1, 0.9, 0.8, 1),
						TotalTokens: claim("", 90_000, 200_000, 0.45, 0.3, 0.7), CategoryGapRate: claim("", 0.6, 0.3, 0.3, 0.1, 0.5), ProblemsLeft: claim("", 0.7, 0.65, 0.05, -0.1, 0.2),
					}},
				},
				"typescript": {PlannedTasks: 12},
			},
			Unfinished: []string{"ts-01"},
		}
	})

	html := func() string {
		GinkgoHelper()
		dir := GinkgoT().TempDir()
		write := func(name string, content any) string {
			data, err := json.Marshal(content)
			Expect(err).NotTo(HaveOccurred())
			path := filepath.Join(dir, name)
			Expect(os.WriteFile(path, data, 0o600)).To(Succeed())
			return path
		}
		words := map[string]any{"headline": "H"}
		for _, part := range []string{"answer", "scope", "scan", "method", "limits", "rerun", "commands"} {
			words[part] = []string{part}
		}
		var stdout, stderr bytes.Buffer
		scan := `{"protocol_status":"draft","coach":{},"languages":{"go":{"tasks":[{"task":"go-01","cold_ms":2000,"warm_ms":300,"clean":{"flags":[]},"problems":[
			{"id":"p1","class":"parameter_mutation","inside":true,"reported":true},{"id":"p2","class":"parameter_mutation","inside":true,"reported":true},
			{"id":"p3","class":"parameter_mutation","inside":true,"reported":false}]}]}}}`
		Expect(studyreport.RunPage([]string{"--analysis", write("a.json", analysis), "--scan", write("s.json", json.RawMessage(scan)), "--text", write("t.json", words)}, &stdout, &stderr)).To(Equal(0), stderr.String())
		page := filepath.Join(dir, "page.html")
		Expect(os.WriteFile(page, stdout.Bytes(), 0o600)).To(Succeed())
		shown, err := exec.Command("node", "-e", render, page).CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), string(shown))
		return string(shown)
	}
	text := func() string { return tags.ReplaceAllString(html(), "|") }

	It("(R60) leads with what was left to find when the author had fixed most planted problems before any review", func() {
		arms := analysis.Languages["go"].Arms["all"]
		for i := range arms {
			arms[i].Inside, arms[i].Outside = reviewanalysis.Rate{Count: 18, Of: 18}, reviewanalysis.Rate{Count: 17, Of: 18}
			arms[i].StillThere = reviewanalysis.Rate{Count: i + 1, Of: 2}
		}

		Expect(text()).To(ContainSubstring("In Go, 34 of 36 planted problems were fixed before any review started. The table shows what each review named of the rest."))
		Expect(text()).To(MatchRegexp(`Go, Blind review\|+1 of 2\|`))
		Expect(text()).To(MatchRegexp(`Go, Coach hook\|+0 of 2\|`))
		Expect(text()).NotTo(ContainSubstring("Further left is better"))
		Expect(text()).To(ContainSubstring("Only 2 planted problems were left for the reviews to find, so less time or fewer tokens is no win by itself."))
	})

	It("(R60) leaves that sentence out when every planted problem was still there", func() {
		blind := &analysis.Languages["go"].Arms["all"][0]
		blind.Inside, blind.Outside = reviewanalysis.Rate{Count: 3, Of: 18}, reviewanalysis.Rate{Count: 2, Of: 18}
		blind.StillThere = reviewanalysis.Rate{Count: 5, Of: 36}

		Expect(text()).NotTo(ContainSubstring("fixed before any review"))
		Expect(text()).To(ContainSubstring("Further left is better"))
	})

	It("(R32) shows each claim with both values, its range and the right verdict", func() {
		shown := text()

		Expect(shown).To(MatchRegexp(`Added time\|+2\.1 s\|+10\.5 min\|+0\.0033× \(0\.0021× to 0\.0052×\)[^A-Z]*Coach better`))
		Expect(shown).To(MatchRegexp(`Added tokens, without cached ones\|+9\.0k\|+10\.0k\|+0\.90× \(0\.50× to 1\.6×\)[^A-Z]*Too close to call`))
		Expect(shown).To(MatchRegexp(`Planted problems missed\|+55%\|+20%\|+\+35 points \(\+10 to \+60\)[^A-Z]*Blind review better`))
		Expect(shown).To(ContainSubstring("80% of the problems"))
		Expect(shown).To(ContainSubstring("0.0023× to 0.0047×"), "the usual range")
		Expect(shown).To(ContainSubstring("+11 to +54"), "the usual range")
		Expect(shown).To(MatchRegexp(`Coach\|+Blind review\|+Coach against blind`))
		Expect(shown).To(MatchRegexp(`Coach has a rule for\|+10%\|+30%`))
		Expect(shown).To(MatchRegexp(`Coach has no rule for\|+100%\|+10%`))
		Expect(shown).To(MatchRegexp(`still in the code at the end\|+70%\|+65%`))
	})

	It("(R55) says which problems only one of the two found, without a verdict", func() {
		changed := analysis.Languages["go"].Experiments["A1"]
		changed.Found = reviewanalysis.Overlap{Both: 11, OnlyTreatment: 3, OnlyComparator: 17, Neither: 5}
		changed.FoundByNeed = map[string]reviewanalysis.Overlap{"time_or_design": {OnlyTreatment: 1, OnlyComparator: 9, Neither: 2}}
		analysis.Languages["go"].Experiments["A1"] = changed
		shown := text()

		Expect(shown).To(MatchRegexp(`Planted problems\|+Found by both\|+Only by Coach\|+Only by the blind review\|+By neither`))
		Expect(shown).To(MatchRegexp(`All 36\|+11\|+3\|+17\|+5\|`))
		Expect(shown).To(MatchRegexp(`Timing, resources or design, 12\|+0\|+1\|+9\|+2\|`), "(R56)")
		Expect(shown).To(ContainSubstring("These counts describe the runs and carry no verdict."))
	})

	DescribeTable("(R54) says what the second set of weights does to the verdict on missed problems",
		func(label reviewanalysis.Label, half, weighted, low, high float64, says string) {
			changed := analysis.Languages["go"].Experiments["A1"]
			changed.GapRate.Label, changed.GapRate.Corrected.Estimate = label, half
			changed.BugWeightedGapRate.Tasks, changed.BugWeightedGapRate.HasInterval = 10, true
			changed.BugWeightedGapRate.Corrected.Estimate = weighted
			changed.BugWeightedGapRate.Plain.Low, changed.BugWeightedGapRate.Plain.High = low, high
			analysis.Languages["go"].Experiments["A1"] = changed
			shown := text()
			all := []string{
				"With half of the weight on each, Coach misses less. Weighted like real bug fixes, the blind review misses less. So there is no verdict.",
				"With half of the weight on each, the blind review misses less. Weighted like real bug fixes, Coach misses less. So there is no verdict.",
				"This verdict holds for the half-and-half mix only.",
			}
			for _, sentence := range all {
				if sentence == says {
					Expect(shown).To(ContainSubstring(sentence))
				} else {
					Expect(shown).NotTo(ContainSubstring(sentence))
				}
			}
		},
		Entry("opposite ways", reviewanalysis.ChecksDisagree, -0.3, 0.2, 0.1, 0.3, "With half of the weight on each, Coach misses less. Weighted like real bug fixes, the blind review misses less. So there is no verdict."),
		Entry("opposite ways, however wide the range", reviewanalysis.ChecksDisagree, 0.3, -0.2, -0.5, 0.1, "With half of the weight on each, the blind review misses less. Weighted like real bug fixes, Coach misses less. So there is no verdict."),
		Entry("the same way, clearly", reviewanalysis.Supported, -0.3, -0.2, -0.3, -0.1, ""),
		Entry("the same way, and the range includes no difference", reviewanalysis.Supported, -0.3, -0.2, -0.5, 0.1, "This verdict holds for the half-and-half mix only."),
		Entry("no difference", reviewanalysis.Refuted, 0.3, 0.0, 0.0, 0.0, "This verdict holds for the half-and-half mix only."),
		Entry("no verdict to begin with", reviewanalysis.TooClose, -0.1, -0.1, -0.5, 0.3, ""),
	)

	It("(R54) has a row with the weights of real bug fixes", func() {
		changed := analysis.Languages["go"].Experiments["A1"]
		changed.BugWeightedGapRate = changed.GapRate
		changed.BugWeightedGapRate.Treatment, changed.BugWeightedGapRate.Comparator = 0.97, 0.31
		analysis.Languages["go"].Experiments["A1"] = changed
		Expect(text()).To(MatchRegexp(`The same, weighted like real bug fixes\|+97%\|+31%`))
	})

	It("(R53) gives the pilot's pooled counts and the budget that the runs had", func() {
		Expect(text()).NotTo(ContainSubstring("agent processes of the pilot"))
		analysis.PilotBudget = &studyreport.PilotBudget{Processes: 10, AtStated: 4, NearStop: 1, Larger: true}
		Expect(text()).To(ContainSubstring("Of the 10 agent processes of the pilot, 4 used at least the steps they were told and 1 came near the stop. So every run here had 1.5 times the steps."))
		analysis.PilotBudget = &studyreport.PilotBudget{Processes: 10, AtStated: 1}
		Expect(text()).To(ContainSubstring("So every run here had the steps that were planned."))
	})

	It("(R32) says when the scan ran while the plan was a draft", func() {
		Expect(text()).To(ContainSubstring("The study’s plan was still marked as a draft when this scan ran."))
	})

	It("(R32) no longer says that the Go problems follow Coach's own rules", func() {
		Expect(text()).NotTo(ContainSubstring("written after shapes"))
	})

	It("(R32) puts the verdict on speed and tokens in one sentence with the one on missed problems", func() {
		Expect(text()).To(ContainSubstring("Missed problems: blind review better. Time: Coach better. Tokens: too close to call."))
	})

	It("(R32) shows the numbers that a verdict was checked against", func() {
		shown := text()
		for _, want := range []string{"with cached ones", "same kind of problem", "Coach has a rule for", "Coach has no rule for", "4% of the problems"} {
			Expect(shown).To(ContainSubstring(want))
		}
	})

	It("(R32) gives the hypothesis' own verdict, and the mix behind the one on missed problems", func() {
		shown := text()
		Expect(shown).To(ContainSubstring("Faster, with fewer tokens and fewer missed problems, all at once: no."))
		Expect(shown).To(MatchRegexp(`half of the weight[^|]*problems Coach has rules for`))
	})

	It("(R32) names what was left out and which check disagreed", func() {
		changed := analysis.Languages["go"].Experiments["A1"]
		changed.Tokens.LeftOut = []string{"go-05"}
		changed.Speed.Label, changed.Speed.DisagreeingChecks = reviewanalysis.ChecksDisagree, []string{"task_source"}
		analysis.Languages["go"].Experiments["A1"] = changed
		analysis.Records.HeldBack, analysis.Regraded = []string{"go-06.blind.1"}, []string{"go-03.author.1.1"}
		shown := text()
		for _, want := range []string{"go-05", "written tasks against real changes", "1 file was kept back", "go-03.author.1.1"} {
			Expect(shown).To(ContainSubstring(want))
		}
	})

	It("(R32) puts every count under its own heading", func() {
		milliseconds := 60_000.0
		counted := func(arm string, inside, outside int) reviewanalysis.Summary {
			return reviewanalysis.Summary{
				Arm: arm, Tasks: 12, MeanMilliseconds: &milliseconds,
				Inside: reviewanalysis.Rate{Count: inside, Of: 20}, Outside: reviewanalysis.Rate{Count: outside, Of: 20},
				StillThere: reviewanalysis.Rate{Count: 3, Of: 31}, LeftAtEnd: reviewanalysis.Rate{Count: 4, Of: 32},
				Completed: reviewanalysis.Rate{Count: 5, Of: 12}, NothingBroken: reviewanalysis.Rate{Count: 6, Of: 12},
			}
		}
		language := analysis.Languages["go"]
		language.Arms["all"] = []reviewanalysis.Summary{counted("blind", 7, 9), counted("coach_hook", 2, 19)}
		language.Tasks = []studyreport.Task{{Task: "go-01", Origin: "synthetic", Arms: language.Arms["all"]}}
		language.AddedToBlind = map[string]reviewanalysis.Comparison{"coach_hook_then_blind": {
			Pair:    reviewanalysis.Pair{Treatment: "coach_hook_then_blind", Comparator: "blind"},
			GapRate: claim("", 0.15, 0.25, -0.1, -0.2, 0.1),
		}}
		analysis.Languages["go"] = language
		shown := text()

		Expect(shown).To(MatchRegexp(`Coach has a rule\|+Missed, no rule\|+Missed of those still there\|+Left in the code\|+Request done\|+Nothing broken`))
		Expect(shown).To(MatchRegexp(`Blind review\|+7 of 20\|+9 of 20\|+3 of 31\|+4 of 32\|+5 of 12\|+6 of 12`))
		Expect(shown).To(MatchRegexp(`go-01\|+synthetic\|+16 of 40\|+60\.0 s\|+not measured\|+21 of 40`))
		Expect(shown).To(MatchRegexp(`Missed\|+Blind alone\|`))
		Expect(shown).To(MatchRegexp(`Coach hook, then blind review\|+15%\|+25%`))
	})

	It("(R32) says what coach finds by itself, not what it misses", func() {
		Expect(text()).To(MatchRegexp(`Found\|+Function that changes its input\|+yes\|+2 of 3`))
	})

	It("(R32) puts how many tasks finished, and of which source, beside the verdict", func() {
		language := analysis.Languages["go"]
		language.FinishedTasks = 7
		language.Arms["synthetic"] = []reviewanalysis.Summary{{Arm: "none", Tasks: 7}}
		language.Arms["real_commit"] = []reviewanalysis.Summary{{Arm: "none"}}
		analysis.Languages["go"] = language
		Expect(text()).To(ContainSubstring("Based on 7 of 12 planned tasks: 7 written for this study and 0 real changes."))
	})

	It("(R32) says how often the two agents who checked the matching disagreed", func() {
		analysis.Labels = &studyreport.Labels{Labelled: 50, Disagreed: 4}
		Expect(text()).To(ContainSubstring("They disagreed on 4 of 50 findings"))
	})

	It("(R32) marks a kind of failure in words", func() {
		analysis.Languages["go"].Arms["all"][1].Exits = map[string]int{"completed": 11, "hook_did_not_run": 1}
		Expect(text()).To(MatchRegexp(`Go\|+Coach hook\|+the hook did not run\|+1 of 12`))
	})

	It("(R32) says for how many problems nobody knows whether they are still there, and why", func() {
		analysis.Languages["go"].Arms["all"][1].UnknownAtEnd = map[string]int{"signature_changed": 2}
		Expect(text()).To(MatchRegexp(`Go\|+Coach hook\|+the function takes other inputs now, so its test cannot run\|+2`))
	})

	It("(R32) counts older problems and unconfirmed findings apart", func() {
		analysis.Languages["go"].Arms["all"][0].Findings = reviewanalysis.Findings{PreExisting: 7, Unconfirmed: 19}
		Expect(text()).To(MatchRegexp(`7\|+19\|`))
	})

	It("(R32) puts Coach's mark at Coach's rate", func() {
		Expect(html()).To(ContainSubstring(`class="dot c" style="left:55.00`))
		Expect(html()).To(ContainSubstring(`class="dot b" style="left:20`))
		Expect(html()).To(MatchRegexp(`style="left:55[.0-9]*%">55%<`))
		Expect(html()).To(MatchRegexp(`style="left:20%">20%<`))
		Expect(html()).To(ContainSubstring(`<span class="c"><i></i>Coach</span><span class="b"><i></i>Blind review`))
		page, err := os.ReadFile("page.html")
		Expect(err).NotTo(HaveOccurred())
		Expect(string(page)).To(ContainSubstring(`.c{--c:var(--coach)}.b{--c:var(--blind)}`))
	})

	It("(R32) says how many tasks finished in every planned language", func() {
		shown := text()
		Expect(shown).To(ContainSubstring("Go: 12 of 12 tasks finished"))
		Expect(shown).To(ContainSubstring("TypeScript: 0 of 12 tasks finished"))
		Expect(shown).NotTo(ContainSubstring("Every planned run finished"))
	})

	It("(R32) claims that every run finished only when every one did", func() {
		analysis.Unfinished, analysis.Languages["typescript"] = nil, analysis.Languages["go"]
		Expect(text()).To(ContainSubstring("Every planned run finished"))
	})

	It("(R32) lists a method's own failures, broken attempts and signs of tampering", func() {
		analysis.Languages["go"].Arms["all"][0].Exits = map[string]int{"completed": 10, "timeout": 2}
		analysis.LeftOut = []recordedblocks.LeftOut{{Block: "go-07", Attempt: 1, Step: "blind", Reason: "usage_limit"}}
		analysis.Flagged = []recordedblocks.Flagged{{Record: "go-08.blind.1", Flags: []string{"network"}}}
		shown := text()

		Expect(shown).To(MatchRegexp(`Go\|+Blind review\|+it took too long\|+2 of 12`))
		Expect(shown).To(ContainSubstring("the usage limit was reached"))
		Expect(shown).To(ContainSubstring("network"))
	})

	It("(R32) says what was not measured instead of showing zeros", func() {
		changed := analysis.Languages["go"].Experiments["A1"]
		changed.Tokens = reviewanalysis.Claim{Label: reviewanalysis.ChecksDisagree, DisagreeingChecks: []string{"no_interval", "missing_measurements"}}
		changed.GapRate = reviewanalysis.Claim{Label: reviewanalysis.ChecksDisagree, DisagreeingChecks: []string{"too_few_tasks"}}
		analysis.Languages["go"].Experiments["A1"] = changed

		Expect(text()).To(MatchRegexp(`Added tokens, without cached ones\|+not measured\|+not measured\|+no range`))
		Expect(html()).NotTo(ContainSubstring(`class="dot`))
	})

	It("(R31) shows nothing from the data as markup, and links only to https", func() {
		analysis.Languages["go"].Arms["all"][0].ByClass = map[string]reviewanalysis.Rate{"<img src=x>": {Count: 1, Of: 1}}
		changed := analysis.Languages["go"].Experiments["A1"]
		changed.Tokens.Label, changed.Tokens.DisagreeingChecks = reviewanalysis.ChecksDisagree, []string{"<img src=x>"}
		analysis.Languages["go"].Experiments["A1"] = changed
		analysis.Posted = &recordedblocks.Posted{URL: "javascript:alert(1)"}
		shown := html()

		Expect(shown).NotTo(ContainSubstring("<img"))
		Expect(shown).NotTo(ContainSubstring(`href="javascript`))
	})
})
