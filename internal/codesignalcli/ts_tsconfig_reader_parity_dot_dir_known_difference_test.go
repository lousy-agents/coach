package codesignalcli

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The sidecar's model lists a file under a dot directory that a tsconfig exclude removes, and source scope does not label
// it production. This is the direction the parity suite above never allows, so these rows are a named known difference,
// not agreement: each one pins both sets exactly, and the expectation flips when the sidecar stops listing the file (#1116).
var _ = Describe("the sidecar lists a dot-directory file that a tsconfig exclude removes, and source scope does not (#1116, known difference)", Label("ts-project-backend"), func() {
	BeforeEach(skipWithoutRealTypeScriptCompiler)

	DescribeTable("the sidecar lists the dot-directory file, and source scope leaves it out",
		func(repository parityRepository) {
			repo, head := commitParityRepository(repository)
			installRealTypescriptCompilerAt(repo)

			listed := sidecarListedProductionFiles(repo, head, repository.roots)
			labelled := sourceScopeProductionFiles(repo, head, repository.files)

			Expect(listed).To(Equal(repository.listed), "the sidecar lists other files than the known difference records")
			Expect(labelled).To(Equal(repository.labelled), "source scope labels other files production than the known difference records")
		}, parityEntriesOf(dotDirKnownDifferenceRows()))

	DescribeTable("the same layout under an ordinary directory name agrees (control)",
		func(repository parityRepository) {
			repo, head := commitParityRepository(repository)
			installRealTypescriptCompilerAt(repo)

			Expect(sidecarListedProductionFiles(repo, head, repository.roots)).To(Equal(repository.listed))
			Expect(sourceScopeProductionFiles(repo, head, repository.files)).To(Equal(repository.labelled))
		}, parityEntriesOf(dotDirControlRows()))
})

func dotDirKnownDifferenceRows() []parityRepository {
	const sourceFile = "export const value = 1;\n"
	return []parityRepository{
		{
			name: "exclude \".config/.\": the sidecar lists .config/c.ts that source scope leaves out (#1116)",
			files: map[string]string{
				"tsconfig.json": `{"include":["**/*",".config/**/*"],"exclude":[".config/."]}`,
				".config/c.ts":  sourceFile,
				"src/b.ts":      sourceFile,
			},
			roots:    []string{"."},
			listed:   []string{".config/c.ts", "src/b.ts"},
			labelled: []string{"src/b.ts"},
		},
		{
			name: "exclude \".config\": the sidecar lists .config/c.ts that source scope leaves out (#1116)",
			files: map[string]string{
				"tsconfig.json": `{"include":["**/*",".config/**/*"],"exclude":[".config"]}`,
				".config/c.ts":  sourceFile,
				"src/b.ts":      sourceFile,
			},
			roots:    []string{"."},
			listed:   []string{".config/c.ts", "src/b.ts"},
			labelled: []string{"src/b.ts"},
		},
		{
			name: "a nested tsconfig with files [\"./c.ts\"] in a dot directory: the sidecar also lists its sibling d.ts (#1116)",
			files: map[string]string{
				".config/tsconfig.json": `{"files":["./c.ts"]}`,
				".config/c.ts":          sourceFile,
				".config/d.ts":          sourceFile,
			},
			roots:    []string{"."},
			listed:   []string{".config/c.ts", ".config/d.ts"},
			labelled: []string{".config/c.ts"},
		},
	}
}

func dotDirControlRows() []parityRepository {
	const sourceFile = "export const value = 1;\n"
	return []parityRepository{
		{
			name: "a nested tsconfig with files [\"./c.ts\"] under an ordinary directory agrees: the sibling d.ts is not listed (#1116 control)",
			files: map[string]string{
				"tsconfig.json":     `{"include":["src/**/*"]}`,
				"src/a.ts":          sourceFile,
				"cfg/tsconfig.json": `{"files":["./c.ts"]}`,
				"cfg/c.ts":          sourceFile,
				"cfg/d.ts":          sourceFile,
			},
			roots:    []string{"."},
			listed:   []string{"cfg/c.ts", "src/a.ts"},
			labelled: []string{"cfg/c.ts", "src/a.ts"},
		},
		{
			name: "exclude \"cfg/.\": the same layout under an ordinary directory agrees (#1116 control)",
			files: map[string]string{
				"tsconfig.json": `{"include":["**/*"],"exclude":["cfg/."]}`,
				"cfg/c.ts":      sourceFile,
				"src/b.ts":      sourceFile,
			},
			roots:    []string{"."},
			listed:   []string{"src/b.ts"},
			labelled: []string{"src/b.ts"},
		},
	}
}
