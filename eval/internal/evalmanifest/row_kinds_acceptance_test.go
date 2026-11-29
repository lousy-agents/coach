package evalmanifest_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalmanifest"
)

var _ = Describe("a manifest's row kinds (#782, design section 11)", func() {
	DescribeTable("accepts each of the four kinds",
		func(kind string) {
			manifest, err := parseRows(row("r1", kind))

			Expect(err).NotTo(HaveOccurred())
			Expect(manifest.Rows).To(HaveLen(1))
			Expect(string(manifest.Rows[0].Expect)).To(Equal(kind))
		},
		Entry("fire", "fire"),
		Entry("must_not_fire", "must_not_fire"),
		Entry("known_miss", "known_miss"),
		Entry("contested", "contested"),
	)

	DescribeTable("rejects an expect value that is not in the enum, and names the row and the allowed values",
		func(rowJSON string) {
			_, err := parseRows(rowJSON)

			problems := problemsOf(err)
			Expect(problems).To(ContainElement(haveProblem("r1", "expect")))
			Expect(err.Error()).To(And(ContainSubstring("fire"), ContainSubstring("must_not_fire"),
				ContainSubstring("known_miss"), ContainSubstring("contested")))
		},
		Entry("an unknown word", row("r1", "sometimes")),
		Entry("a different case", row("r1", "FIRE")),
		Entry("an empty string", row("r1", "")),
		Entry("a word from another vocabulary", row("r1", "covered")),
		Entry("no expect at all", `{"row_id":"r1","rule_id":"state.hidden_input_mutation","path":"src/r1.ts"}`),
	)

	It("reports every problem of a manifest, not only the first", func() {
		_, err := parseRows(row("r1", "sometimes"), row("r2", "often"), row("r3", "fire"))

		problems := problemsOf(err)
		Expect(problems).To(ContainElement(haveProblem("r1", "expect")))
		Expect(problems).To(ContainElement(haveProblem("r2", "expect")))
		Expect(problems).NotTo(ContainElement(HaveField("Row", "r3")))
	})

	It("lists the four kinds as the package's own enum", func() {
		Expect([]evalmanifest.Expect{evalmanifest.Fire, evalmanifest.MustNotFire, evalmanifest.KnownMiss, evalmanifest.Contested}).
			To(Equal([]evalmanifest.Expect{"fire", "must_not_fire", "known_miss", "contested"}))
	})
})

var _ = Describe("a manifest's other row fields (design section 11)", func() {
	DescribeTable("rejects what the design's enums and shapes do not allow",
		func(field, extra string) {
			_, err := parseRows(row("r1", "fire", extra))

			Expect(problemsOf(err)).To(ContainElement(haveProblem("r1", field)))
		},
		Entry("a row_kind outside the enum", "row_kind", `"row_kind":"decoy"`),
		Entry("a scope outside the enum", "scope", `"scope":"module"`),
		Entry("a seed_method outside the enum", "seed_method", `"seed_method":"guess"`),
		Entry("a function-scope row with no subject", "subject", `"scope":"function"`),
		Entry("a function-scope row whose subject is blank", "subject", `"scope":"function","subject":"  "`),
		Entry("lines that are not a start and an end", "lines", `"lines":[12]`),
		Entry("lines that run backwards", "lines", `"lines":[48,12]`),
		Entry("lines that run backwards by one", "lines", `"lines":[5,4]`),
		Entry("lines with a third number", "lines", `"lines":[1,2,3]`),
		Entry("lines that start before line 1", "lines", `"lines":[0,3]`),
		Entry("a twin_of that names no row", "twin_of", `"twin_of":"nowhere"`),
		Entry("a row that is its own twin", "twin_of", `"row_kind":"twin","twin_of":"r1"`),
		Entry("a twin row that is the twin of nothing", "twin_of", `"row_kind":"twin"`),
	)

	DescribeTable("accepts the design's values",
		func(extra string) {
			_, err := parseRows(row("r1", "fire", extra))

			Expect(err).NotTo(HaveOccurred())
		},
		Entry("a seeded function row with lines", `"row_kind":"seeded","scope":"function","subject":"collect:out","lines":[12,48],"seed_method":"mutation"`),
		Entry("a file row with a null subject", `"scope":"file","subject":null`),
		Entry("an edge row", `"row_kind":"edge_forbidden"`),
	)

	It("accepts a twin that names another row of the same manifest", func() {
		_, err := parseRows(row("seed", "fire"), row("near", "must_not_fire", `"row_kind":"twin","twin_of":"seed"`))

		Expect(err).NotTo(HaveOccurred())
	})

	It("requires a row_id, a rule_id and a path, and a row_id used once", func() {
		_, err := parseRows(`{"expect":"fire"}`, row("dup", "fire"), `{"row_id":"dup","rule_id":"x.y","expect":"fire","path":"p"}`)

		problems := problemsOf(err)
		Expect(problems).To(ContainElement(HaveField("Field", "row_id")))
		Expect(problems).To(ContainElement(HaveField("Field", "rule_id")))
		Expect(problems).To(ContainElement(HaveField("Field", "path")))
		Expect(problems).To(ContainElement(haveProblem("dup", "row_id")))
	})

	It("refuses a manifest that is not schema version 1, and a row with a field it does not know", func() {
		_, err := evalmanifest.Parse([]byte(`{"schema_version":"2","language":["go"],"rows":[]}`))
		Expect(problemsOf(err)).To(ContainElement(HaveField("Field", "schema_version")))

		_, err = parseRows(row("r1", "fire", `"colour":"red"`))
		Expect(err).To(MatchError(ContainSubstring("colour")))
	})

	It("leaves the rest of a fixture's manifest to the parts that read it", func() {
		manifest, err := evalmanifest.Parse([]byte(`{"schema_version":"1","id":"x","kind":"detection_fixture","language":["go"],"source":{"sha":"abc"},"rows":[` + row("r1", "fire") + `]}`))

		Expect(err).NotTo(HaveOccurred())
		Expect(manifest.Rows).To(HaveLen(1))
	})
})
