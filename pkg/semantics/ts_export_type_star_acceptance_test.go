package semantics_test

import (
	"context"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/semantics"
)

// `export type * from 'm'` and `export type * as ns from 'm'` are valid TypeScript 5.0 that the upstream grammar
// rejects (GitHub issue #1198): Prisma's prisma-client generator writes them, as do the sources of Next.js, Astro and
// Vite. These rows state what a user sees: the file parses, every location comes from its own bytes, and a malformed
// variant or a genuine syntax error elsewhere is still reported.

func analyzeExportTypeStar(language semantics.Language, source string) (*semantics.Result, error) {
	path := "src/index.ts"
	if language == semantics.LanguageTSX {
		path = "src/index.tsx"
	}
	return mustAnalyzer().AnalyzeBytes(context.Background(), semantics.FileInput{Path: path, Language: language, Content: []byte(source)})
}

var _ = Describe("A TypeScript or TSX file with an `export type *` re-export (GitHub issue #1198)", func() {
	languages := []semantics.Language{semantics.LanguageTypeScript, semantics.LanguageTSX}

	DescribeTable("parses, in .ts and .tsx alike",
		func(source string) {
			for _, language := range languages {
				result, err := analyzeExportTypeStar(language, source)
				Expect(err).NotTo(HaveOccurred(), "%s", language)
				Expect(result.ParseStatus).To(Equal(semantics.ParseStatus("ok")), "%s: %+v", language, result.SyntaxErrors)
			}
		},
		Entry("export type * from, double quotes", "export type * from \"./models\";\n"),
		Entry("export type * from, single quotes", "export type * from './models';\n"),
		Entry("export type * as ns from", "export type * as Prisma from \"./prismaNamespace\";\n"),
		Entry("several, with an import and a value export", "import { a } from \"./a\";\nexport type * from \"./m\";\nexport type * as ns from \"./n\";\nexport const b = a;\n"),
		Entry("no semicolon", "export type * from \"./m\"\nexport const b = 1\n"),
		Entry("a comment between the keywords", "export /* note */ type * from \"./m\";\n"),
		Entry("no space after the keyword", "export type*from\"./m\";\n"),
		Entry("a comment right after the keyword", "export type/*c*/* from \"./m\";\n"),
		Entry("beside an ambient module declaration", "declare module \"x\" {\n  export const y: number;\n}\nexport type * from \"./m\";\n"),
	)

	It("reports exactly what the same file reports with the keyword written as spaces, so nothing after it moves", func() {
		after := "\nexport function mutate(list: string[]) {\n  list.push(\"x\");\n}\n"
		for _, language := range languages {
			withType, err := analyzeExportTypeStar(language, "export type * from \"./m\";\n"+after)
			Expect(err).NotTo(HaveOccurred())
			blanked, err := analyzeExportTypeStar(language, "export      * from \"./m\";\n"+after)
			Expect(err).NotTo(HaveOccurred())
			Expect(withType.Findings).NotTo(BeEmpty(), "%s: the mutation after the re-export is found", language)
			Expect(withType).To(Equal(blanked), "%s", language)
		}
	})

	DescribeTable("a malformed variant is still a syntax error, in .ts and .tsx alike",
		func(source string) {
			for _, language := range languages {
				result, err := analyzeExportTypeStar(language, source)
				Expect(err).To(HaveOccurred(), "%s", language)
				Expect(result.ParseStatus).To(Equal(semantics.ParseStatus("syntax_errors")), "%s", language)
			}
		},
		Entry("no from clause", "export type *;\n"),
		Entry("from with no module", "export type * from;\n"),
		Entry("a misspelt keyword", "export typo * from 'm';\n"),
		Entry("text after the module", "export type * from 'm' extra;\n"),
		Entry("as with no name", "export type * as from 'm';\n"),
		Entry("the keyword twice", "export type type * from 'm';\n"),
		Entry("another word in place of the keyword", "export foo * from 'm';\n"),
	)

	It("parses a TSX file that needs both recoveries Coach carries: an `export type *` and an ampersand in a JSX attribute string", func() {
		source := "export type * from \"./m\";\n\nexport default function Page() {\n  return <a href=\"/?a=1&b=2\">x</a>;\n}\n"
		result, err := analyzeExportTypeStar(semantics.LanguageTSX, source)
		Expect(err).NotTo(HaveOccurred())
		Expect(result.ParseStatus).To(Equal(semantics.ParseStatus("ok")))
		Expect(result.CognitiveComplexity).To(HaveLen(1))
	})

	It("still reports a genuine syntax error elsewhere in the file, with the original parse's issue at the keyword among them", func() {
		source := "export type * from \"./m\";\nexport const broken = ;\n"
		for _, language := range languages {
			result, err := analyzeExportTypeStar(language, source)
			Expect(err).To(HaveOccurred(), "%s", language)
			Expect(result.ParseStatus).To(Equal(semantics.ParseStatus("syntax_errors")), "%s", language)
			keyword := uint(strings.Index(source, "type"))
			var starts []uint
			for _, issue := range result.SyntaxErrors {
				starts = append(starts, issue.Location.StartByte)
			}
			Expect(starts).To(ContainElement(keyword), "%s: the issues of the original parse: %+v", language, result.SyntaxErrors)
		}
	})
})
