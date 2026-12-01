package tstestutil

// SourceScopeFixture is one repository layout whose TypeScript files have a hand-written source scope: "P" production
// (a tsconfig selects it and no test name claims it), "T" test_only (a test name claims it, whatever a tsconfig selects)
// and "O" unknown (a non-test file no tsconfig selects). The default-scope CLI spec and the sidecar/source-scope parity
// spec read the same rows, so the two readers of tsconfig are held to one answer (#628).
type SourceScopeFixture struct {
	Name     string
	Tsconfig map[string]string
	Labels   map[string]string
}

func SourceScopeFixtures() []SourceScopeFixture {
	return []SourceScopeFixture{
		{
			Name: "no tsconfig: a test name is test_only, every other file is unknown",
			Labels: map[string]string{
				"src/app.ts": "O", "src/app.test.ts": "T", "src/app.spec.tsx": "T", "src/__tests__/legacy.ts": "T",
				"src/__mocks__/m.ts": "T", "src/contest.ts": "O", "src/latest.ts": "O", "src/ui/Button.stories.tsx": "O",
				"scripts/build.ts": "O", "test/helper.ts": "O",
			},
		},
		{
			Name:     "a plain tsconfig selects every file, and test names still decide test_only",
			Tsconfig: map[string]string{"tsconfig.json": `{"compilerOptions":{"strict":true}}`},
			Labels: map[string]string{
				"src/app.ts": "P", "src/app.test.ts": "T", "src/app.spec.tsx": "T", "src/__tests__/legacy.ts": "T",
				"src/__mocks__/m.ts": "T", "src/contest.ts": "P", "src/latest.ts": "P", "src/ui/Button.stories.tsx": "P",
				"scripts/build.ts": "P", "test/helper.ts": "P",
			},
		},
		{
			Name:     "an include of src/**/* selects src, and a file outside it is unknown",
			Tsconfig: map[string]string{"tsconfig.json": `{"include":["src/**/*"]}`},
			Labels: map[string]string{
				"src/app.ts": "P", "src/app.test.ts": "T", "src/app.spec.tsx": "T", "src/__tests__/legacy.ts": "T",
				"src/__mocks__/m.ts": "T", "src/contest.ts": "P", "src/latest.ts": "P", "src/ui/Button.stories.tsx": "P",
				"scripts/build.ts": "O", "test/helper.ts": "O",
			},
		},
		{
			Name: "a solution-style root selects no files itself, and the files of the configs it references are production (#628)",
			Tsconfig: map[string]string{
				"tsconfig.json":                   `{"files":[],"references":[{"path":"packages/db"},{"path":"packages/handlers"}]}`,
				"packages/db/tsconfig.json":       `{"include":["src/**/*"]}`,
				"packages/handlers/tsconfig.json": `{"include":["src/**/*"]}`,
			},
			Labels: map[string]string{
				"packages/db/src/db.ts": "P", "packages/handlers/src/h.ts": "P", "packages/handlers/src/h.test.ts": "T", "scripts/build.ts": "O",
			},
		},
		{
			Name: "a reference to a file is used as written, and a config's patterns are relative to its own directory (#628)",
			Tsconfig: map[string]string{
				"tsconfig.json":      `{"files":[],"references":[{"path":"./tsconfig.app.json"},{"path":"./tsconfig.node.json"}]}`,
				"tsconfig.app.json":  `{"include":["src"]}`,
				"tsconfig.node.json": `{"include":["vite.config.ts"]}`,
			},
			Labels: map[string]string{
				"src/main.tsx": "P", "src/App.tsx": "P", "vite.config.ts": "P", "src/App.test.tsx": "T", "scripts/other.ts": "O",
			},
		},
		{
			Name: "a nested tsconfig.json no config references still selects its own files, as the project analysis lists them (#1087)",
			Tsconfig: map[string]string{
				"tsconfig.json":              `{"include":["src"]}`,
				"packages/app/tsconfig.json": `{"include":["src"]}`,
			},
			Labels: map[string]string{
				"src/a.ts": "P", "packages/app/src/b.ts": "P", "packages/app/src/b.test.ts": "T", "packages/app/scripts/c.ts": "O", "scripts/d.ts": "O",
			},
		},
		{
			Name: "with no tsconfig.json at the root, a nested one still selects its own files (#1087)",
			Tsconfig: map[string]string{
				"packages/app/tsconfig.json": `{"include":["src"]}`,
			},
			Labels: map[string]string{
				"packages/app/src/b.ts": "P", "packages/app/scripts/c.ts": "O", "src/a.ts": "O",
			},
		},
		{
			Name: "a reference that leaves the repository, or names no config, selects nothing, and a cycle is not an error (#628)",
			Tsconfig: map[string]string{
				"tsconfig.json":   `{"include":["a"],"references":[{"path":"../outside"},{"path":"./missing"},{"path":"./b"}]}`,
				"b/tsconfig.json": `{"include":["."],"references":[{"path":".."}]}`,
			},
			Labels: map[string]string{"a/a.ts": "P", "b/b.ts": "P", "c/c.ts": "O"},
		},
	}
}
