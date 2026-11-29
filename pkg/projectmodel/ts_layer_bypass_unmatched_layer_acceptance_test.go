package projectmodel_test

import (
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/projectmodel"
)

var _ = Describe("the TypeScript layer-bypass search names why a required layer could not be applied", func() {
	build := func(layer projectmodel.BypassLayer) projectmodel.LayerBypassResult {
		result, err := projectmodel.BuildTypeScriptLayerBypass(context.Background(), tsLayerBypassSnapshot(), testMeta(), sidecarOptsWithMode("layer_bypass_direct"), layer)
		Expect(err).NotTo(HaveOccurred())
		return result
	}

	It("adds a diagnostic naming the required layer, and no ambiguous-layer one, when its prefixes match no file", func() {
		result := build(projectmodel.BypassLayer{Name: "service", Prefixes: []string{"nonexistent_service_dir"}})

		Expect(result.Coverage.Diagnostics).To(ContainElement(And(
			HaveField("Code", projectmodel.DiagLayerBypassRequiredLayerUnmatched),
			HaveField("Message", And(ContainSubstring(`required_layer "service"`), ContainSubstring("no file under its prefixes"), Not(ContainSubstring("package")))),
		)))
		Expect(hasLayerBypassDiagnostic(result.Coverage.Diagnostics, projectmodel.DiagLayerBypassAmbiguousLayer)).To(BeFalse(), "got %+v", result.Coverage.Diagnostics)
	})

	It("does not add it when the required layer matches a file", func() {
		result := build(projectmodel.BypassLayer{Name: "service", Prefixes: []string{"service/inventory.ts"}})

		Expect(hasLayerBypassDiagnostic(result.Coverage.Diagnostics, projectmodel.DiagLayerBypassRequiredLayerUnmatched)).To(BeFalse(), "got %+v", result.Coverage.Diagnostics)
	})

	It("does not add it when the layer matches a file but a node on the path lies outside every layer, which is ambiguous for another reason", func() {
		model := projectmodel.Model{
			Files:             []projectmodel.File{{Path: "service/inventory.ts"}, {Path: "src/handler.ts"}},
			CallFacts:         []projectmodel.CallFact{{From: "file:src/handler.ts#handle", To: "a node whose id names no file"}, {From: "a node whose id names no file", To: "db.query"}},
			ReachabilityFacts: []projectmodel.ReachabilityFact{{Source: "file:src/handler.ts#handle", Sink: "db.query"}},
			Coverage:          projectmodel.Coverage{Complete: true},
		}

		result := projectmodel.BuildTypeScriptLayerBypassFromModel(context.Background(), model, projectmodel.BypassLayer{Name: "service", Prefixes: []string{"service"}})

		Expect(hasLayerBypassDiagnostic(result.Coverage.Diagnostics, projectmodel.DiagLayerBypassAmbiguousLayer)).To(BeTrue(), "got %+v", result.Coverage.Diagnostics)
		Expect(hasLayerBypassDiagnostic(result.Coverage.Diagnostics, projectmodel.DiagLayerBypassRequiredLayerUnmatched)).To(BeFalse(), "got %+v", result.Coverage.Diagnostics)
	})
})

var _ = Describe("BuildTypeScriptLayerBypassFromModel names the one cause that kept the required layer from being applied (#955)", func() {
	model := projectmodel.Model{
		Files:             []projectmodel.File{{Path: "service/inventory.ts"}, {Path: "src/handler.ts"}},
		CallFacts:         []projectmodel.CallFact{{From: "file:src/handler.ts#handle", To: "db.query"}},
		ReachabilityFacts: []projectmodel.ReachabilityFact{{Source: "file:src/handler.ts#handle", Sink: "db.query"}},
		Coverage:          projectmodel.Coverage{Complete: true},
	}
	codes := func(result projectmodel.LayerBypassResult) []string {
		found := []string{}
		for _, diagnostic := range result.Coverage.Diagnostics {
			found = append(found, diagnostic.Code)
		}
		return found
	}
	cancelled := func() context.Context {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		return ctx
	}

	DescribeTable("emits exactly these diagnostics",
		func(ctx context.Context, layer projectmodel.BypassLayer, complete bool, want ...string) {
			result := projectmodel.BuildTypeScriptLayerBypassFromModel(ctx, model, layer)

			Expect(codes(result)).To(ConsistOf(want))
			Expect(result.Coverage.Complete).To(Equal(complete))
		},
		Entry("a layer whose prefix matches no file: the unmatched layer alone", context.Background(),
			projectmodel.BypassLayer{Name: "service", Prefixes: []string{"nonexistent"}}, false,
			projectmodel.DiagLayerBypassRequiredLayerUnmatched),
		Entry("a layer with no prefixes at all: the unmatched layer alone", context.Background(),
			projectmodel.BypassLayer{Name: "service"}, false,
			projectmodel.DiagLayerBypassRequiredLayerUnmatched),
		Entry("an unmatched layer and a deadline that was reached: both, because both happened", cancelled(),
			projectmodel.BypassLayer{Name: "service", Prefixes: []string{"nonexistent"}}, false,
			projectmodel.DiagLayerBypassRequiredLayerUnmatched, projectmodel.DiagLayerBypassBudgetExceeded),
		Entry("a layer that matches a file and a deadline that was reached: the budget alone", cancelled(),
			projectmodel.BypassLayer{Name: "service", Prefixes: []string{"service"}}, false,
			projectmodel.DiagLayerBypassBudgetExceeded),
		Entry("a layer that matches a file, with time to spare: nothing", context.Background(),
			projectmodel.BypassLayer{Name: "service", Prefixes: []string{"service"}}, true),
	)
})
