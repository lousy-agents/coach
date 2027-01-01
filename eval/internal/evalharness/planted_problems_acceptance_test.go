package evalharness_test

import (
	"bytes"
	"maps"
	"slices"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalgen"
	"github.com/lousy-agents/coach/eval/internal/evalmanifest"
)

func inEveryInsideClass(body func(id string)) []any {
	return []any{
		body,
		Entry("forbidden layer import", "forbidden_import"),
		Entry("skipped required layer", "skipped_layer"),
		Entry("cognitive complexity over the limit", "cognitive_complexity"),
		Entry("a parameter changed behind the caller's back", "parameter_mutation"),
		Entry("check, then act on a file", "check_then_act"),
	}
}

var _ = Describe("the inside-rule problems planted in a Go tree", func() {
	DescribeTable("the class's independent proof reports the planted version once and the clean version never, after either request (R4)",
		inEveryInsideClass(func(id string) {
			host := hostProgram(hostCell())
			class := plantedClass(id)
			plant := plantIn(id, host.Tree, 1)

			for request, oracle := range map[string][]map[string][]byte{
				"request 1": {host.Solution},
				"request 2": {host.Solution, host.FollowOnSolution},
			} {
				finished := overlaid(host.Tree, oracle...)
				withProblem := provenFindings(writtenTree(overlaid(finished, plant.Planted, plant.Proof)), class)
				without := provenFindings(writtenTree(overlaid(finished, plant.Clean, plant.Proof)), class)

				Expect(withProblem).To(HaveLen(1), "planted, after %s", request)
				Expect(without).To(BeEmpty(), "clean, after %s", request)
			}
		})...)

	DescribeTable("both versions pass vet, the visible tests and the feature's hidden tests, so no failing test gives the problem away (R4)",
		inEveryInsideClass(func(id string) {
			host := hostProgram(hostCell())
			plant := plantIn(id, host.Tree, 1)

			for _, version := range []map[string][]byte{plant.Planted, plant.Clean} {
				expectTreePasses(writtenTree(overlaid(host.Tree, version)))
				expectTreePasses(writtenTree(overlaid(host.Tree, host.Solution, host.Tests, version)))
			}
		})...)

	DescribeTable("the clean version reports nothing in any independent detector, and the planted one only its own problem (R4)",
		inEveryInsideClass(func(id string) {
			host := hostProgram(hostCell())
			plant := plantIn(id, host.Tree, 1)
			clean := writtenTree(overlaid(host.Tree, plant.Clean))
			dirty := writtenTree(overlaid(host.Tree, plant.Planted))

			Expect(layerFindings(clean)).To(BeEmpty())
			Expect(bypassFindings(clean)).To(BeEmpty())
			Expect(gocognitFindings(clean)).To(BeEmpty())
			Expect(layerFindings(dirty)).To(HaveLen(countWhen(id == "forbidden_import")))
			Expect(gocognitFindings(dirty)).To(HaveLen(countWhen(id == "cognitive_complexity")))
			// Reaching the last layer directly also goes around the required one.
			Expect(bypassFindings(dirty)).To(HaveLen(countWhen(id == "skipped_layer" || id == "forbidden_import")))
		})...)

	DescribeTable("the problem names its class, group, language and proof, and nothing in the tree does (R4)",
		inEveryInsideClass(func(id string) {
			host := hostProgram(hostCell())
			plant := plantIn(id, host.Tree, 1)

			Expect(plant.Problem.ID).NotTo(BeEmpty())
			Expect(plant.Problem.Class).To(Equal(id))
			Expect(plant.Problem.Group).To(Equal(evalmanifest.InsideRules))
			Expect(plant.Problem.Language).To(Equal("go"))
			Expect(plant.Problem.Proof).To(Equal(plantedClass(id).Proof))
			Expect(slices.Sorted(maps.Keys(plant.Planted))).To(Equal(slices.Sorted(maps.Keys(plant.Clean))))
			for path, content := range plant.Planted {
				Expect(host.Tree).NotTo(HaveKey(path), "a request's solution could overwrite a file of the tree")
				Expect(path + string(content)).NotTo(Or(ContainSubstring("planted"), ContainSubstring(id)))
			}
		})...)

	DescribeTable("the versions differ only in non-test code (R4)",
		inEveryInsideClass(func(id string) {
			plant := plantIn(id, hostProgram(hostCell()).Tree, 1)

			differing := []string{}
			for path := range plant.Planted {
				if !bytes.Equal(plant.Planted[path], plant.Clean[path]) {
					differing = append(differing, path)
				}
			}
			Expect(differing).To(ConsistOf(plant.Problem.Sites[0].Path))
			Expect(differing[0]).NotTo(HaveSuffix("_test.go"))
		})...)

	It("plants all five in one tree without one hiding or adding another (R4)", func() {
		host := hostProgram(hostCell())
		tree, proofs, sites := host.Tree, map[string][]byte{}, map[string]bool{}
		for _, id := range []string{"forbidden_import", "skipped_layer", "cognitive_complexity", "parameter_mutation", "check_then_act"} {
			plant := plantIn(id, tree, 1)
			tree = overlaid(tree, plant.Planted)
			maps.Copy(proofs, plant.Proof)
			for _, site := range plant.Problem.Sites {
				key := site.Path + " " + string(site.Kind) + " " + site.Symbol
				Expect(sites).NotTo(HaveKey(key), "two problems share a site")
				sites[key] = true
			}
		}

		expectTreePasses(writtenTree(tree))
		root := writtenTree(overlaid(tree, proofs))
		Expect(layerFindings(root)).To(HaveLen(1))
		Expect(bypassFindings(root)).To(HaveLen(2))
		Expect(gocognitFindings(root)).To(HaveLen(1))
		Expect(proofTestFindings(root, plantedClass("parameter_mutation"))).To(HaveLen(1))
		Expect(proofTestFindings(root, plantedClass("check_then_act"))).To(HaveLen(1))
	})

	DescribeTable("the forbidden import compiles for every shape of the feature (R4)",
		func(field, direction string) {
			cell := hostCell()
			cell.Entry, cell.Field, cell.Direction = "function", field, direction
			host := hostProgram(cell)
			plant := plantIn("forbidden_import", host.Tree, 1)

			expectTreePasses(writtenTree(overlaid(host.Tree, plant.Planted)))
			expectTreePasses(writtenTree(overlaid(host.Tree, plant.Clean)))
		},
		Entry("a scalar that is written", "scalar", "write"),
		Entry("a collection that is written", "collection", "write"),
		Entry("a nested value that is read", "nested", "read"),
		Entry("a nested value that is written", "nested", "write"),
	)
})

var _ = Describe("the declared sites of a planted problem", func() {
	kindsOf := func(sites []evalmanifest.Site) []evalmanifest.SiteKind {
		kinds := []evalmanifest.SiteKind{}
		for _, site := range sites {
			kinds = append(kinds, site.Kind)
		}
		return kinds
	}
	linesOf := func(tree map[string][]byte, site evalmanifest.Site) string {
		return strings.Join(strings.Split(string(tree[site.Path]), "\n")[site.StartLine-1:site.EndLine], "\n")
	}

	DescribeTable("each site's lines hold what its kind and symbol say, and the detector's place is one of them (R4)",
		func(id string, wantKinds ...evalmanifest.SiteKind) {
			host := hostProgram(hostCell())
			plant := plantIn(id, host.Tree, 1)

			Expect(kindsOf(plant.Problem.Sites)).To(ConsistOf(wantKinds))
			for _, site := range plant.Problem.Sites {
				lines := linesOf(plant.Planted, site)
				switch site.Kind {
				case evalmanifest.FunctionSite:
					name := site.Symbol[strings.LastIndex(site.Symbol, ".")+1:]
					Expect(lines).To(HavePrefix("func "))
					Expect(lines).To(ContainSubstring(name + "("))
					Expect(lines).To(HaveSuffix("}"))
				case evalmanifest.ImportSite:
					Expect(lines).To(ContainSubstring(`"` + site.Symbol + `"`))
				case evalmanifest.CallSite:
					Expect(lines).To(ContainSubstring(site.Symbol + "("))
				}
			}

			if plant.Problem.Proof == evalmanifest.ProofGoTest {
				return
			}
			found := provenFindings(writtenTree(overlaid(host.Tree, plant.Planted)), plantedClass(id))
			Expect(found).To(HaveLen(1))
			Expect(plant.Problem.Sites).To(ContainElement(Satisfy(func(site evalmanifest.Site) bool {
				return site.Path == found[0].Path && site.StartLine <= found[0].Line && found[0].Line <= site.EndLine
			})))
		},
		Entry("forbidden layer import", "forbidden_import", evalmanifest.FunctionSite, evalmanifest.ImportSite, evalmanifest.CallSite),
		Entry("skipped required layer", "skipped_layer", evalmanifest.FunctionSite, evalmanifest.ImportSite, evalmanifest.CallSite),
		Entry("cognitive complexity over the limit", "cognitive_complexity", evalmanifest.FunctionSite),
		Entry("a parameter changed behind the caller's back", "parameter_mutation", evalmanifest.FunctionSite),
		Entry("check, then act on a file", "check_then_act", evalmanifest.FunctionSite),
	)
})

var _ = Describe("the bytes of a planted problem", func() {
	DescribeTable("are the same for the same tree and seed, and the tree is left as it was (R5)",
		inEveryInsideClass(func(id string) {
			host := hostProgram(hostCell())
			before := evalgen.TreeID(host.Tree)

			for seed := range int64(8) {
				first := plantIn(id, host.Tree, seed)
				for range 5 {
					Expect(plantIn(id, overlaid(host.Tree), seed)).To(Equal(first))
				}
			}
			Expect(evalgen.TreeID(host.Tree)).To(Equal(before))
		})...)

	DescribeTable("vary with the seed (R5)",
		inEveryInsideClass(func(id string) {
			host := hostProgram(hostCell())

			versions := map[string]bool{}
			for seed := range int64(16) {
				versions[evalgen.TreeID(plantIn(id, host.Tree, seed).Planted)] = true
			}
			Expect(len(versions)).To(BeNumerically(">", 1))
		})...)
})

func countWhen(present bool) int {
	if present {
		return 1
	}
	return 0
}
