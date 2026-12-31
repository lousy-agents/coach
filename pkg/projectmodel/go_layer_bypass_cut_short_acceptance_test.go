package projectmodel_test

import (
	"context"
	"os"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/projectmodel"
)

func diagnosticCount(diagnostics []projectmodel.Diagnostic, code string) int {
	count := 0
	for _, diagnostic := range diagnostics {
		if diagnostic.Code == code {
			count++
		}
	}
	return count
}

var _ = Describe("the Go layer-bypass search names the budget that cut its input short, and no false ambiguous layer (#958)", func() {
	search := func(budgets projectmodel.GoBudgets) projectmodel.LayerBypassResult {
		result, err := projectmodel.BuildGoLayerBypass(context.Background(), os.DirFS("testdata/go_layer_bypass_compliant_and_bypass"), projectmodel.LayerBypassOptions{
			RequiredLayer: projectmodel.BypassLayer{Name: "service", Prefixes: []string{"service"}},
			Budgets:       budgets,
		})
		Expect(err).NotTo(HaveOccurred())
		return result
	}

	It("reports the incomplete root once and no ambiguous layer when the input-byte budget stops the discovery", func() {
		result := search(projectmodel.GoBudgets{MaxManifestBytes: 10})

		Expect(result.Coverage.Complete).To(BeFalse())
		Expect(diagnosticCount(result.Coverage.Diagnostics, projectmodel.DiagRootIncomplete)).To(Equal(1), "got %+v", result.Coverage.Diagnostics)
		Expect(diagnosticCount(result.Coverage.Diagnostics, projectmodel.DiagLayerBypassAmbiguousLayer)).To(BeZero(), "got %+v", result.Coverage.Diagnostics)
	})

	It("reports the exceeded deadline once and no ambiguous layer when the wall time is spent", func(ctx SpecContext) {
		result := search(projectmodel.GoBudgets{WallTime: time.Nanosecond})

		Expect(result.Coverage.Complete).To(BeFalse())
		Expect(diagnosticCount(result.Coverage.Diagnostics, projectmodel.DiagLayerBypassBudgetExceeded)).To(Equal(1), "got %+v", result.Coverage.Diagnostics)
		Expect(diagnosticCount(result.Coverage.Diagnostics, projectmodel.DiagLayerBypassAmbiguousLayer)).To(BeZero(), "got %+v", result.Coverage.Diagnostics)
	}, SpecTimeout(20*time.Second))

	It("reports the incomplete root and no ambiguous layer when the file budget stops the discovery", func() {
		result := search(projectmodel.GoBudgets{MaxWalkEntries: 1})

		Expect(result.Coverage.Complete).To(BeFalse())
		Expect(diagnosticCount(result.Coverage.Diagnostics, projectmodel.DiagLayerBypassAmbiguousLayer)).To(BeZero(), "got %+v", result.Coverage.Diagnostics)
	})
})
