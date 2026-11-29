package evalmanifest_test

import (
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalmanifest"
)

var _ = Describe("a row's language (#782)", func() {
	rowIn := func(id, language string) string {
		return row(id, "fire", `"language":"`+language+`"`)
	}

	It("lets a row omit its language when the manifest holds exactly one", func() {
		_, err := evalmanifest.Parse([]byte(manifestOf(`["typescript"]`, row("r1", "fire"))))

		Expect(err).NotTo(HaveOccurred())
	})

	It("requires a row to name its language when the manifest holds more than one", func() {
		_, err := evalmanifest.Parse([]byte(manifestOf(`["go","typescript"]`, row("r1", "fire"), rowIn("r2", "go"))))

		problems := problemsOf(err)
		Expect(problems).To(ContainElement(haveProblem("r1", "language")))
		Expect(problems).NotTo(ContainElement(HaveField("Row", "r2")))
	})

	It("rejects a row language the manifest does not list, and a language Coach has no analyzer for", func() {
		_, err := evalmanifest.Parse([]byte(manifestOf(`["go"]`, rowIn("r1", "typescript"), rowIn("r2", "ruby"))))

		problems := problemsOf(err)
		Expect(problems).To(ContainElement(haveProblem("r1", "language")))
		Expect(problems).To(ContainElement(haveProblem("r2", "language")))
	})

	It("rejects a manifest with no language, and one that lists a language Coach has no analyzer for", func() {
		_, err := evalmanifest.Parse([]byte(manifestOf(`[]`, row("r1", "fire"))))
		Expect(problemsOf(err)).To(ContainElement(HaveField("Field", "language")))

		_, err = evalmanifest.Parse([]byte(manifestOf(`["cobol"]`, row("r1", "fire"))))
		Expect(problemsOf(err)).To(ContainElement(HaveField("Field", "language")))
	})
})

var _ = Describe("rows that grade the same place differently (#782)", func() {
	It("accepts two fire rows for two subjects, each graded as its own, with no silent row beside them", func() {
		_, err := parseRows(
			row("collect", "fire", `"subject":"collect:out","scope":"function","confidence":"low",`+definitionBasis),
			row("collect-and-return", "fire", `"subject":"collectAndReturn:out","scope":"function","confidence":"medium",`+definitionBasis),
		)

		Expect(err).NotTo(HaveOccurred())
	})

	It("rejects two rows that name the same (rule, path, subject, lines), since a join could not tell them apart", func() {
		same := func(id string) string {
			return `{"row_id":"` + id + `","rule_id":"state.hidden_input_mutation","expect":"fire","path":"src/a.ts","subject":"collect:out","lines":[3,3]}`
		}

		_, err := parseRows(same("a"), same("b"))

		Expect(problemsOf(err)).To(ContainElement(haveProblem("b", "subject")))
	})

	It("accepts two rules at one place, since the rule is part of the key", func() {
		_, err := parseRows(
			`{"row_id":"a","rule_id":"x.y","expect":"fire","path":"p","subject":"f"}`,
			`{"row_id":"b","rule_id":"x.z","expect":"fire","path":"p","subject":"f"}`,
		)

		Expect(err).NotTo(HaveOccurred())
	})

	It("accepts the same place on different lines, or a different subject", func() {
		_, err := parseRows(
			`{"row_id":"a","rule_id":"x.y","expect":"fire","path":"p","subject":"f","lines":[3,3]}`,
			`{"row_id":"b","rule_id":"x.y","expect":"fire","path":"p","subject":"f","lines":[9,9]}`,
			`{"row_id":"c","rule_id":"x.y","expect":"fire","path":"p","subject":"g","lines":[3,3]}`,
		)

		Expect(err).NotTo(HaveOccurred())
	})
})

// importsOfProduction lists, per non-test file of the package, the paths it imports.
func importsOfProduction() map[string][]string {
	GinkgoHelper()
	files, err := filepath.Glob("*.go")
	Expect(err).NotTo(HaveOccurred())
	Expect(files).NotTo(BeEmpty())

	imports := map[string][]string{}
	for _, file := range slices.DeleteFunc(files, func(name string) bool { return strings.HasSuffix(name, "_test.go") }) {
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ImportsOnly)
		Expect(err).NotTo(HaveOccurred())
		for _, spec := range parsed.Imports {
			imports[file] = append(imports[file], strings.Trim(spec.Path.Value, `"`))
		}
	}
	return imports
}

func importedBy(imports map[string][]string, forbidden func(string) bool) []string {
	var found []string
	for file, paths := range imports {
		for _, path := range slices.DeleteFunc(slices.Clone(paths), func(path string) bool { return !forbidden(path) }) {
			found = append(found, file+" imports "+path)
		}
	}
	return found
}

var _ = Describe("the package's independence from Coach (design section 6, item 5)", func() {
	It("imports nothing of coach's own packages, so no expectation can be read from what Coach reports", func() {
		coachs := func(path string) bool {
			return strings.HasPrefix(path, "github.com/lousy-agents/coach/") && !strings.HasPrefix(path, "github.com/lousy-agents/coach/eval/")
		}

		Expect(importedBy(importsOfProduction(), coachs)).To(BeEmpty())
	})

	It("is a leaf: nothing in the package reads a file or runs a program", func() {
		touchesTheSystem := func(path string) bool { return path == "os" || path == "os/exec" || path == "io/ioutil" }

		Expect(importedBy(importsOfProduction(), touchesTheSystem)).To(BeEmpty())
	})
})
