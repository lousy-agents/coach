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
			Treatment: treatment, Comparator: comparator, HasInterval: true, Tasks: 10,
			Corrected: reviewanalysis.Interval{Estimate: estimate, Low: low, High: high},
		}
	}
	analysis := studyreport.Analysis{Languages: map[string]studyreport.Language{
		"go": {FinishedTasks: 12, Arms: map[string][]reviewanalysis.Summary{"all": {{Inside: reviewanalysis.Rate{Of: 20}, Outside: reviewanalysis.Rate{Of: 20}}}},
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
			"Preliminary", "one run", "Coach’s maker", "Go: 12 tasks, 40 planted problems",
			"55% against 30%", "−5 to +55", "12.0 s against 4.0 min", "0.02× to 0.11×", "5.0k against 50.0k",
		} {
			Expect(text).To(ContainSubstring(want))
		}
		Expect(text).NotTo(ContainSubstring("TypeScript"))
	})

	It("(R52) prints the chart of an analysis file, and refuses one without a comparison", func() {
		path := filepath.Join(GinkgoT().TempDir(), "a.json")
		Expect(os.WriteFile(path, []byte(`{"languages":{}}`), 0o600)).To(Succeed())
		var stdout, stderr bytes.Buffer
		Expect(studyreport.RunChart([]string{"--analysis", path}, &stdout, &stderr)).To(Equal(2))
		Expect(stdout.String()).To(BeEmpty())
		Expect(stderr.String()).To(ContainSubstring("no comparison"))
	})
})
