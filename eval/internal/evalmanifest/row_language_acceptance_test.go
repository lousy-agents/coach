package evalmanifest_test

import (
	"go/parser"
	"go/token"
	"path/filepath"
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

	It("accepts the same place on different lines, or a different subject", func() {
		_, err := parseRows(
			`{"row_id":"a","rule_id":"x.y","expect":"fire","path":"p","subject":"f","lines":[3,3]}`,
			`{"row_id":"b","rule_id":"x.y","expect":"fire","path":"p","subject":"f","lines":[9,9]}`,
			`{"row_id":"c","rule_id":"x.y","expect":"fire","path":"p","subject":"g","lines":[3,3]}`,
		)

		Expect(err).NotTo(HaveOccurred())
	})
})

var _ = Describe("the package's independence from Coach (design section 6, item 5)", func() {
	It("imports nothing of coach's own packages, so no expectation can be read from what Coach reports", func() {
		files, err := filepath.Glob("*.go")
		Expect(err).NotTo(HaveOccurred())
		Expect(files).NotTo(BeEmpty())

		for _, file := range files {
			if strings.HasSuffix(file, "_test.go") {
				continue
			}
			parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ImportsOnly)
			Expect(err).NotTo(HaveOccurred())
			for _, spec := range parsed.Imports {
				path := strings.Trim(spec.Path.Value, `"`)
				Expect(path).NotTo(HavePrefix("github.com/lousy-agents/coach/pkg"), "%s imports %s", file, path)
				Expect(path).NotTo(HavePrefix("github.com/lousy-agents/coach/internal"), "%s imports %s", file, path)
				Expect(path).NotTo(HavePrefix("github.com/lousy-agents/coach/cmd"), "%s imports %s", file, path)
			}
		}
	})

	It("is a leaf: nothing in the package reads a file or runs a program", func() {
		files, err := filepath.Glob("*.go")
		Expect(err).NotTo(HaveOccurred())
		for _, file := range files {
			if strings.HasSuffix(file, "_test.go") {
				continue
			}
			parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ImportsOnly)
			Expect(err).NotTo(HaveOccurred())
			for _, spec := range parsed.Imports {
				path := strings.Trim(spec.Path.Value, `"`)
				Expect(path).NotTo(Or(Equal("os"), Equal("os/exec"), Equal("io/ioutil")), "%s imports %s", file, path)
			}
		}
	})
})
