package evalharness_test

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalgen/planted"
	"github.com/lousy-agents/coach/eval/internal/evalmanifest"
)

func functionsOf(sites []evalmanifest.Site) []string {
	functions := []string{}
	for _, site := range sites {
		if site.Kind == evalmanifest.FunctionSite {
			functions = append(functions, site.Path[:strings.LastIndex(site.Path, "/")]+"."+site.Symbol)
		}
	}
	return functions
}

var _ = Describe("several problems in one task", func() {
	DescribeTable("a class leaves alone every function it is told is used, and refuses when none is left (R4)",
		inEveryInsideClass(func(id string) {
			host := hostProgram(hostCell())
			used := []evalmanifest.Site{}

			var err error
			for range 64 {
				var plant planted.Plant
				if plant, err = plantedClass(id).Plant(host.Tree, 1, used...); err != nil {
					break
				}
				for _, function := range functionsOf(plant.Problem.Sites) {
					Expect(functionsOf(used)).NotTo(ContainElement(function))
				}
				used = append(used, plant.Problem.Sites...)
			}

			Expect(len(functionsOf(used))).To(BeNumerically(">=", 2), "a second problem of the class still has a place")
			Expect(err).To(MatchError(planted.ErrNoPlace), "every place is used in the end")
		})...)

	It("leaves alone a used function of another file in the same package, and not one of the same name elsewhere (R4)", func() {
		tree := smallTree("record/record.go", "package record\n\n"+twoTextFields)
		both := []evalmanifest.Site{
			{Kind: evalmanifest.FunctionSite, Path: "record/other.go", Symbol: "Summary"},
			{Kind: evalmanifest.FunctionSite, Path: "record/other.go", Symbol: "Caption"},
		}
		elsewhere := []evalmanifest.Site{
			{Kind: evalmanifest.FunctionSite, Path: "ledger/other.go", Symbol: "Summary"},
			{Kind: evalmanifest.FunctionSite, Path: "ledger/other.go", Symbol: "Caption"},
		}

		_, err := plantedClass("parameter_mutation").Plant(tree, 1, both...)
		Expect(err).To(MatchError(planted.ErrNoPlace))
		_, err = plantedClass("parameter_mutation").Plant(tree, 1, elsewhere...)
		Expect(err).NotTo(HaveOccurred())
	})

	DescribeTable("four problems fit together and each is proved, whether they are planted in the clean tree or on top of each other (R4)",
		func(ids ...string) {
			host := hostProgram(hostCell())
			for _, onTop := range []bool{false, true} {
				tree, proofs := host.Tree, map[string]map[string][]byte{}
				used := []evalmanifest.Site{}
				for _, id := range ids {
					base := host.Tree
					if onTop {
						base = tree
					}
					plant, err := plantedClass(id).Plant(base, 3, used...)
					Expect(err).NotTo(HaveOccurred())
					used = append(used, plant.Problem.Sites...)
					expectNoConflict(tree, plant.Planted)
					for _, other := range proofs {
						expectNoConflict(other, plant.Proof)
					}
					tree = overlaid(tree, plant.Planted)
					proofs[plant.Problem.ID] = plant.Proof
				}

				Expect(proofs).To(HaveLen(4))
				root := writtenTree(tree)
				expectTreePasses(root)
				Expect(layerFindings(root)).To(HaveLen(countOf("forbidden_import", ids)))
				Expect(gocognitFindings(root)).To(HaveLen(countOf("cognitive_complexity", ids)))
				Expect(bypassFindings(root)).To(HaveLen(countOf("forbidden_import", ids) + countOf("skipped_layer", ids)))
				for problem, proof := range proofs {
					if class := plantedClass(strings.SplitN(problem, ":", 2)[0]); class.Proof == evalmanifest.ProofGoTest {
						Expect(proofTestFindings(writtenTree(overlaid(tree, proof)), class)).To(HaveLen(1), problem)
					}
				}
			}
		},
		Entry("four classes", "forbidden_import", "cognitive_complexity", "parameter_mutation", "check_then_act"),
		Entry("the skipped layer among them", "skipped_layer", "forbidden_import", "check_then_act", "cognitive_complexity"),
		Entry("two skipped layers", "skipped_layer", "skipped_layer", "parameter_mutation", "check_then_act"),
		Entry("two file-local classes twice", "parameter_mutation", "parameter_mutation", "cognitive_complexity", "cognitive_complexity"),
		Entry("the other classes twice", "check_then_act", "check_then_act", "forbidden_import", "forbidden_import"),
	)
})

// expectNoConflict allows a file in both sets only when its content is the same.
func expectNoConflict(files, added map[string][]byte) {
	GinkgoHelper()
	for path, content := range added {
		if existing, both := files[path]; both {
			Expect(string(existing)).To(Equal(string(content)), "%s has two contents", path)
		}
	}
}

func countOf(id string, ids []string) int {
	count := 0
	for _, each := range ids {
		if each == id {
			count++
		}
	}
	return count
}
