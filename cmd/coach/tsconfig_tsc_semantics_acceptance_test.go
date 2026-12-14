package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

// A tsconfig include, exclude or files spec selects the files tsc selects. Each row's want is the set of tsc 7.0.2's
// `tsc -p . --listFilesOnly` over tscOracleTree with that tsconfig (library and .d.ts files left out), recorded as
// literals because CI has no tsc. A file counts as selected when it is labelled production, so every file of the tree is
// written to mutate its argument. A file a test pattern names is test_only whatever the tsconfig selects (#281), so a
// row's production set is tsc's list without it.
var tscOracleTree = []string{
	".config/c.ts", ".config/sub/d.ts", ".hid/h.ts", "dist/out.ts", "lib/l.ts", "root.ts", "scripts/build.ts", "src/a.ts", "src/b.ts", "src/sub/s.ts", "src/x.tsx",
	"test/t.test.ts", "v1.2/d.ts", "v1.2/sub/e.ts",
}

type tscOracleRow struct {
	name         string
	tsconfig     string
	extraConfigs map[string]string
	want         []string
}

var tscOracleRows = []tscOracleRow{
	// core rows
	{name: "include src", tsconfig: `{"include":["src"]}`, want: []string{"src/a.ts", "src/b.ts", "src/sub/s.ts", "src/x.tsx"}},
	{name: "include ./src", tsconfig: `{"include":["./src"]}`, want: []string{"src/a.ts", "src/b.ts", "src/sub/s.ts", "src/x.tsx"}},
	{name: "include src/", tsconfig: `{"include":["src/"]}`, want: []string{"src/a.ts", "src/b.ts", "src/sub/s.ts", "src/x.tsx"}},
	{name: "include src, lib", tsconfig: `{"include":["src","lib"]}`, want: []string{"lib/l.ts", "src/a.ts", "src/b.ts", "src/sub/s.ts", "src/x.tsx"}},
	{name: "include src, exclude src/sub", tsconfig: `{"include":["src"],"exclude":["src/sub"]}`, want: []string{"src/a.ts", "src/b.ts", "src/x.tsx"}},
	{name: "files scripts/build.ts, include src", tsconfig: `{"files":["scripts/build.ts"],"include":["src"]}`, want: []string{"scripts/build.ts", "src/a.ts", "src/b.ts", "src/sub/s.ts", "src/x.tsx"}},
	{name: "include ./src/**/*.ts", tsconfig: `{"include":["./src/**/*.ts"]}`, want: []string{"src/a.ts", "src/b.ts", "src/sub/s.ts"}},
	{name: "exclude dist", tsconfig: `{"exclude":["dist"]}`, want: []string{"lib/l.ts", "root.ts", "scripts/build.ts", "src/a.ts", "src/b.ts", "src/sub/s.ts", "src/x.tsx", "test/t.test.ts", "v1.2/d.ts", "v1.2/sub/e.ts"}},
	{name: "exclude ./dist", tsconfig: `{"exclude":["./dist"]}`, want: []string{"lib/l.ts", "root.ts", "scripts/build.ts", "src/a.ts", "src/b.ts", "src/sub/s.ts", "src/x.tsx", "test/t.test.ts", "v1.2/d.ts", "v1.2/sub/e.ts"}},
	{name: "include src/**/*, exclude src/sub/", tsconfig: `{"include":["src/**/*"],"exclude":["src/sub/"]}`, want: []string{"src/a.ts", "src/b.ts", "src/x.tsx"}},
	{name: "include src/*", tsconfig: `{"include":["src/*"]}`, want: []string{"src/a.ts", "src/b.ts", "src/x.tsx"}},
	{name: "include src/**/*", tsconfig: `{"include":["src/**/*"]}`, want: []string{"src/a.ts", "src/b.ts", "src/sub/s.ts", "src/x.tsx"}},
	{name: "include src/**/*.ts", tsconfig: `{"include":["src/**/*.ts"]}`, want: []string{"src/a.ts", "src/b.ts", "src/sub/s.ts"}},
	{name: "include **/*", tsconfig: `{"include":["**/*"]}`, want: []string{"dist/out.ts", "lib/l.ts", "root.ts", "scripts/build.ts", "src/a.ts", "src/b.ts", "src/sub/s.ts", "src/x.tsx", "test/t.test.ts", "v1.2/d.ts", "v1.2/sub/e.ts"}},
	{name: "no include or exclude", tsconfig: `{}`, want: []string{"dist/out.ts", "lib/l.ts", "root.ts", "scripts/build.ts", "src/a.ts", "src/b.ts", "src/sub/s.ts", "src/x.tsx", "test/t.test.ts", "v1.2/d.ts", "v1.2/sub/e.ts"}},
	{name: "exclude **/*.test.ts", tsconfig: `{"exclude":["**/*.test.ts"]}`, want: []string{"dist/out.ts", "lib/l.ts", "root.ts", "scripts/build.ts", "src/a.ts", "src/b.ts", "src/sub/s.ts", "src/x.tsx", "v1.2/d.ts", "v1.2/sub/e.ts"}},
	{name: "files scripts/build.ts only", tsconfig: `{"files":["scripts/build.ts"]}`, want: []string{"scripts/build.ts"}},
	{name: "include src/a.ts", tsconfig: `{"include":["src/a.ts"]}`, want: []string{"src/a.ts"}},
	// dot-directory rows: a wildcard component never matches a name that starts with a dot, a literal one does
	{name: "include **/*, .config/**/* (a literal dot directory beside a wildcard)", tsconfig: `{"include":["**/*",".config/**/*"]}`, want: []string{".config/c.ts", ".config/sub/d.ts", "dist/out.ts", "lib/l.ts", "root.ts", "scripts/build.ts", "src/a.ts", "src/b.ts", "src/sub/s.ts", "src/x.tsx", "test/t.test.ts", "v1.2/d.ts", "v1.2/sub/e.ts"}},
	{name: "include .config/**/*", tsconfig: `{"include":[".config/**/*"]}`, want: []string{".config/c.ts", ".config/sub/d.ts"}},
	{name: "include .config/* (a star under a literal dot directory)", tsconfig: `{"include":[".config/*"]}`, want: []string{".config/c.ts"}},
	{name: "include .c*/* (a dot-leading wildcard component)", tsconfig: `{"include":[".c*/*"]}`, want: []string{".config/c.ts"}},
	{name: "include **/.hid/* (a ** before a literal dot directory)", tsconfig: `{"include":["**/.hid/*"]}`, want: []string{".hid/h.ts"}},
	{name: "include **/*, **/.*/**/* (a dot-leading wildcard after **)", tsconfig: `{"include":["**/*","**/.*/**/*"]}`, want: []string{".config/c.ts", ".config/sub/d.ts", ".hid/h.ts", "dist/out.ts", "lib/l.ts", "root.ts", "scripts/build.ts", "src/a.ts", "src/b.ts", "src/sub/s.ts", "src/x.tsx", "test/t.test.ts", "v1.2/d.ts", "v1.2/sub/e.ts"}},
	{name: "include ?config/* (a ? never matches a leading dot)", tsconfig: `{"include":["?config/*"]}`, want: []string{}},
	{name: "include */c.ts (a * never matches a leading dot)", tsconfig: `{"include":["*/c.ts"]}`, want: []string{}},
	{name: "include **/sub/* (a ** never descends into a dot directory)", tsconfig: `{"include":["**/sub/*"]}`, want: []string{"src/sub/s.ts", "v1.2/sub/e.ts"}},
	{name: "include **/*, exclude .config (a dot directory the wildcard already skips)", tsconfig: `{"include":["**/*"],"exclude":[".config"]}`, want: []string{"dist/out.ts", "lib/l.ts", "root.ts", "scripts/build.ts", "src/a.ts", "src/b.ts", "src/sub/s.ts", "src/x.tsx", "test/t.test.ts", "v1.2/d.ts", "v1.2/sub/e.ts"}},
	// extra rows
	{name: "include v1.2 (a dot in the last component)", tsconfig: `{"include":["v1.2"]}`, want: []string{}},
	{name: "include v1.2/ (a dot, trailing slash)", tsconfig: `{"include":["v1.2/"]}`, want: []string{}},
	{name: "include sr* (a star in the last component)", tsconfig: `{"include":["sr*"]}`, want: []string{}},
	{name: "include sr? (a question mark in the last component)", tsconfig: `{"include":["sr?"]}`, want: []string{}},
	{name: "include test/t.test (a dot in the last component of a path)", tsconfig: `{"include":["test/t.test"]}`, want: []string{}},
	{name: "include root (an extensionless name that is no directory)", tsconfig: `{"include":["root"]}`, want: []string{}},
	{name: "include scripts/build (an extensionless file name)", tsconfig: `{"include":["scripts/build"]}`, want: []string{}},
	{name: "include v1.2/sub (a dot before the last component)", tsconfig: `{"include":["v1.2/sub"]}`, want: []string{"v1.2/sub/e.ts"}},
	{name: "include s*/sub (a star before the last component)", tsconfig: `{"include":["s*/sub"]}`, want: []string{"src/sub/s.ts"}},
	{name: "include s?c/sub (a question mark before the last component)", tsconfig: `{"include":["s?c/sub"]}`, want: []string{"src/sub/s.ts"}},
	{name: "include scripts", tsconfig: `{"include":["scripts"]}`, want: []string{"scripts/build.ts"}},
	{name: "include test", tsconfig: `{"include":["test"]}`, want: []string{"test/t.test.ts"}},
	{name: "include src/sub/", tsconfig: `{"include":["src/sub/"]}`, want: []string{"src/sub/s.ts"}},
	{name: "include src/./sub (./ inside a path)", tsconfig: `{"include":["src/./sub"]}`, want: []string{"src/sub/s.ts"}},
	{name: "include src//sub (an empty segment)", tsconfig: `{"include":["src//sub"]}`, want: []string{"src/sub/s.ts"}},
	{name: "include lib/../src (a .. segment inside a path)", tsconfig: `{"include":["lib/../src"]}`, want: []string{"src/a.ts", "src/b.ts", "src/sub/s.ts", "src/x.tsx"}},
	{name: "include . (the config directory)", tsconfig: `{"include":["."]}`, want: []string{"dist/out.ts", "lib/l.ts", "root.ts", "scripts/build.ts", "src/a.ts", "src/b.ts", "src/sub/s.ts", "src/x.tsx", "test/t.test.ts", "v1.2/d.ts", "v1.2/sub/e.ts"}},
	{name: "include ./ (the config directory)", tsconfig: `{"include":["./"]}`, want: []string{"dist/out.ts", "lib/l.ts", "root.ts", "scripts/build.ts", "src/a.ts", "src/b.ts", "src/sub/s.ts", "src/x.tsx", "test/t.test.ts", "v1.2/d.ts", "v1.2/sub/e.ts"}},
	{name: "include ././src (a repeated ./ prefix)", tsconfig: `{"include":["././src"]}`, want: []string{"src/a.ts", "src/b.ts", "src/sub/s.ts", "src/x.tsx"}},
	{name: "exclude v1.2 (a dot in the last component)", tsconfig: `{"exclude":["v1.2"]}`, want: []string{"dist/out.ts", "lib/l.ts", "root.ts", "scripts/build.ts", "src/a.ts", "src/b.ts", "src/sub/s.ts", "src/x.tsx", "test/t.test.ts"}},
	{name: "exclude sr* (a star in the last component)", tsconfig: `{"exclude":["sr*"]}`, want: []string{"dist/out.ts", "lib/l.ts", "root.ts", "scripts/build.ts", "test/t.test.ts", "v1.2/d.ts", "v1.2/sub/e.ts"}},
	{name: "exclude v1.* (a dot and a star)", tsconfig: `{"exclude":["v1.*"]}`, want: []string{"dist/out.ts", "lib/l.ts", "root.ts", "scripts/build.ts", "src/a.ts", "src/b.ts", "src/sub/s.ts", "src/x.tsx", "test/t.test.ts"}},
	{name: "exclude s*/sub", tsconfig: `{"exclude":["s*/sub"]}`, want: []string{"dist/out.ts", "lib/l.ts", "root.ts", "scripts/build.ts", "src/a.ts", "src/b.ts", "src/x.tsx", "test/t.test.ts", "v1.2/d.ts", "v1.2/sub/e.ts"}},
	{name: "exclude **/sub", tsconfig: `{"exclude":["**/sub"]}`, want: []string{"dist/out.ts", "lib/l.ts", "root.ts", "scripts/build.ts", "src/a.ts", "src/b.ts", "src/x.tsx", "test/t.test.ts", "v1.2/d.ts"}},
	{name: "exclude src/./sub (./ inside a path)", tsconfig: `{"exclude":["src/./sub"]}`, want: []string{"dist/out.ts", "lib/l.ts", "root.ts", "scripts/build.ts", "src/a.ts", "src/b.ts", "src/x.tsx", "test/t.test.ts", "v1.2/d.ts", "v1.2/sub/e.ts"}},
	{name: "exclude ./src/", tsconfig: `{"exclude":["./src/"]}`, want: []string{"dist/out.ts", "lib/l.ts", "root.ts", "scripts/build.ts", "test/t.test.ts", "v1.2/d.ts", "v1.2/sub/e.ts"}},
	{name: "exclude lib/../dist (a .. segment inside a path)", tsconfig: `{"exclude":["lib/../dist"]}`, want: []string{"lib/l.ts", "root.ts", "scripts/build.ts", "src/a.ts", "src/b.ts", "src/sub/s.ts", "src/x.tsx", "test/t.test.ts", "v1.2/d.ts", "v1.2/sub/e.ts"}},
	{name: "exclude . (the config directory)", tsconfig: `{"exclude":["."]}`, want: []string{}},
	{name: "exclude ./ (the config directory)", tsconfig: `{"exclude":["./"]}`, want: []string{}},
	{name: "exclude src/su (not a whole segment)", tsconfig: `{"exclude":["src/su"]}`, want: []string{"dist/out.ts", "lib/l.ts", "root.ts", "scripts/build.ts", "src/a.ts", "src/b.ts", "src/sub/s.ts", "src/x.tsx", "test/t.test.ts", "v1.2/d.ts", "v1.2/sub/e.ts"}},
	{name: "exclude sr (not a whole segment)", tsconfig: `{"exclude":["sr"]}`, want: []string{"dist/out.ts", "lib/l.ts", "root.ts", "scripts/build.ts", "src/a.ts", "src/b.ts", "src/sub/s.ts", "src/x.tsx", "test/t.test.ts", "v1.2/d.ts", "v1.2/sub/e.ts"}},
	{name: "exclude test/t.test (a prefix of a file name)", tsconfig: `{"exclude":["test/t.test"]}`, want: []string{"dist/out.ts", "lib/l.ts", "root.ts", "scripts/build.ts", "src/a.ts", "src/b.ts", "src/sub/s.ts", "src/x.tsx", "test/t.test.ts", "v1.2/d.ts", "v1.2/sub/e.ts"}},
	{name: "exclude src/sub/s (a prefix of a file name)", tsconfig: `{"exclude":["src/sub/s"]}`, want: []string{"dist/out.ts", "lib/l.ts", "root.ts", "scripts/build.ts", "src/a.ts", "src/b.ts", "src/sub/s.ts", "src/x.tsx", "test/t.test.ts", "v1.2/d.ts", "v1.2/sub/e.ts"}},
	{name: "exclude src/sub/s.ts (one file)", tsconfig: `{"exclude":["src/sub/s.ts"]}`, want: []string{"dist/out.ts", "lib/l.ts", "root.ts", "scripts/build.ts", "src/a.ts", "src/b.ts", "src/x.tsx", "test/t.test.ts", "v1.2/d.ts", "v1.2/sub/e.ts"}},
	{name: "exclude root (an extensionless name that is no directory)", tsconfig: `{"exclude":["root"]}`, want: []string{"dist/out.ts", "lib/l.ts", "root.ts", "scripts/build.ts", "src/a.ts", "src/b.ts", "src/sub/s.ts", "src/x.tsx", "test/t.test.ts", "v1.2/d.ts", "v1.2/sub/e.ts"}},
	{name: "include src, exclude ./src/sub/", tsconfig: `{"include":["src"],"exclude":["./src/sub/"]}`, want: []string{"src/a.ts", "src/b.ts", "src/x.tsx"}},
	{name: "include lib, exclude lib/", tsconfig: `{"include":["lib"],"exclude":["lib/"]}`, want: []string{}},
	{name: "files ./scripts/build.ts", tsconfig: `{"files":["./scripts/build.ts"]}`, want: []string{"scripts/build.ts"}},
	{name: "files src (a files entry is never a directory glob)", tsconfig: `{"files":["src"]}`, want: []string{}},
	{name: "files src, include lib", tsconfig: `{"files":["src"],"include":["lib"]}`, want: []string{"lib/l.ts"}},
	{name: "extends: base in cfg/ includes ../src", tsconfig: `{"extends":"./cfg/tsconfig.base.json"}`, extraConfigs: map[string]string{"cfg/tsconfig.base.json": `{"include":["../src"]}`}, want: []string{"src/a.ts", "src/b.ts", "src/sub/s.ts", "src/x.tsx"}},
	{name: "extends: base in cfg/ includes ../src, excludes ../src/sub/", tsconfig: `{"extends":"./cfg/tsconfig.base.json"}`, extraConfigs: map[string]string{"cfg/tsconfig.base.json": `{"include":["../src"],"exclude":["../src/sub/"]}`}, want: []string{"src/a.ts", "src/b.ts", "src/x.tsx"}},
	{name: "extends: base in the root includes ./src", tsconfig: `{"extends":"./tsconfig.base.json"}`, extraConfigs: map[string]string{"tsconfig.base.json": `{"include":["./src"]}`}, want: []string{"src/a.ts", "src/b.ts", "src/sub/s.ts", "src/x.tsx"}},
	{name: "extends: base in the root excludes ./dist", tsconfig: `{"extends":"./tsconfig.base.json"}`, extraConfigs: map[string]string{"tsconfig.base.json": `{"exclude":["./dist"]}`}, want: []string{"lib/l.ts", "root.ts", "scripts/build.ts", "src/a.ts", "src/b.ts", "src/sub/s.ts", "src/x.tsx", "test/t.test.ts", "v1.2/d.ts", "v1.2/sub/e.ts"}},
	{name: "extends: base in cfg/ includes ../v1.2 (a dot)", tsconfig: `{"extends":"./cfg/tsconfig.base.json"}`, extraConfigs: map[string]string{"cfg/tsconfig.base.json": `{"include":["../v1.2"]}`}, want: []string{}},
	{name: "exclude nomatch, dist (only the second entry matches)", tsconfig: `{"exclude":["nomatch","dist"]}`, want: []string{"lib/l.ts", "root.ts", "scripts/build.ts", "src/a.ts", "src/b.ts", "src/sub/s.ts", "src/x.tsx", "test/t.test.ts", "v1.2/d.ts", "v1.2/sub/e.ts"}},
	{name: "exclude dist, nomatch (only the first entry matches)", tsconfig: `{"exclude":["dist","nomatch"]}`, want: []string{"lib/l.ts", "root.ts", "scripts/build.ts", "src/a.ts", "src/b.ts", "src/sub/s.ts", "src/x.tsx", "test/t.test.ts", "v1.2/d.ts", "v1.2/sub/e.ts"}},
	{name: "exclude dist, src/sub (both entries match)", tsconfig: `{"exclude":["dist","src/sub"]}`, want: []string{"lib/l.ts", "root.ts", "scripts/build.ts", "src/a.ts", "src/b.ts", "src/x.tsx", "test/t.test.ts", "v1.2/d.ts", "v1.2/sub/e.ts"}},
	{name: "include src, lib with exclude lib, src/sub", tsconfig: `{"include":["src","lib"],"exclude":["lib","src/sub"]}`, want: []string{"src/a.ts", "src/b.ts", "src/x.tsx"}},
	{name: "files scripts/build.ts, src/a.ts (both entries select)", tsconfig: `{"files":["scripts/build.ts","src/a.ts"]}`, want: []string{"scripts/build.ts", "src/a.ts"}},
	{name: "files src/a.ts, scripts/build.ts, include lib (the last files entry and include select)", tsconfig: `{"files":["src/a.ts","scripts/build.ts"],"include":["lib"]}`, want: []string{"lib/l.ts", "scripts/build.ts", "src/a.ts"}},
	{name: "files src/a.ts, exclude src (exclude never filters a files entry)", tsconfig: `{"files":["src/a.ts"],"exclude":["src"]}`, want: []string{"src/a.ts"}},
	{name: "files src/a.ts, dist/out.ts, exclude dist", tsconfig: `{"files":["src/a.ts","dist/out.ts"],"exclude":["dist"]}`, want: []string{"dist/out.ts", "src/a.ts"}},
	{name: "files src/a.ts, include src, exclude src", tsconfig: `{"files":["src/a.ts"],"include":["src"],"exclude":["src"]}`, want: []string{"src/a.ts"}},
	{name: "files src/a.ts, include src, exclude src/a.ts (the rest of src stays selected)", tsconfig: `{"files":["src/a.ts"],"include":["src"],"exclude":["src/a.ts"]}`, want: []string{"src/a.ts", "src/b.ts", "src/sub/s.ts", "src/x.tsx"}},
	{name: "files src/a.ts, include src, exclude **/*.ts (a glob exclude spares the files entry)", tsconfig: `{"files":["src/a.ts"],"include":["src"],"exclude":["**/*.ts"]}`, want: []string{"src/a.ts", "src/x.tsx"}},
	{name: "files src/*.ts (a files entry is a literal path, never a glob)", tsconfig: `{"files":["src/*.ts"]}`, want: []string{}},
	{name: "files src/?.ts, include lib (a ? in a files entry selects nothing)", tsconfig: `{"files":["src/?.ts"],"include":["lib"]}`, want: []string{"lib/l.ts"}},
	{name: "files **/*.ts (a ** in a files entry selects nothing)", tsconfig: `{"files":["**/*.ts"]}`, want: []string{}},
	{name: "files src/a.ts, src/*.ts, include lib (a glob entry beside a literal one)", tsconfig: `{"files":["src/a.ts","src/*.ts"],"include":["lib"]}`, want: []string{"lib/l.ts", "src/a.ts"}},
	{name: "include ** (a last component of ** selects nothing, TS5010)", tsconfig: `{"include":["**"]}`, want: []string{}},
	{name: "include src/** (a last component of ** selects nothing, TS5010)", tsconfig: `{"include":["src/**"]}`, want: []string{}},
	{name: "include src/**.ts (a ** inside a component is a single star)", tsconfig: `{"include":["src/**.ts"]}`, want: []string{"src/a.ts", "src/b.ts"}},
}

const (
	tscOracleQuietSource   = "export function f(x: { a: number }): void {\n}\n"
	tscOracleFindingSource = "export function f(x: { a: number }): void {\n  x.a = 1;\n}\n"
)

func writeTSCOracleTree(repo string, row tscOracleRow, source string) {
	GinkgoHelper()
	files := map[string]string{"tsconfig.json": row.tsconfig + "\n"}
	for path, content := range row.extraConfigs {
		files[path] = content + "\n"
	}
	for _, path := range tscOracleTree {
		files[path] = source
	}
	for path, content := range files {
		full := filepath.Join(repo, filepath.FromSlash(path))
		Expect(os.MkdirAll(filepath.Dir(full), 0o755)).To(Succeed())
		Expect(os.WriteFile(full, []byte(content), 0o644)).To(Succeed())
	}
}

func commitEverything(repo, message string) string {
	GinkgoHelper()
	for _, args := range [][]string{{"add", "-A"}, {"commit", "-m", message}} {
		command := exec.Command("git", args...)
		command.Dir = repo
		command.Env = commitEnv
		output, err := command.CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), "git %s: %s", args[0], output)
	}
	revision := exec.Command("git", "rev-parse", "HEAD")
	revision.Dir = repo
	output, err := revision.Output()
	Expect(err).NotTo(HaveOccurred())
	return strings.TrimSpace(string(output))
}

func analyzedPathsOf(report *codesignal.Report) []string {
	seen := map[string]bool{}
	paths := []string{}
	for _, signal := range report.Signals {
		if !seen[signal.Path] {
			seen[signal.Path] = true
			paths = append(paths, signal.Path)
		}
	}
	sort.Strings(paths)
	return paths
}

func tscOracleEntries() []TableEntry {
	entries := make([]TableEntry, 0, len(tscOracleRows))
	for _, row := range tscOracleRows {
		entries = append(entries, Entry(row.name, row))
	}
	return entries
}

var _ = Describe("coach codesignal: a tsconfig spec selects the files tsc selects (#937)", func() {
	DescribeTable("--baseline analyzes exactly the files tsc lists",
		func(row tscOracleRow) {
			repo := newTempGitRepo()
			writeTSCOracleTree(repo, row, tscOracleFindingSource)
			commitEverything(repo, "tree")

			report, _ := runCoachCodesignalBaseline(repo)

			Expect(pathsWithScope(report, "production")).To(Equal(nonTestFiles(row.want)))
		},
		tscOracleEntries(),
	)

	DescribeTable("--base analyzes exactly the changed files tsc lists",
		func(row tscOracleRow) {
			repo := newTempGitRepo()
			writeTSCOracleTree(repo, row, tscOracleQuietSource)
			base := commitEverything(repo, "base")
			writeTSCOracleTree(repo, row, tscOracleFindingSource)
			commitEverything(repo, "head")

			report, _ := runCoachCodesignal(repo, base)

			Expect(pathsWithScope(report, "production")).To(Equal(nonTestFiles(row.want)))
		},
		tscOracleEntries(),
	)
})
