package doctor_test

import (
	"fmt"
	"math/rand/v2"
	"path"
	"slices"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("What doctor says of rules whose order it does not know, in many small repositories (the maintainer, 2026-12-26)", func() {
	blocking := func(report doctor.Report) []string {
		found := []string{}
		for _, finding := range report.Findings {
			if finding.Blocking {
				kind := map[string]string{tooDeepImport: "too deep: ", malformedImport: "missing: "}[finding.RuleID]
				found = append(found, kind+finding.Path+" "+path.Base(finding.Subject.Text))
			}
		}
		return sorted(found)
	}

	It("calls a run complete only where every order blocks on what it reports, and leaves out no notice where one does not", func() {
		orders, random := ruleOrders(), rand.New(rand.NewPCG(1427, 25))
		Expect(orders).To(HaveLen(24))
		complete, incomplete, needless := 0, 0, 0
		for range 1500 {
			tree := randomRuleOrderTree(random)
			report := runOnce(doctor.Input{FS: tree.files(), Limits: doctor.Limits{MaxEdges: 1000}})
			differs := slices.ContainsFunc(orders, func(less func(a, b string) int) bool {
				return !slices.Equal(tree.blocked([]string{".", "p"}, less), blocking(report))
			})

			if report.Complete {
				complete++
				Expect(differs).To(BeFalse(), "%v %v", tree, blocking(report))
				continue
			}
			incomplete++
			if !differs {
				needless++
			}
		}
		fmt.Fprintf(GinkgoWriter, "complete %d, incomplete %d, of which %d for nothing\n", complete, incomplete, needless)
		Expect(complete).To(BeNumerically(">", 500))
		Expect(incomplete - needless).To(BeNumerically(">", 50))
	})
})
