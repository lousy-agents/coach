package codesignalcli

// parityRowsWithAnotherRoot are the repositories scanned with a root other than ".". Each records, as expected, the files
// source scope labels production that the sidecar never lists, because they lie outside the roots (#1087). When the roots
// are plumbed into source scope these rows flip: labelled becomes equal to listed.
func parityRowsWithAnotherRoot() []parityRepository {
	const sourceFile = "export const value = 1;\n"
	return []parityRepository{
		{
			name: "roots [packages/app]: a config outside the roots selects files the sidecar never lists (#1087)",
			files: map[string]string{
				"packages/app/tsconfig.json": `{"include":["src"]}`,
				"packages/app/src/a.ts":      sourceFile,
				"packages/lib/tsconfig.json": `{"include":["src"]}`,
				"packages/lib/src/l.ts":      sourceFile,
			},
			roots:    []string{"packages/app"},
			listed:   []string{"packages/app/src/a.ts"},
			labelled: []string{"packages/app/src/a.ts", "packages/lib/src/l.ts"},
		},
		{
			name: "roots [packages/app]: an outer tsconfig outside the roots that excludes what the inner one includes takes nothing away (#1087)",
			files: map[string]string{
				"tsconfig.json":              `{"include":["packages"],"exclude":["packages/app/src/gen"]}`,
				"packages/app/tsconfig.json": `{"include":["src"]}`,
				"packages/app/src/a.ts":      sourceFile,
				"packages/app/src/gen/g.ts":  sourceFile,
				"packages/other/x.ts":        sourceFile,
			},
			roots:    []string{"packages/app"},
			listed:   []string{"packages/app/src/a.ts", "packages/app/src/gen/g.ts"},
			labelled: []string{"packages/app/src/a.ts", "packages/app/src/gen/g.ts", "packages/other/x.ts"},
		},
	}
}

// parityRowsWithKnownDifferences are repositories where the project analysis deliberately opens nothing that source scope
// still reads. A circular extends chain stalled the sidecar, so it is no longer opened and the scan is incomplete (#1096);
// source scope ends the chain and keeps the config's own patterns, so it can label more files production than are listed.
func parityRowsWithKnownDifferences() []parityRepository {
	const sourceFile = "export const value = 1;\n"
	return []parityRepository{
		{
			name: "a circular extends chain is not opened by the sidecar, which names it, while source scope keeps the config's own include (#1096)",
			files: map[string]string{
				"tsconfig.json":   `{"extends":"./tsconfig.a.json","include":["src"]}`,
				"tsconfig.a.json": `{"extends":"./tsconfig.json"}`,
				"src/a.ts":        sourceFile,
			},
			roots:    []string{"."},
			listed:   []string{},
			labelled: []string{"src/a.ts"},
		},
	}
}
