package doctor_test

import (
	"go/doc"
	"regexp"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("the package doc a developer reads on pkg.go.dev (Story 9)", func() {
	var text string

	BeforeEach(func() {
		pkg, _ := packageDoc()
		text = pkg.Doc
	})

	It("says in its first sentence that it checks AI coding agent setup, and names the three files (AC-9.1)", func() {
		first := new(doc.Package).Synopsis(text)

		Expect(first).To(ContainSubstring("AI coding agent setup"))
		Expect(first).To(ContainSubstring("CLAUDE.md"))
		Expect(first).To(ContainSubstring("AGENTS.md"))
		Expect(first).To(ContainSubstring(".github/copilot-instructions.md"))
	})

	It("names every built-in rule, and no rule the library does not have (AC-9.3)", func() {
		Expect(ruleIDsIn(text)).To(ConsistOf(builtinRuleIDs()))
	})

	It("says of exactly the rules that block that they are blocking, and where one is not", func() {
		blockingSentence := regexp.MustCompile(`\. Blocking(?:, except for [^.]+)?\.$`)
		for _, rule := range builtinRules() {
			Expect(blockingSentence.MatchString(ruleItem(text, rule.ID))).To(Equal(*rule.Blocking), rule.ID)
		}
	})

	It("holds no label of this project's own records in what go doc shows", func() {
		pkg, fset := packageDoc()

		Expect(exportedDocs(pkg, fset)).To(ContainSubstring("MaxRelatedLocations is how many"))
		Expect(exportedDocs(pkg, fset)).NotTo(MatchRegexp(internalLabel))
	})

	It("gives the depth to which Claude Code follows imports", func() {
		spec, err := doctor.BuiltinSpec()
		Expect(err).NotTo(HaveOccurred())
		Expect(spec.Limits.MaxImportHops).To(Equal(4))

		Expect(ruleItem(text, "doctor/too-deep-claude-import")).To(ContainSubstring("four levels"))
	})

	It("has no glossary entry the table below does not hold", func() {
		Expect(glossaryTerms(text)).To(HaveLen(27))
	})

	DescribeTable("explains, in the glossary, a report term that is not plain English (AC-9.3)", func(term string) {
		Expect(glossaryTerms(text)).To(HaveKeyWithValue(term, Not(BeEmpty())))
	},
		Entry(nil, "applyTo"),
		Entry(nil, "paths"),
		Entry(nil, "confidence"),
		Entry(nil, "hard import"),
		Entry(nil, "in use"),
		Entry(nil, "link facts"),
		Entry(nil, "overlay"),
		Entry(nil, "scoped run"),
		Entry(nil, "admitted file"),
		Entry(nil, "agent file"),
		Entry(nil, "basis"),
		Entry(nil, "blocking"),
		Entry(nil, "complete"),
		Entry(nil, "edge"),
		Entry(nil, "evidence"),
		Entry(nil, "external import"),
		Entry(nil, "facts"),
		Entry(nil, "finding"),
		Entry(nil, "fingerprint"),
		Entry(nil, "harness"),
		Entry(nil, "hop"),
		Entry(nil, "instruction file"),
		Entry(nil, "memory file"),
		Entry(nil, "notice"),
		Entry(nil, "scope"),
		Entry(nil, "spec version"),
		Entry(nil, "subject"),
	)

	It("says that a run cannot yet be limited to some paths, as Run's refusal of Input.Paths does (Task 12)", func() {
		_, err := doctor.Run(GinkgoT().Context(), doctor.Input{FS: fstest.MapFS{}, Paths: []string{"CLAUDE.md"}})

		Expect(err).To(MatchError(doctor.ErrInvalidInput))
		Expect(strings.Join(strings.Fields(text), " ")).To(ContainSubstring("Run refuses Input.Paths"))
	})
})
