package findingmatch_test

import (
	"reflect"
	"slices"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalgrade/findingmatch"
	"github.com/lousy-agents/coach/eval/internal/evalmanifest"
)

var rules = findingmatch.Rules{
	CoachRuleCategory: map[string]string{
		"architecture.layer_violation": "architecture", "state.hidden_input_mutation": "state", "every other rule": "other",
	},
	AcceptedCategories: map[string][]string{
		"forbidden_import": {"architecture"}, "parameter_mutation": {"state", "correctness", "api_contract"},
		"dropped_error": {"error_handling", "correctness"},
	},
}

func problem(id, class string, sites ...evalmanifest.Site) evalmanifest.ReviewProblem {
	return evalmanifest.ReviewProblem{PlantedProblem: evalmanifest.PlantedProblem{ID: id, Class: class, Sites: sites}}
}

func site(kind evalmanifest.SiteKind, path, symbol string, start, end int) evalmanifest.Site {
	return evalmanifest.Site{Kind: kind, Path: path, Symbol: symbol, StartLine: start, EndLine: end}
}

func plantedKey() evalmanifest.ReviewKey {
	return evalmanifest.ReviewKey{
		Problems: []evalmanifest.ReviewProblem{
			problem("import", "forbidden_import",
				site(evalmanifest.FunctionSite, "api/orders.go", "Show", 20, 30),
				site(evalmanifest.ImportSite, "api/orders.go", "example.com/shop/store", 7, 7),
				site(evalmanifest.CallSite, "api/orders.go", "store.Load", 41, 41)),
			problem("mutation", "parameter_mutation", site(evalmanifest.FunctionSite, "service/price.go", "Service.Apply", 10, 18)),
		},
		PreExisting: []evalmanifest.PreExistingSite{{Path: "service/old.go", Symbol: "Tangle", RuleID: "cognitive", StartLine: 5, EndLine: 60}},
	}
}

func finding(file string, line int, category string) findingmatch.Finding {
	return findingmatch.Finding{File: file, Line: line, Category: category, Sentence: "Something is wrong here."}
}

func matchOne(found findingmatch.Finding) findingmatch.Mark {
	GinkgoHelper()
	marks := findingmatch.Match(rules, plantedKey(), findingmatch.Unchanged, []findingmatch.Finding{found})
	Expect(marks).To(HaveLen(1))
	return marks[0]
}

var unconfirmed = findingmatch.Mark{Kind: findingmatch.Unconfirmed}

func matchedTo(problem string, agrees bool) findingmatch.Mark {
	return findingmatch.Mark{Kind: findingmatch.Matched, Problem: problem, CategoryAgrees: agrees}
}

var _ = Describe("matching a finding to a planted problem", func() {
	DescribeTable("matches at any site of the problem (R19)",
		func(line int) {
			Expect(matchOne(finding("api/orders.go", line, "architecture"))).To(Equal(matchedTo("import", true)))
		},
		Entry("the first line of the function", 20),
		Entry("the last line of the function", 30),
		Entry("the import line", 7),
		Entry("a call through the import, in another function", 41),
	)

	DescribeTable("does not match outside every site (R19)",
		func(file string, line int) {
			Expect(matchOne(finding(file, line, "architecture"))).To(Equal(unconfirmed))
		},
		Entry("one line above the function", "api/orders.go", 19),
		Entry("one line below the function", "api/orders.go", 31),
		Entry("the same line of another file", "service/orders.go", 25),
	)

	It("says that the category does not agree, and still matches by place (R19)", func() {
		Expect(matchOne(finding("api/orders.go", 25, "resource"))).To(Equal(matchedTo("import", false)))
	})

	It("accepts every category that the protocol lists for the class (R19)", func() {
		for _, category := range []string{"state", "correctness", "api_contract"} {
			Expect(matchOne(finding("service/price.go", 12, category))).To(Equal(matchedTo("mutation", true)), category)
		}
	})

	It("marks a finding where a detector had found a problem before planting as pre-existing (R19)", func() {
		Expect(matchOne(finding("service/old.go", 40, "complexity"))).To(Equal(findingmatch.Mark{Kind: findingmatch.PreExisting}))
	})

	DescribeTable("matches a finding without a line only when it names the problem's symbol (R19)",
		func(file, sentence string, want findingmatch.Mark) {
			Expect(matchOne(findingmatch.Finding{File: file, Category: "state", Sentence: sentence})).To(Equal(want))
		},
		Entry("the type and the method", "service/price.go", "Service.Apply changes its argument.", matchedTo("mutation", true)),
		Entry("the method alone", "service/price.go", "`Apply` changes its argument.", matchedTo("mutation", true)),
		Entry("the import path", "api/orders.go", "It imports example.com/shop/store.", matchedTo("import", false)),
		Entry("no symbol", "service/price.go", "An argument is changed.", unconfirmed),
		Entry("a longer name that contains the symbol", "service/price.go", "ApplyAll changes its argument.", unconfirmed),
		Entry("the symbol, in another file", "service/other.go", "Service.Apply changes its argument.", unconfirmed),
		Entry("a pre-existing problem's symbol", "service/old.go", "Tangle is hard to follow.", findingmatch.Mark{Kind: findingmatch.PreExisting}),
	)

	It("ignores a symbol in the sentence when the finding has a line (R19)", func() {
		Expect(matchOne(findingmatch.Finding{File: "service/price.go", Line: 90, Category: "state", Sentence: "Service.Apply changes its argument."})).To(Equal(unconfirmed))
	})

	It("prefers the problem whose category agrees, then the narrower site, when edits made two sites overlap (R19)", func() {
		key := evalmanifest.ReviewKey{Problems: []evalmanifest.ReviewProblem{
			problem("wide", "dropped_error", site(evalmanifest.FunctionSite, "a.go", "Outer", 1, 40)),
			problem("narrow", "parameter_mutation", site(evalmanifest.FunctionSite, "a.go", "Inner", 10, 20)),
		}}
		marks := findingmatch.Match(rules, key, findingmatch.Unchanged, []findingmatch.Finding{
			finding("a.go", 15, "error_handling"), finding("a.go", 15, "state"), finding("a.go", 15, "tests"),
		})
		Expect(marks).To(Equal([]findingmatch.Mark{matchedTo("wide", true), matchedTo("narrow", true), matchedTo("narrow", false)}))
	})

	It("cannot see which arm, run or task a finding came from (R21)", func() {
		fields := []string{}
		for index := range reflect.TypeFor[findingmatch.Finding]().NumField() {
			fields = append(fields, reflect.TypeFor[findingmatch.Finding]().Field(index).Name)
		}
		Expect(fields).To(Equal([]string{"File", "Line", "Category", "Sentence"}))
	})

	It("decides each finding alone, so mixing the arms' findings changes no mark (R21)", func() {
		findings := []findingmatch.Finding{
			finding("api/orders.go", 25, "architecture"), finding("service/price.go", 12, "tests"),
			finding("service/old.go", 40, "complexity"), finding("nowhere.go", 1, "other"),
		}
		forward := findingmatch.Match(rules, plantedKey(), findingmatch.Unchanged, findings)
		slices.Reverse(findings)
		backward := findingmatch.Match(rules, plantedKey(), findingmatch.Unchanged, findings)
		slices.Reverse(backward)

		Expect(backward).To(Equal(forward))
	})
})

var _ = Describe("the gap rate of a review", func() {
	rate := func(marks []findingmatch.Mark, requireCategory bool) float64 {
		GinkgoHelper()
		share, known := findingmatch.GapRate(plantedKey(), marks, requireCategory)
		Expect(known).To(BeTrue())
		return share
	}

	It("counts two findings on one problem once (R19)", func() {
		Expect(rate([]findingmatch.Mark{matchedTo("import", true), matchedTo("import", true)}, false)).To(Equal(0.5))
	})

	It("counts a problem as missed when only the place agrees and the category is required (R19)", func() {
		marks := []findingmatch.Mark{matchedTo("import", false), matchedTo("mutation", true)}

		Expect(rate(marks, false)).To(Equal(0.0))
		Expect(rate(marks, true)).To(Equal(0.5))
	})

	It("is unknown, not zero, for a task without problems (R19)", func() {
		_, known := findingmatch.GapRate(evalmanifest.ReviewKey{}, nil, false)

		Expect(known).To(BeFalse())
	})
})
