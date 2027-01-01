package main

import (
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The by-type reading of a handler needs the standard library declarations the compiler ships: without them Array, Promise and Function are
// not types, and a value typed by them reads as nothing. These rows declare none of them and run against the compiler a user
// has installed, with the tsconfig a user writes.

const standardLibPrelude = "type Handler = (req: unknown, res: unknown) => void;\n" + unenteredGapNamed +
	"declare function load(): Promise<Handler>;\ndeclare function loadAll(): Promise<Handler[]>;\ndeclare const server: any;\nconst base: string = String(process.argv[2]);\n"

const standardLibEs2022 = `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10","target":"es2022","lib":["es2022"]}}`

var _ = Describe("a handler is read by its type with the standard library the installed compiler ships (#1265)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	DescribeTable("a handler behind Promise, Array or Function raises the gap with nothing declared in the source",
		func(tsconfig, registration string) {
			var override map[string]string
			if tsconfig != "" {
				override = map[string]string{"tsconfig.json": tsconfig}
			}
			read := unenteredGapScan(unenteredGapHead+standardLibPrelude+registration, override)

			Expect(read.unresolvedHandlerGaps).To(Equal(1), "%+v", read.report.ProjectCoverage.Diagnostics)
			Expect(read.report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
			Expect(read.allClear).To(BeFalse())
			expectIncompleteReading(read)
		},
		Entry("an awaited promise of a handler, lib es2022", standardLibEs2022, "async function mount(): Promise<void> {\n  server.get(base + \"/x\", await load());\n}\n"),
		Entry("an awaited promise of an array of handlers, lib es2022", standardLibEs2022, "async function mount(): Promise<void> {\n  server.get(base + \"/x\", await loadAll());\n}\n"),
		Entry("a parameter typed as an array of handlers, spread, lib es2022", standardLibEs2022, "export function mount(hs: Handler[]): void {\n  server.get(base + \"/x\", ...hs);\n}\n"),
		Entry("a value typed Function, lib es2022", standardLibEs2022, "declare const f: Function;\nserver.get(base + \"/x\", f as Handler);\n"),
		Entry("an array of handlers by name, lib es2022", standardLibEs2022, "declare const hs: Handler[];\nserver.get(base + \"/x\", hs);\n"),
		Entry("an array of handlers by name, with the default lib", "", "declare const hs: Handler[];\nserver.get(base + \"/x\", hs);\n"),
		Entry("an awaited promise of a handler, with the default lib", "", "async function mount(): Promise<void> {\n  server.get(base + \"/x\", await load());\n}\n"),
	)

	It("an array of numbers by name stays complete with the library present", func() {
		read := unenteredGapScan(unenteredGapHead+standardLibPrelude+"declare const numbers: number[];\nserver.get(base + \"/x\", numbers);\n", map[string]string{"tsconfig.json": standardLibEs2022})

		Expect(read.unresolvedHandlerGaps).To(Equal(0), "%+v", read.report.ProjectCoverage.Diagnostics)
		Expect(read.report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("complete"))
	})
})

// standardLibraryDirectory is the directory of the declaration files the installed compiler ships.
func standardLibraryDirectory(repo string) string {
	GinkgoHelper()
	matches, err := filepath.Glob(filepath.Join(repo, "node_modules", "@typescript", "typescript-*", "lib"))
	Expect(err).NotTo(HaveOccurred())
	Expect(matches).To(HaveLen(1))
	return matches[0]
}

// removeStandardLibrary leaves the compiler with no declarations to read. lib.d.ts stays, emptied, because the compiler
// executable panics at start when that file is missing, which reads as an unavailable backend rather than a missing library.
func removeStandardLibrary(repo string) {
	GinkgoHelper()
	directory := standardLibraryDirectory(repo)
	entries, err := os.ReadDir(directory)
	Expect(err).NotTo(HaveOccurred())
	for _, entry := range entries {
		if !strings.HasPrefix(entry.Name(), "lib.") || !strings.HasSuffix(entry.Name(), ".d.ts") {
			continue
		}
		path := filepath.Join(directory, entry.Name())
		if entry.Name() == "lib.d.ts" {
			Expect(os.WriteFile(path, nil, 0o644)).To(Succeed())
			continue
		}
		Expect(os.Remove(path)).To(Succeed())
	}
}

var _ = Describe("a standard library declaration file the scan may not read leaves the run as it was without them (#1265)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	const unjudged = "declare const named: Handler[];\nserver.get(base + \"/x\", named);\n"

	expectWithoutDeclarations := func(repo string) {
		GinkgoHelper()
		read := unenteredGapReadRepo(repo)

		Expect(countProjectModelDiagnosticCode(read.report.ProjectCoverage.Diagnostics, standardLibraryCause)).To(Equal(1), "%+v", read.report.ProjectCoverage.Diagnostics)
		Expect(countProjectModelDiagnosticCode(read.report.ProjectCoverage.Diagnostics, "project_backend_unavailable")).To(Equal(0))
		Expect(read.report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("incomplete"))
		Expect(read.allClear).To(BeFalse())
		Expect(read.strictExit).To(Equal(0))
	}

	DescribeTable("the declaration file is not a regular file in the compiler's directory",
		func(replace func(repo, entry string)) {
			repo := unenteredGapRepo(unenteredGapHead+standardLibraryPrelude+unjudged, nil)
			replace(repo, filepath.Join(standardLibraryDirectory(repo), fullStandardLibrary()))

			expectWithoutDeclarations(repo)
		},
		Entry("a link to a file outside the compiler's directory", func(repo, entry string) {
			outside := filepath.Join(repo, "outside.d.ts")
			Expect(os.WriteFile(outside, []byte("interface Array<T> { [index: number]: T; length: number }\n"), 0o644)).To(Succeed())
			Expect(os.Remove(entry)).To(Succeed())
			Expect(os.Symlink(outside, entry)).To(Succeed())
		}),
		Entry("a file over the size bound", func(_, entry string) {
			Expect(os.WriteFile(entry, []byte("/*"+strings.Repeat("x", 5*1024*1024)+"*/\n"), 0o644)).To(Succeed())
		}),
		Entry("a link to a file reached through a directory that is a link", func(repo, entry string) {
			real := filepath.Join(repo, "real-declarations")
			Expect(os.MkdirAll(real, 0o755)).To(Succeed())
			Expect(os.WriteFile(filepath.Join(real, fullStandardLibrary()), []byte("interface Array<T> { [index: number]: T; length: number }\n"), 0o644)).To(Succeed())
			Expect(os.Symlink(real, filepath.Join(repo, "linked-declarations"))).To(Succeed())
			Expect(os.Remove(entry)).To(Succeed())
			Expect(os.Symlink(filepath.Join(repo, "linked-declarations", fullStandardLibrary()), entry)).To(Succeed())
		}),
	)

	It("a lib name the compiler does not ship does not stop the run", func() {
		repo := unenteredGapRepo(unenteredGapHead+standardLibraryPrelude+unjudged, map[string]string{"tsconfig.json": `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10","lib":["nonexistent"]}}`})
		read := unenteredGapReadRepo(repo)

		Expect(countProjectModelDiagnosticCode(read.report.ProjectCoverage.Diagnostics, "project_backend_unavailable")).To(Equal(0), "%+v", read.report.ProjectCoverage.Diagnostics)
	})
})

// fullStandardLibrary is the declaration file the compiler under test reads for its default target.
func fullStandardLibrary() string {
	if strings.HasPrefix(realTypescriptVersion(), "7.0.") {
		return "lib.es2025.full.d.ts"
	}
	return "lib.es2026.full.d.ts"
}
