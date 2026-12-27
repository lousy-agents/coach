package doctor_test

import (
	"fmt"
	"strings"
	"testing/fstest"
)

// ordinaryIgnoreLines are lines as people write them in a .gitignore for several languages, tools and systems at once.
const ordinaryIgnoreLines = `# Dependencies and builds
node_modules/
.pnp.*
.yarn/*
!.yarn/patches
!.yarn/plugins
dist/
build/
out/
target/
/bin/
**/obj/
*.o
*.so
*.dylib
*.dll
*.class
*.jar
!gradle/wrapper/gradle-wrapper.jar
__pycache__/
*.py[cod]
*$py.class
*.egg-info/
.eggs/
.venv/
venv/
.tox/
.nox/
.pytest_cache/
.mypy_cache/
.ruff_cache/
.gradle/
[Dd]ebug/
[Rr]elease/
[Bb]in/
x64/
*.user
*.suo
*_i.c
*.pdb
*.cache
!?*.[Cc]ache/
# Tools
.next/
.nuxt/
.turbo/
.parcel-cache
.eslintcache
*.tsbuildinfo
coverage/
.nyc_output
lcov.info
**/generated/**
**/__snapshots__/*.tmp
apps/*/public/build/
packages/**/lib/**/*.map
.terraform/
*.tfstate
*.tfstate.*
# Secrets and logs
.env
.env.*
!.env.example
*.pem
logs
*.log
npm-debug.log*
# Editors and systems
.idea/
*.iml
.vscode/*
!.vscode/settings.json
*.sw?
*~
.DS_Store
Thumbs.db
`

// ordinaryIgnoreFile is ordinaryIgnoreLines, and a line for each of many packages until it holds that many patterns.
func ordinaryIgnoreFile(patterns int) string {
	lines := new(strings.Builder)
	count := 0
	for line := range strings.Lines(ordinaryIgnoreLines) {
		if !strings.HasPrefix(line, "#") {
			count++
		}
		lines.WriteString(line)
	}
	for ; count < patterns; count++ {
		fmt.Fprintf(lines, []string{"/packages/pkg-%d/dist/\n", "packages/pkg-%d/**/*.gen.ts\n", "pkg-%d.log\n"}[count%3], count)
	}
	return lines.String()
}

// ordinaryRepository has about that many entries: packages of source files eight folders deep, each with a CLAUDE.md.
func ordinaryRepository(entries int, ignore string) *indexedFS {
	const perPackage = 50
	tree := fstest.MapFS{".gitignore": gitignore(ignore), "CLAUDE.md": file("# Working here\n")}
	for p := range entries / perPackage {
		home := fmt.Sprintf("services/team-%02d/apps/app-%03d/src/modules/package-%04d", p%40, p%200, p)
		tree[home+"/CLAUDE.md"] = file("# Package\n")
		for f := range 20 {
			tree[fmt.Sprintf("%s/part-%02d.ts", home, f)] = &fstest.MapFile{}
			tree[fmt.Sprintf("%s/tests/unit/part-%02d.test.ts", home, f)] = &fstest.MapFile{}
		}
	}
	return newIndexedFS(tree)
}
