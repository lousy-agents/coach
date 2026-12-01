package main

import (
	"fmt"
	"sort"

	"github.com/lousy-agents/coach/pkg/codesignal"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The #281 fixtures, default scope. Each file has one tracer finding, so its
// source_scope is visible in the report. Labels follow #281's contract and the
// README's TypeScript paragraph: production (P) is a file the tsconfig selects
// and no test name claims; test_only (T) is a file a test name pattern claims,
// whatever the tsconfig selects; unknown (O) is a non-test file the tsconfig
// does not select. A solution-style root selects no files itself, and the files of the configs it references are
// production (#628).
type sourceScopeRow struct {
	tsconfig map[string]string
	labels   map[string]string
}

var sourceScopeFileBody = `import { existsSync, readFileSync } from "fs";
export function read_%d(p: string): string | null {
  if (existsSync(p)) {
    return readFileSync(p, "utf8");
  }
  return null;
}
`

func sourceScopeRepo(row sourceScopeRow) string {
	files := map[string]string{}
	for path, content := range row.tsconfig {
		files[path] = content
	}
	index := 0
	for path := range row.labels {
		index++
		files[path] = fmt.Sprintf(sourceScopeFileBody, index)
	}
	repo := newTempGitRepo()
	commitFiles(repo, files)
	return repo
}

func expectSourceScopes(report *codesignal.Report, labels map[string]string) {
	scopesByPath := map[string][]string{}
	for _, signal := range report.Signals {
		scopesByPath[signal.Path] = append(scopesByPath[signal.Path], signal.SourceScope)
	}
	testFiles := 0
	for _, path := range sortedKeys(labels) {
		scopes := scopesByPath[path]
		switch labels[path] {
		case "T":
			testFiles++
			Expect(scopes).To(BeEmpty(), "%s is a test file and must not be analyzed by default", path)
		case "P":
			Expect(scopes).NotTo(BeEmpty(), "%s must carry its tracer finding", path)
			for _, scope := range scopes {
				Expect(scope).To(Equal("production"), "%s", path)
			}
		case "O":
			Expect(scopes).NotTo(BeEmpty(), "%s must carry its tracer finding", path)
			for _, scope := range scopes {
				Expect(scope).To(Equal("unknown"), "%s", path)
			}
		}
	}
	excludedTests := 0
	for _, group := range report.Coverage.Excluded {
		if group.Reason == "test_only" {
			excludedTests += group.Count
		}
	}
	Expect(excludedTests).To(Equal(testFiles), "the coverage must count every test file as test_only")
}

func sortedKeys(labels map[string]string) []string {
	keys := make([]string, 0, len(labels))
	for path := range labels {
		keys = append(keys, path)
	}
	sort.Strings(keys)
	return keys
}

var _ = Describe("coach codesignal's default scope classifies TypeScript files from #281's contract", func() {
	DescribeTable("a repository's TypeScript files are production, test_only or unknown",
		func(row sourceScopeRow) {
			repo := sourceScopeRepo(row)
			stdout, stderr, exitCode := runCoachBinary(commandPath, repo, nil, "codesignal", "--baseline", "--format=json")
			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			expectSourceScopes(decodeCoachReport(stdout), row.labels)
		},
		Entry("no tsconfig: a test name is test_only, every other file is unknown", sourceScopeRow{
			labels: map[string]string{
				"src/app.ts": "O", "src/app.test.ts": "T", "src/app.spec.tsx": "T", "src/__tests__/legacy.ts": "T",
				"src/__mocks__/m.ts": "T", "src/contest.ts": "O", "src/latest.ts": "O", "src/ui/Button.stories.tsx": "O",
				"scripts/build.ts": "O", "test/helper.ts": "O",
			},
		}),
		Entry("a plain tsconfig selects every file, and test names still decide test_only", sourceScopeRow{
			tsconfig: map[string]string{"tsconfig.json": `{"compilerOptions":{"strict":true}}`},
			labels: map[string]string{
				"src/app.ts": "P", "src/app.test.ts": "T", "src/app.spec.tsx": "T", "src/__tests__/legacy.ts": "T",
				"src/__mocks__/m.ts": "T", "src/contest.ts": "P", "src/latest.ts": "P", "src/ui/Button.stories.tsx": "P",
				"scripts/build.ts": "P", "test/helper.ts": "P",
			},
		}),
		Entry("an include of src/**/* selects src, and a file outside it is unknown", sourceScopeRow{
			tsconfig: map[string]string{"tsconfig.json": `{"include":["src/**/*"]}`},
			labels: map[string]string{
				"src/app.ts": "P", "src/app.test.ts": "T", "src/app.spec.tsx": "T", "src/__tests__/legacy.ts": "T",
				"src/__mocks__/m.ts": "T", "src/contest.ts": "P", "src/latest.ts": "P", "src/ui/Button.stories.tsx": "P",
				"scripts/build.ts": "O", "test/helper.ts": "O",
			},
		}),
		Entry("a solution-style root selects no files itself, and the files of the configs it references are production (#628)", sourceScopeRow{
			tsconfig: map[string]string{
				"tsconfig.json":                   `{"files":[],"references":[{"path":"packages/db"},{"path":"packages/handlers"}]}`,
				"packages/db/tsconfig.json":       `{"include":["src/**/*"]}`,
				"packages/handlers/tsconfig.json": `{"include":["src/**/*"]}`,
			},
			labels: map[string]string{
				"packages/db/src/db.ts": "P", "packages/handlers/src/h.ts": "P", "packages/handlers/src/h.test.ts": "T", "scripts/build.ts": "O",
			},
		}),
		Entry("a reference to a file is used as written, and a config's patterns are relative to its own directory (#628)", sourceScopeRow{
			tsconfig: map[string]string{
				"tsconfig.json":      `{"files":[],"references":[{"path":"./tsconfig.app.json"},{"path":"./tsconfig.node.json"}]}`,
				"tsconfig.app.json":  `{"include":["src"]}`,
				"tsconfig.node.json": `{"include":["vite.config.ts"]}`,
			},
			labels: map[string]string{
				"src/main.tsx": "P", "src/App.tsx": "P", "vite.config.ts": "P", "src/App.test.tsx": "T", "scripts/other.ts": "O",
			},
		}),
		Entry("a reference that leaves the repository, or names no config, selects nothing, and a cycle is not an error (#628)", sourceScopeRow{
			tsconfig: map[string]string{
				"tsconfig.json":   `{"include":["a"],"references":[{"path":"../outside"},{"path":"./missing"},{"path":"./b"}]}`,
				"b/tsconfig.json": `{"include":["."],"references":[{"path":".."}]}`,
			},
			labels: map[string]string{"a/a.ts": "P", "b/b.ts": "P", "c/c.ts": "O"},
		}),
	)
})
