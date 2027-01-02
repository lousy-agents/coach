package semantics_test

import (
	"bytes"
	"context"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/semantics"
)

// analyzeSource runs a default Analyzer over content as lang.
func analyzeSource(lang semantics.Language, content string) (*semantics.Result, error) {
	return mustAnalyzer().AnalyzeBytes(context.Background(), semantics.FileInput{Language: lang, Content: []byte(content)})
}

var _ = Describe("a TypeScript or TSX source holding a NUL character (NUL-1, coach#1640)", func() {
	const after = "import after from './after';\n"

	DescribeTable("NUL-1: is analysed when every NUL is in a literal or a comment, and the imports after it are read",
		func(lang semantics.Language, source string) {
			result, err := analyzeSource(lang, source+after)

			Expect(err).NotTo(HaveOccurred())
			Expect(result.ParseStatus).To(Equal(semantics.ParseStatus("ok")))
			Expect(result.Imports).To(HaveLen(1))
			Expect(result.Imports[0].Path).To(Equal("./after"))
		},
		Entry("double-quoted string, .ts", semantics.LanguageTypeScript, "export const s = [\"a\"].join(\"\x00\");\n"),
		Entry("single-quoted string, .ts", semantics.LanguageTypeScript, "export const s = 'a\x00b';\n"),
		Entry("after a backslash in a double-quoted string, .ts", semantics.LanguageTypeScript, "export const s = \"a\\\x00b\";\n"),
		Entry("after a backslash in a single-quoted string, .ts", semantics.LanguageTypeScript, "export const s = 'a\\\x00b';\n"),
		Entry("after a backslash in a template string, .ts", semantics.LanguageTypeScript, "export const s = `a\\\x00b`;\n"),
		Entry("template string, .ts", semantics.LanguageTypeScript, "export const s = `a\x00b`;\n"),
		Entry("template literal type, .ts", semantics.LanguageTypeScript, "export type S = `a\x00b`;\n"),
		Entry("regular expression, .ts", semantics.LanguageTypeScript, "export const r = /a\x00b/;\n"),
		Entry("line comment, .ts", semantics.LanguageTypeScript, "// a\x00b\n"),
		Entry("block comment, .ts", semantics.LanguageTypeScript, "/* a\x00b */\n"),
		Entry("string, .tsx", semantics.LanguageTSX, "export const s = \"\x00\";\n"),
		Entry("JSX text, .tsx", semantics.LanguageTSX, "export const C = () => <div>a\x00b</div>;\n"),
		Entry("JSX attribute, .tsx", semantics.LanguageTSX, "export const C = () => <div title=\"a\x00b\" />;\n"),
	)

	It("NUL-1: keeps the NUL in an import path it reports", func() {
		result, err := analyzeSource(semantics.LanguageTypeScript, "import a from './a\x00b';\n")

		Expect(err).NotTo(HaveOccurred())
		Expect(result.Imports).To(HaveLen(1))
		Expect(result.Imports[0].Path).To(Equal("./a\x00b"))
	})

	It("NUL-1: reports a syntax error elsewhere in the file as a syntax error", func() {
		_, err := analyzeSource(semantics.LanguageTypeScript, "export const s = \"\x00\";\nexport const = ;\n")

		Expect(err).To(MatchError(semantics.ErrSyntax))
	})

	DescribeTable("NUL-1: is still refused as binary",
		func(lang semantics.Language, source string) {
			result, err := analyzeSource(lang, source)

			Expect(err).To(MatchError(semantics.ErrBinaryContent))
			Expect(result).To(BeNil())
		},
		Entry("a NUL between statements", semantics.LanguageTypeScript, "export const s = 1;\x00\n"),
		Entry("a NUL in an identifier", semantics.LanguageTSX, "export const s\x00 = 1;\n"),
		Entry("a NUL in a template substitution", semantics.LanguageTypeScript, "export const s = `${ a\x00 }`;\n"),
		Entry("a NUL in code beside one in a string", semantics.LanguageTypeScript, "export const s = \"\x00\";\x00\n"),
		Entry("a file that is not UTF-8", semantics.LanguageTypeScript, "export const s = \"\x00\xff\";\n"),
		Entry("an MPEG transport stream, which shares the .ts extension", semantics.LanguageTypeScript, "G@\x00\x10\x00\x00\xb0\x0d\x00\x01\xc1\x00\x00"+strings.Repeat("\xff", 160)),
		Entry("UTF-16 text", semantics.LanguageTypeScript, string(bytes.ReplaceAll([]byte("e.x.p."), []byte("."), []byte{0}))),
		Entry("more than 1024 NULs, all in a string", semantics.LanguageTypeScript, "export const s = \""+strings.Repeat("\x00", 1025)+"\";\n"),
		Entry("a NUL in a Go string", semantics.LanguageGo, "package main\n\nconst s = \"\x00\"\n"),
	)

	It("NUL-1: analyses a file with exactly 1024 NULs in a string", func() {
		_, err := analyzeSource(semantics.LanguageTypeScript, "export const s = \""+strings.Repeat("\x00", 1024)+"\";\n")

		Expect(err).NotTo(HaveOccurred())
	})
})
