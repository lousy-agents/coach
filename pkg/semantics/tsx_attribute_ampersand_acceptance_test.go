package semantics_test

import (
	"context"
	"encoding/json"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/semantics"
)

// The TSX grammar Coach parses with rejects an ampersand followed by a letter, or one that ends the string, inside a
// JSX attribute string, although tsc accepts every such file (GitHub issue #1082: the stock create-next-app page.tsx is
// one). These rows state what a user sees: the file parses and is analysed, with every location from its own bytes, and
// a genuine syntax error is still reported. The shapes were checked against tsc 7.0.2 and against the upstream grammar.
const createNextAppPageTSX = `import Image from "next/image";

export default function Home() {
  return (
    <div className="flex flex-col flex-1 items-center justify-center bg-zinc-50 font-sans dark:bg-black">
      <main className="flex flex-1 w-full max-w-3xl flex-col items-center justify-between py-32 px-16 bg-white dark:bg-black sm:items-start">
        <Image
          className="dark:invert h-5 w-[100px]"
          src="/next.svg"
          alt="Next.js logo"
          width={100}
          height={20}
          priority
        />
        <div className="flex flex-col items-center gap-6 text-center sm:items-start sm:text-left">
          <h1 className="max-w-xs text-3xl font-semibold leading-10 tracking-tight text-black dark:text-zinc-50">
            To get started, edit the{" "}
            <code className="rounded bg-black/[.06] px-1.5 py-0.5 font-mono text-[0.9em] dark:bg-white/[.08]">
              page.tsx
            </code>{" "}
            file.
          </h1>
          <p className="max-w-md text-lg leading-8 text-zinc-600 dark:text-zinc-400">
            Looking for a starting point or more instructions? Head over to{" "}
            <a
              href="https://vercel.com/templates?framework=next.js&utm_source=create-next-app&utm_medium=appdir-template-tw&utm_campaign=create-next-app"
              className="font-medium text-zinc-950 dark:text-zinc-50"
            >
              Templates
            </a>{" "}
            or the{" "}
            <a
              href="https://nextjs.org/learn?utm_source=create-next-app&utm_medium=appdir-template-tw&utm_campaign=create-next-app"
              className="font-medium text-zinc-950 dark:text-zinc-50"
            >
              Learning
            </a>{" "}
            center.
          </p>
        </div>
        <div className="flex flex-col gap-4 text-base font-medium sm:flex-row">
          <a
            className="flex h-12 w-full items-center justify-center gap-2 rounded-full bg-foreground px-5 text-background transition-colors hover:bg-[#383838] dark:hover:bg-[#ccc] md:w-[158px]"
            href="https://vercel.com/new?utm_source=create-next-app&utm_medium=appdir-template-tw&utm_campaign=create-next-app"
            target="_blank"
            rel="noopener noreferrer"
          >
            <Image
              className="dark:invert h-[14px] w-4"
              src="/vercel.svg"
              alt="Vercel logomark"
              width={16}
              height={14}
            />
            Deploy Now
          </a>
          <a
            className="flex h-12 w-full items-center justify-center rounded-full border border-solid border-black/[.08] px-5 transition-colors hover:border-transparent hover:bg-black/[.04] dark:border-white/[.145] dark:hover:bg-[#1a1a1a] md:w-[158px]"
            href="https://nextjs.org/docs?utm_source=create-next-app&utm_medium=appdir-template-tw&utm_campaign=create-next-app"
            target="_blank"
            rel="noopener noreferrer"
          >
            Documentation
          </a>
        </div>
      </main>
    </div>
  );
}
`

func analyzeAmpersandTSX(source string) (*semantics.Result, error) {
	return mustAnalyzer().AnalyzeBytes(context.Background(), semantics.FileInput{Path: "app/page.tsx", Language: semantics.LanguageTSX, Content: []byte(source)})
}

func tsxWithAmpersandAttribute(attribute string) string {
	return "import Image from \"next/image\";\n\nexport default function Page() {\n  return <a " + attribute + " id=\"q\">x</a>;\n}\n"
}

var _ = Describe("A TSX file whose JSX attribute string holds an ampersand the upstream grammar rejects (GitHub issue #1082)", func() {
	It("analyses the stock create-next-app page.tsx: no syntax error, and its imports and functions are found", func() {
		result, err := analyzeAmpersandTSX(createNextAppPageTSX)

		Expect(err).NotTo(HaveOccurred())
		Expect(result.ParseStatus).To(Equal(semantics.ParseStatus("ok")))
		Expect(result.SyntaxErrors).To(BeEmpty())
		Expect(result.Imports).To(HaveLen(1))
		Expect(result.Imports[0].Path).To(Equal("next/image"))
		Expect(result.CognitiveComplexity).To(HaveLen(1))
		Expect(result.CognitiveComplexity[0].Name).To(Equal("Home"))
	})

	DescribeTable("a string that the upstream grammar rejects parses, whatever the quote",
		func(attribute string) {
			result, err := analyzeAmpersandTSX(tsxWithAmpersandAttribute(attribute))

			Expect(err).NotTo(HaveOccurred())
			Expect(result.ParseStatus).To(Equal(semantics.ParseStatus("ok")))
		},
		Entry("an ampersand and a letter, double quotes", `href="a&b"`),
		Entry("an ampersand and a letter, single quotes", `href='a&b'`),
		Entry("an ampersand that starts the string", `href="&b"`),
		Entry("a query string", `href="https://x.example/?a=1&b=2&c=3"`),
		Entry("an ampersand that ends the string, double quotes", `href="a&"`),
		Entry("an ampersand that ends the string, single quotes", `href='a&'`),
	)

	DescribeTable("a string the upstream grammar already accepts parses as before",
		func(attribute string) {
			result, err := analyzeAmpersandTSX(tsxWithAmpersandAttribute(attribute))

			Expect(err).NotTo(HaveOccurred())
			Expect(result.ParseStatus).To(Equal(semantics.ParseStatus("ok")))
		},
		Entry("a named entity", `href="a&amp;b"`),
		Entry("a numeric entity", `href="a&#38;b"`),
		Entry("a hexadecimal entity", `href="a&#x26;b"`),
		Entry("an ampersand and a space", `href="a& b"`),
		Entry("an ampersand and a digit", `href="a&1"`),
		Entry("two ampersands", `href="a&&b"`),
		Entry("an ampersand in an expression container", `href={"a&b"}`),
	)

	It("leaves an ampersand in JSX text alone: it parses as before, because the parser already accepts it", func() {
		result, err := analyzeAmpersandTSX("export default function Page() {\n  return <a>a&b</a>;\n}\n")

		Expect(err).NotTo(HaveOccurred())
		Expect(result.ParseStatus).To(Equal(semantics.ParseStatus("ok")))
	})

	It("reports the same locations as the file written without the ampersand, so nothing after the attribute moves", func() {
		after := "\nexport function mutate(list: string[]) {\n  list.push(\"x\");\n}\n"
		withAmpersand, err := analyzeAmpersandTSX(tsxWithAmpersandAttribute(`href="a&b"`) + after)
		Expect(err).NotTo(HaveOccurred())
		without, err := analyzeAmpersandTSX(tsxWithAmpersandAttribute(`href="a_b"`) + after)
		Expect(err).NotTo(HaveOccurred())

		Expect(withAmpersand.Findings).NotTo(BeEmpty(), "the mutation after the attribute is found")
		Expect(withAmpersand).To(Equal(without))
	})

	It("never shows a substituted byte in any output", func() {
		result, err := analyzeAmpersandTSX(tsxWithAmpersandAttribute(`href="Q&Zb"`))
		Expect(err).NotTo(HaveOccurred())

		encoded, marshalErr := json.Marshal(result)

		Expect(marshalErr).NotTo(HaveOccurred())
		Expect(string(encoded)).NotTo(ContainSubstring("Q_Zb"))
		Expect(strings.Contains(string(encoded), "&")).To(BeFalse(), "nothing in the result quotes the attribute: %s", encoded)
	})

	It("lets a rule that reads an attribute string read the original bytes: a tab panel's label keeps its ampersand", func() {
		source := "\"use client\";\n\nexport function TabHost() {\n  return (\n    <div role=\"tabpanel\" aria-label=\"Q&Zb\">\n      a\n    </div>\n  );\n}\n"

		result, err := analyzeAmpersandTSX(source)

		Expect(err).NotTo(HaveOccurred())
		Expect(result.ReactComponents).To(HaveLen(1))
		Expect(result.ReactComponents[0].WorkspaceBranches).To(HaveLen(1))
		Expect(result.ReactComponents[0].WorkspaceBranches[0].Label).To(Equal("Q&Zb"))
	})

	It("keeps the original result for a genuine error: the ampersand's own syntax issue is among those reported, at its own place", func() {
		source := "function App() {\n  const broken = ;\n  return <a href=\"a&b\">x</a>;\n}\n"

		result, err := analyzeAmpersandTSX(source)

		Expect(err).To(HaveOccurred())
		Expect(result.ParseStatus).To(Equal(semantics.ParseStatus("syntax_errors")))
		ampersand := uint(strings.Index(source, "&b"))
		var starts []uint
		for _, issue := range result.SyntaxErrors {
			starts = append(starts, issue.Location.StartByte)
		}
		Expect(starts).To(ContainElement(ampersand), "the issues of the original parse: %+v", result.SyntaxErrors)
	})

	It("leaves a TypeScript file alone: JSX is not valid there, whatever the ampersand", func() {
		result, err := mustAnalyzer().AnalyzeBytes(context.Background(), semantics.FileInput{Path: "page.ts", Language: semantics.LanguageTypeScript, Content: []byte("export const a = <a href=\"a&b\">x</a>;\n")})

		Expect(err).To(HaveOccurred())
		Expect(result.ParseStatus).To(Equal(semantics.ParseStatus("syntax_errors")))
	})

	DescribeTable("a string with spacing around the equals sign parses",
		func(attribute string) {
			result, err := analyzeAmpersandTSX(tsxWithAmpersandAttribute(attribute))

			Expect(err).NotTo(HaveOccurred())
			Expect(result.ParseStatus).To(Equal(semantics.ParseStatus("ok")))
		},
		Entry("spaces", `href = "a&b"`),
		Entry("a line break", "href=\n\"a&b\""),
	)

	It("still reports a genuine syntax error in a file that also holds the ampersand shape", func() {
		source := "export default function Page() {\n  const broken = ;\n  return <a href=\"a&b\">x</a>;\n}\n"

		result, err := analyzeAmpersandTSX(source)

		Expect(err).To(HaveOccurred())
		Expect(result.ParseStatus).To(Equal(semantics.ParseStatus("syntax_errors")))
		Expect(result.SyntaxErrors).NotTo(BeEmpty())
	})
})
