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
		Expect(studyreport.RunPage([]string{"--analysis", write("a.json", analysis), "--text", write("t.json", words)}, &stdout, &stderr)).To(Equal(0), stderr.String())
		page := filepath.Join(dir, "page.html")
		Expect(os.WriteFile(page, stdout.Bytes(), 0o600)).To(Succeed())
		shown, err := exec.Command("node", "-e", render, page).CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), string(shown))
		return string(shown)
	}
	text := func() string { return tags.ReplaceAllString(html(), "|") }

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

	It("(R32) marks a kind of failure in words", func() {
		analysis.Languages["go"].Arms["all"][1].Exits = map[string]int{"completed": 11, "hook_did_not_run": 1}
		Expect(text()).To(MatchRegexp(`Go\|+Coach hook\|+the hook did not run\|+1 of 12`))
	})

	It("(R32) counts older problems and unconfirmed findings apart", func() {
		analysis.Languages["go"].Arms["all"][0].Findings = reviewanalysis.Findings{PreExisting: 7, Unconfirmed: 19}
		Expect(text()).To(MatchRegexp(`7\|+19\|`))
	})

	It("(R32) puts Coach's mark at Coach's rate", func() {
		Expect(html()).To(ContainSubstring(`class="dot c" style="left:55.00`))
		Expect(html()).To(ContainSubstring(`class="dot b" style="left:20`))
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
