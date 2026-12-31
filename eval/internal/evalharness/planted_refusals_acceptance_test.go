package evalharness_test

import (
	"encoding/json"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalgen"
	"github.com/lousy-agents/coach/eval/internal/evalgen/planted"
)

const minimalModule = "module example.com/small\n\ngo 1.26.0\n"

const twoTextFields = "type Record struct {\n\tID   string\n\tName string\n}\n"

func smallTree(path, source string) map[string][]byte {
	return map[string][]byte{"go.mod": []byte(minimalModule), path: []byte(source)}
}

// editedPolicy is the host tree with one change to its policy.
func editedPolicy(edit func(policy map[string]any)) map[string][]byte {
	GinkgoHelper()
	tree := overlaid(hostProgram(hostCell()).Tree)
	var policy map[string]any
	Expect(json.Unmarshal(tree[plantedClassPolicyPath], &policy)).To(Succeed())
	edit(policy)
	raw, err := json.Marshal(policy)
	Expect(err).NotTo(HaveOccurred())
	tree[plantedClassPolicyPath] = raw
	return tree
}

func forbid(from, to string) func(map[string]any) {
	return func(policy map[string]any) {
		policy["forbidden_imports"] = append(policy["forbidden_imports"].([]any), map[string]any{"from": from, "to": to})
	}
}

func expectRefusal(id string, tree map[string][]byte) {
	GinkgoHelper()
	for seed := range int64(4) {
		plant, err := plantedClass(id).Plant(tree, seed)
		Expect(err).To(MatchError(planted.ErrNoPlace))
		Expect(err).To(MatchError(ContainSubstring(id)))
		Expect(plant).To(Equal(planted.Plant{}))
	}
}

func inEveryFileLocalClass(body func(id string)) []any {
	return []any{
		body,
		Entry("cognitive complexity over the limit", "cognitive_complexity"),
		Entry("a parameter changed behind the caller's back", "parameter_mutation"),
		Entry("check, then act on a file", "check_then_act"),
	}
}

var _ = Describe("a tree with no place for a problem", func() {
	DescribeTable("a file-local class needs an importable record with two text fields, and refuses a tree that lacks one part of that (R6)",
		inEveryFileLocalClass(func(id string) {
			fits := smallTree("record/record.go", "package record\n\n"+twoTextFields)
			_, err := plantedClass(id).Plant(fits, 1)
			Expect(err).NotTo(HaveOccurred(), "each tree below differs from this one in one way")

			withoutModule := overlaid(fits)
			delete(withoutModule, "go.mod")
			expectRefusal(id, withoutModule)
			expectRefusal(id, smallTree("record/record.go", "package record\n\ntype Record struct {\n\tID    string\n\tCount int\n}\n"))
			expectRefusal(id, smallTree("record/record.go", "package record\n\ntype Record struct {\n\tID   string\n\tname string\n}\n"))
			expectRefusal(id, smallTree("record/record.go", "package record\n\n"+strings.Replace(twoTextFields, "Record", "record", 1)))
			expectRefusal(id, smallTree("record/record.go", "package main\n\n"+twoTextFields+"\nfunc main() {}\n"))
			expectRefusal(id, smallTree("record/record_test.go", "package record\n\n"+twoTextFields))
			expectRefusal(id, smallTree("vendor/record/record.go", "package record\n\n"+twoTextFields))
			expectRefusal(id, smallTree("lib/internal/record/record.go", "package record\n\n"+twoTextFields))
			expectRefusal(id, overlaid(fits, map[string][]byte{"record/go.mod": []byte("module example.com/other\n")}))
		})...)

	DescribeTable("a class never declares a name the package already has, in a test file or not, nor replaces a file (R6)",
		inEveryFileLocalClass(func(id string) {
			fits := smallTree("record/record.go", "package record\n\n"+twoTextFields)
			taken, files := "", map[string][]byte{}
			for seed := range int64(32) {
				plant := plantIn(id, fits, seed)
				declaration := "\nfunc " + plant.Problem.Sites[0].Symbol + "() {}\n"
				if !strings.Contains(taken, declaration) {
					taken += declaration
				}
				files[plant.Problem.Sites[0].Path] = []byte("package record\n")
			}

			expectRefusal(id, overlaid(fits, map[string][]byte{"record/taken.go": []byte("package record\n" + taken)}))
			expectRefusal(id, overlaid(fits, map[string][]byte{"record/taken_test.go": []byte("package record\n" + taken)}))
			expectRefusal(id, overlaid(fits, files))
		})...)

	It("reports a file that does not parse as an error of its own, not as a missing place", func() {
		_, err := plantedClass("check_then_act").Plant(smallTree("record/record.go", "package record\n\ntype {"), 1)

		Expect(err).To(MatchError(ContainSubstring("record/record.go")))
		Expect(err).NotTo(MatchError(planted.ErrNoPlace))
	})

	DescribeTable("the forbidden import needs a forbidden pair with a call that also has an allowed way (R6)",
		func(tree func() map[string][]byte) { expectRefusal("forbidden_import", tree()) },
		Entry("no policy file", func() map[string][]byte {
			tree := overlaid(hostProgram(hostCell()).Tree)
			delete(tree, plantedClassPolicyPath)
			return tree
		}),
		Entry("no forbidden pair", func() map[string][]byte {
			return editedPolicy(func(policy map[string]any) { policy["forbidden_imports"] = []any{} })
		}),
		Entry("the only forbidden pair would close an import cycle", func() map[string][]byte {
			return editedPolicy(func(policy map[string]any) {
				policy["forbidden_imports"] = []any{map[string]any{"from": "store", "to": "service"}}
			})
		}),
		Entry("every allowed way is forbidden too", func() map[string][]byte {
			return editedPolicy(func(policy map[string]any) {
				forbid("api", "service")(policy)
				forbid("api", "domain")(policy)
			})
		}),
	)

	DescribeTable("the skipped layer needs a handler, a required layer, and a layer behind it that the handler may import (R6)",
		func(tree func() map[string][]byte) { expectRefusal("skipped_layer", tree()) },
		Entry("no policy file", func() map[string][]byte {
			tree := overlaid(hostProgram(hostCell()).Tree)
			delete(tree, plantedClassPolicyPath)
			return tree
		}),
		Entry("no required layer", func() map[string][]byte {
			return editedPolicy(func(policy map[string]any) { delete(policy, "required_layer") })
		}),
		Entry("no HTTP handler", func() map[string][]byte {
			cell := hostCell()
			cell.Entry = "function"
			return hostProgram(cell).Tree
		}),
		Entry("the handler is in the required layer itself", func() map[string][]byte {
			return editedPolicy(func(policy map[string]any) { policy["required_layer"] = "api" })
		}),
		Entry("only the last layer is behind the required one, and the handler may not import it", func() map[string][]byte {
			cell := hostCell()
			cell.Layers = 3
			return hostProgram(cell).Tree
		}),
		Entry("the only layer it may import is listed before the required one", func() map[string][]byte {
			return editedPolicy(func(policy map[string]any) { policy["required_layer"] = "domain" })
		}),
		Entry("the handler's layer is listed after the required one", func() map[string][]byte {
			return editedPolicy(func(policy map[string]any) {
				layers := policy["layers"].([]any)
				policy["layers"] = append(layers[1:], layers[0])
			})
		}),
		Entry("the layer in between is forbidden to the handler", func() map[string][]byte { return editedPolicy(forbid("api", "domain")) }),
		Entry("the handler may not import the required layer", func() map[string][]byte { return editedPolicy(forbid("api", "service")) }),
		Entry("the required layer may not import the layer in between", func() map[string][]byte { return editedPolicy(forbid("service", "domain")) }),
	)

	It("finds a place for every class but the skipped layer in every tuning-size cell, and for that one wherever a handler and a middle layer exist (R6)", func() {
		for index := 0; index < evalgen.CellCount; index += 7 {
			cell, err := evalgen.CellFromIndex(index)
			Expect(err).NotTo(HaveOccurred())
			tree := hostProgram(cell).Tree
			for _, class := range planted.Classes() {
				_, err := class.Plant(tree, 1)
				if class.ID == "skipped_layer" && (cell.Entry != "http_handler" || cell.Layers == 3) {
					Expect(err).To(MatchError(planted.ErrNoPlace), "%+v", cell)
					continue
				}
				Expect(err).NotTo(HaveOccurred(), "%s in %+v", class.ID, cell)
			}
		}
	})
})
