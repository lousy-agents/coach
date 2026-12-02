package projectmodel_test

import (
	"context"
	"testing/fstest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/projectmodel"
)

var _ = Describe("the sidecar resolves a tsconfig extends target that is not named tsconfig*.json (#1095)", Label("ts-sidecar-integration"), func() {
	var (
		sidecarPath string
		ctx         context.Context
	)

	BeforeEach(func() {
		path, skip := ensureRealTSSidecarBinary()
		if skip != "" {
			Skip(skip)
		}
		sidecarPath = path
		ctx = context.Background()
	})

	When("a tsconfig extends a base named configs/base.json whose include selects only src", func() {
		It("treats only src as program roots, so scripts/s.ts, which tsc does not list, has no import edge", func() {
			snapshot := fstest.MapFS{
				"tsconfig.json": tsconfigJSON(map[string]any{"extends": "./configs/base.json"}),
				"configs/base.json": tsconfigJSON(map[string]any{
					"compilerOptions": map[string]any{"module": "commonjs", "moduleResolution": "node10"},
					"include":         []string{"../src"},
				}),
				"src/a.ts":     file("export const a = 1;\n"),
				"src/b.ts":     file("import { a } from \"./a\";\nconsole.log(a);\n"),
				"scripts/s.ts": file("import { a } from \"../src/a\";\nconsole.log(a);\n"),
			}

			model, err := projectmodel.BuildTypeScriptModelViaSidecar(ctx, snapshot, testMeta(), realSidecarOptions(sidecarPath))
			Expect(err).NotTo(HaveOccurred())
			Expect(model.Coverage.Complete).To(BeTrue(), "%+v", model.Coverage)

			_, controlFound := edgeFromPath(model.ImportEdges, "file:src/b.ts")
			Expect(controlFound).To(BeTrue(), "the positive control: an import from a root produces an edge, got %+v", model.ImportEdges)
			_, found := edgeFromPath(model.ImportEdges, "file:scripts/s.ts")
			Expect(found).To(BeFalse(), "scripts/s.ts is outside the base's include, so it is not a program root: %+v", model.ImportEdges)
		})
	})

	When("a tsconfig extends a base named configs/a.json that extends b.json, which extends a.json again", func() {
		It("returns an incomplete model with a diagnostic instead of hanging on the cycle", func() {
			snapshot := fstest.MapFS{
				"tsconfig.json":  tsconfigJSON(map[string]any{"extends": "./configs/a.json"}),
				"configs/a.json": tsconfigJSON(map[string]any{"extends": "./b.json"}),
				"configs/b.json": tsconfigJSON(map[string]any{"extends": "./a.json"}),
				"src/a.ts":       file("export const a = 1;\n"),
			}

			model, err := projectmodel.BuildTypeScriptModelViaSidecar(ctx, snapshot, testMeta(), realSidecarOptions(sidecarPath))
			Expect(err).NotTo(HaveOccurred())
			Expect(model.Coverage.Complete).To(BeFalse(), "a cycle of extends is not a complete read: %+v", model.Coverage)
			Expect(model.Coverage.Diagnostics).NotTo(BeEmpty(), "the cycle is named by a diagnostic: %+v", model.Coverage)
		})
	})
})

func edgeFromPath(edges []projectmodel.ImportEdge, from string) (projectmodel.ImportEdge, bool) {
	for _, edge := range edges {
		if edge.From == from {
			return edge, true
		}
	}
	return projectmodel.ImportEdge{}, false
}

var _ = context.Background
