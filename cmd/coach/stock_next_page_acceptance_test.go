package main

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The stock create-next-app app/page.tsx holds four JSX attribute strings whose ampersands the upstream tsx grammar
// rejects although tsc accepts them (GitHub issue #1082). Since a first-party source Coach's parser rejects makes
// project coverage incomplete (#1085), a scan of a stock Next.js app exits 3 unless the parser's workaround recovers the
// file, so this row is the end-to-end proof that the two changes meet: the file is analysed and the gate stays quiet.
var _ = Describe("A stock create-next-app project is scanned without the gate failing (GitHub issue #1082)", Label("ts-project-backend"), func() {
	const rootPolicy = `{"schema_version":"1","roots":["."]}` + "\n"
	const nextTSConfig = `{"compilerOptions":{"target":"ES2017","lib":["dom","dom.iterable","esnext"],"allowJs":true,"skipLibCheck":true,"strict":true,"noEmit":true,"esModuleInterop":true,"module":"esnext","moduleResolution":"bundler","resolveJsonModule":true,"isolatedModules":true,"jsx":"react-jsx","paths":{"@/*":["./*"]}},"include":["next-env.d.ts","**/*.ts","**/*.tsx"],"exclude":["node_modules"]}` + "\n"
	const layout = "export default function RootLayout({ children }: { children: React.ReactNode }) {\n  return <html lang=\"en\"><body>{children}</body></html>;\n}\n"

	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	It("reads app/page.tsx, so project coverage is complete and --fail-on-incomplete-coverage exits 0", func() {
		page, err := os.ReadFile(filepath.Join("testdata", "create-next-app", "app", "page.tsx"))
		Expect(err).NotTo(HaveOccurred())
		repo := tsRepoWithPolicy(rootPolicy, map[string]string{"tsconfig.json": nextTSConfig, "app/layout.tsx": layout, "app/page.tsx": string(page)})

		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-language", "typescript", "--no-interactive", "--format=json", "--fail-on-incomplete-coverage")

		coverage := decodeCoachReport(stdout).ProjectCoverage
		Expect(coverage).NotTo(BeNil(), "stdout: %.400s", stdout)
		Expect(coverage.Diagnostics).To(BeEmpty(), "no file is named as unparsed or unanalysed: %+v", coverage.Diagnostics)
		Expect(coverage.Complete).To(BeTrue(), "%+v", coverage)
		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
	})
})
