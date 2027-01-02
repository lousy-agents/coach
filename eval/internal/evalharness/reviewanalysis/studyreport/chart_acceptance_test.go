package studyreport_test

import (
	"bytes"
	"encoding/xml"
	"io"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewanalysis"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewanalysis/studyreport"
)

var _ = Describe("coach-eval review-chart", func() {
	claim := func(treatment, comparator, estimate, low, high float64) reviewanalysis.Claim {
		return reviewanalysis.Claim{
			Label: reviewanalysis.Supported, Treatment: treatment, Comparator: comparator, HasInterval: true, Tasks: 10,
			Corrected: reviewanalysis.Interval{Estimate: estimate, Low: low, High: high},
		}
	}
	analysis := studyreport.Analysis{Phase: "confirmatory", Languages: map[string]studyreport.Language{
		"go": {FinishedTasks: 11, PlannedTasks: 12, Arms: map[string][]reviewanalysis.Summary{"all": {{Inside: reviewanalysis.Rate{Of: 20}, Outside: reviewanalysis.Rate{Of: 20}}}},
			Experiments: map[string]reviewanalysis.Comparison{"A1": {
				Pair:  reviewanalysis.Pair{Treatment: "coach_hook", Comparator: "blind"},
				Speed: claim(12_000, 240_000, 0.05, 0.02, 0.11), Tokens: claim(5_000, 50_000, 0.1, 0.04, 0.2), GapRate: claim(0.55, 0.3, 0.25, -0.05, 0.55),
			}}},
		"typescript": {},
	}}
	words := func(svg string) string {
		GinkgoHelper()
		var text bytes.Buffer
		for decoder := xml.NewDecoder(bytes.NewBufferString(svg)); ; {
			token, err := decoder.Token()
			if err == io.EOF {
				return text.String()
			}
			Expect(err).NotTo(HaveOccurred())
			if data, ok := token.(xml.CharData); ok {
				text.Write(data)
				text.WriteByte('\n')
			}
		}
	}

	It("(R52) can stand alone: preliminary, sample size, who ran it, both values and the range", func() {
		text := words(studyreport.Chart(analysis))

		for _, want := range []string{
			"Preliminary", "one run", "Coach’s maker", "Go: 11 of 12 tasks, 40 planted problems", "half of the weight", "Coach as a hook",
			"55% against 30%", "−5 to +55", "12.0 s against 4.0 min", "0.020× to 0.11×", "5.0k against 50.0k",
		} {
			Expect(text).To(ContainSubstring(want))
		}
		Expect(text).NotTo(Or(ContainSubstring("TypeScript"), ContainSubstring("written after shapes")))
	})

	It("(R60) says when most planted problems were gone before the reviews, because the chart is seen alone", func() {
		fixed := studyreport.Analysis{Phase: "confirmatory", Languages: map[string]studyreport.Language{"go": analysis.Languages["go"]}}
		language := fixed.Languages["go"]
		language.Arms = map[string][]reviewanalysis.Summary{"all": {{}, {Arm: "blind", Inside: reviewanalysis.Rate{Of: 18}, Outside: reviewanalysis.Rate{Of: 18}, StillThere: reviewanalysis.Rate{Of: 2}}}}
		fixed.Languages["go"] = language

		Expect(words(studyreport.Chart(fixed))).To(ContainSubstring("The coding agent had fixed 34 of 36 planted problems before any review."))
		Expect(words(studyreport.Chart(analysis))).NotTo(ContainSubstring("before any review"))
	})

	It("(R52) draws the corrected range on the side it lies, with its verdict", func() {
		changed := analysis.Languages["go"].Experiments["A1"]
		changed.Speed.Plain = reviewanalysis.Interval{Low: 0.04, High: 0.06}
		changed.Tokens.Label, changed.Tokens.DisagreeingChecks = reviewanalysis.ChecksDisagree, []string{"added_total_tokens"}
		changed.GapRate.Label = reviewanalysis.TooClose
		one := studyreport.Analysis{Phase: "confirmatory", Languages: map[string]studyreport.Language{"go": {
			Experiments: map[string]reviewanalysis.Comparison{"A1": changed}, Arms: analysis.Languages["go"].Arms, FinishedTasks: 12,
		}}}
		svg := studyreport.Chart(one)

		Expect(words(svg)).To(ContainSubstring("Coach better"))
		Expect(words(svg)).To(ContainSubstring("No verdict: checks disagree"))
		Expect(words(svg)).To(ContainSubstring("Too close to call"))
		// 0.02 to 0.11 on a scale from 1/100 to 100 across 270 pixels from 565.
		Expect(svg).To(ContainSubstring(`d="M585.3 232H635.3"`))
	})

	It("(R52) says that there are too few tasks when that is why there is no verdict", func() {
		changed := analysis.Languages["go"].Experiments["A1"]
		changed.Speed.Label, changed.Speed.DisagreeingChecks = reviewanalysis.ChecksDisagree, []string{"too_few_tasks"}
		one := studyreport.Analysis{Phase: "confirmatory", Languages: map[string]studyreport.Language{"go": {
			Experiments: map[string]reviewanalysis.Comparison{"A1": changed}, Arms: analysis.Languages["go"].Arms, FinishedTasks: 4,
		}}}
		Expect(words(studyreport.Chart(one))).To(ContainSubstring("No verdict: too few tasks"))
	})

	It("(R52) points to lower values on the left and draws more missed problems on the right", func() {
		svg := studyreport.Chart(analysis)
		Expect(svg).To(MatchRegexp(`<text x="250" y="\d+"[^>]*>← Coach lower`))
		// 55% against 30% is 25 points more, on a scale of 100 points to each side across 270 pixels from 250.
		Expect(svg).To(ContainSubstring(`cx="418.8"`))
	})

	It("(R52) says that a number was not measured", func() {
		changed := analysis.Languages["go"].Experiments["A1"]
		changed.Tokens = reviewanalysis.Claim{Label: reviewanalysis.ChecksDisagree}
		one := studyreport.Analysis{Phase: "confirmatory", Languages: map[string]studyreport.Language{"go": {
			Experiments: map[string]reviewanalysis.Comparison{"A1": changed}, Arms: analysis.Languages["go"].Arms, FinishedTasks: 12,
		}}}
		Expect(words(studyreport.Chart(one))).To(ContainSubstring("not measured"))
		Expect(words(studyreport.Chart(one))).NotTo(ContainSubstring("0 against 0"))
	})

	It("(R52) refuses a pilot", func() {
		path := filepath.Join(GinkgoT().TempDir(), "a.json")
		Expect(os.WriteFile(path, []byte(`{"phase":"pilot","languages":{"go":{"experiments":{"A1":{}}}}}`), 0o600)).To(Succeed())
		var stdout, stderr bytes.Buffer
		Expect(studyreport.RunChart([]string{"--analysis", path}, &stdout, &stderr)).To(Equal(2))
		Expect(stderr.String()).To(ContainSubstring("pilot"))
	})

	It("(R52) prints the chart of an analysis file, and refuses one without a comparison", func() {
		path := filepath.Join(GinkgoT().TempDir(), "a.json")
		Expect(os.WriteFile(path, []byte(`{"phase":"confirmatory","languages":{}}`), 0o600)).To(Succeed())
		var stdout, stderr bytes.Buffer
		Expect(studyreport.RunChart([]string{"--analysis", path}, &stdout, &stderr)).To(Equal(2))
		Expect(stdout.String()).To(BeEmpty())
		Expect(stderr.String()).To(ContainSubstring("no comparison"))
	})
})
