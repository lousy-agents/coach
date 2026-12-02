package codesignalcli

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The project analysis reads an include whose last component starts with a dot as a prefix, so it lists a file whose name
// begins with that component and continues past it. Source scope reads the component as an exact name and labels such a
// file as not production. Both rows below are named known differences, not agreement, and each pins what each reader does
// today, so a change in either one fails its row. Whether TypeScript 7 intends the prefix reading, or it is a defect in the
// Go port's matcher, is open (#1145). The control holds the one shape where the readers agree.
var _ = Describe("a dot-leading include component is read as a prefix by the sidecar and as an exact name by source scope (#1145, known difference: open whether TypeScript 7 intends the prefix reading or it is a Go-port matcher defect)", Label("ts-project-backend"), func() {
	BeforeEach(skipWithoutRealTypeScriptCompiler)

	DescribeTable("the sidecar lists the prefixed file, and source scope leaves it out",
		func(repository parityRepository) {
			repo, head := commitParityRepository(repository)
			installRealTypescriptCompilerAt(repo)

			listed := sidecarListedProductionFiles(repo, head, repository.roots)
			labelled := sourceScopeProductionFiles(repo, head, repository.files)

			Expect(listed).To(Equal(repository.listed), "the sidecar lists other files than the known difference records")
			Expect(labelled).To(Equal(repository.labelled), "source scope labels other files production than the known difference records")
		}, parityEntriesOf(leadingDotKnownDifferenceRows()))

	DescribeTable("the shape where the readers agree (control)",
		func(repository parityRepository) {
			repo, head := commitParityRepository(repository)
			installRealTypescriptCompilerAt(repo)

			Expect(sidecarListedProductionFiles(repo, head, repository.roots)).To(Equal(repository.listed))
			Expect(sourceScopeProductionFiles(repo, head, repository.files)).To(Equal(repository.labelled))
		}, parityEntriesOf(leadingDotControlRows()))
})

func leadingDotKnownDifferenceRows() []parityRepository {
	const sourceFile = "export const value = 1;\n"
	return []parityRepository{
		{
			name: "include \".config\": the sidecar lists .config.ts, a prefix of a bare name, that source scope leaves out (#1145)",
			files: map[string]string{
				"tsconfig.json": `{"include":[".config"]}`,
				".config.ts":    sourceFile,
			},
			roots:    []string{"."},
			listed:   []string{".config.ts"},
			labelled: []string{},
		},
		{
			name: "include \".eslintrc.ts\": the sidecar lists .eslintrc.tsx, a prefix past an extension, that source scope leaves out (#1145)",
			files: map[string]string{
				"tsconfig.json": `{"include":[".eslintrc.ts"]}`,
				".eslintrc.tsx": sourceFile,
			},
			roots:    []string{"."},
			listed:   []string{".eslintrc.tsx"},
			labelled: []string{},
		},
	}
}

func leadingDotControlRows() []parityRepository {
	const sourceFile = "export const value = 1;\n"
	return []parityRepository{
		{
			name: "include \"src/a.ts\": an exact name with no leading dot, so the files beside it are not listed by either reader (#1145 control)",
			files: map[string]string{
				"tsconfig.json": `{"include":["src/a.ts"]}`,
				"src/a.ts":      sourceFile,
				"src/a.tsx":     sourceFile,
				"src/a.ts.ts":   sourceFile,
			},
			roots:    []string{"."},
			listed:   []string{"src/a.ts"},
			labelled: []string{"src/a.ts"},
		},
	}
}
