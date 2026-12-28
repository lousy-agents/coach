package latency_test

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"testing/fstest"
)

// madeRepository is a repository of exactly the given number of entries, folders and links included: agent files at the
// root and in some of the packages, rules, commands and skills, some of them behind links, and packages of source files
// seven to nine folders deep, because os.Root resolves each path from the root again. It is the same on every call.
func madeRepository(entries int) *repository {
	r := newRepository()
	r.addAgentFiles(entries)
	for p := 0; r.size()+entriesPerPackage <= entries; p++ {
		r.addPackage(p)
	}
	r.fillUpTo(entries)
	return r
}

func (r *repository) fillUpTo(entries int) {
	for f := 0; r.size() < entries; f++ {
		r.add(fmt.Sprintf("changelog-%02d.txt", f), "Released.\n")
	}
}

type repository struct {
	files   fstest.MapFS
	folders map[string]bool
}

func newRepository() *repository {
	return &repository{files: fstest.MapFS{}, folders: map[string]bool{".": true}}
}

// size is how many entries a walk of the repository examines; the root is not one.
func (r *repository) size() int { return len(r.files) + len(r.folders) - 1 }

func (r *repository) add(name, content string) {
	r.files[name] = &fstest.MapFile{Data: []byte(content), Mode: 0o644}
	r.addFolder(path.Dir(name))
}

func (r *repository) addLink(name, target string) {
	r.files[name] = &fstest.MapFile{Data: []byte(target), Mode: fs.ModeSymlink | 0o777}
	r.addFolder(path.Dir(name))
}

func (r *repository) addFolder(name string) {
	for ; !r.folders[name]; name = path.Dir(name) {
		r.folders[name] = true
	}
}

const (
	entriesPerSkill        = 250
	mostSkills             = 40
	entriesPerPackage      = 40
	packagesPerTeam        = 40
	packagesPerApp         = 8
	packagesPerContextFile = 8
)

func (r *repository) addAgentFiles(entries int) {
	r.add("CLAUDE.md", "@AGENTS.md\n@docs/testing.md\n@docs/removed.md\n\n"+prose("Working here", 40))
	r.add("AGENTS.md", prose("Web shop", 120))
	r.add("docs/testing.md", prose("Testing", 30))
	r.add("docs/style.md", prose("Style", 30))
	r.add(".gitignore", "node_modules/\ndist/\n*.log\n.env*\n!.env.example\ncoverage/\n/build/\n**/generated/**\n*.tsbuildinfo\n.cache/\n")
	r.add(".github/copilot-instructions.md", prose("Copilot", 40))
	r.add(".claude/settings.json", `{"permissions": {"allow": ["Bash(npm test)"]}}`+"\n")
	for s := range min(max(entries/entriesPerSkill, 2), mostSkills) {
		r.addSkill(s)
	}
}

func (r *repository) addSkill(s int) {
	home := fmt.Sprintf(".agents/skills/task-%02d", s)
	r.add(home+"/SKILL.md", fmt.Sprintf("---\nname: task-%02d\ndescription: Does task %d. Use when asked for it.\n---\n", s, s)+prose("Task", 40)+"\nRead @docs/style.md before you start.\n")
	r.add(home+"/reference.md", prose("Reference", 40))
	r.addLink(fmt.Sprintf(".claude/skills/task-%02d", s), "../../"+home)
	r.add(fmt.Sprintf(".claude/rules/rule-%02d.md", s), fmt.Sprintf("---\npaths:\n  - \"services/team-%02d/**/*.ts\"\n---\n", s)+prose("Rule", 20))
	r.add(fmt.Sprintf(".claude/commands/command-%02d.md", s), "---\ndescription: Runs it.\n---\nRead @docs/testing.md, then run it for $ARGUMENTS.\n"+prose("Command", 20))
	r.add(fmt.Sprintf(".github/instructions/part-%02d.instructions.md", s), fmt.Sprintf("---\napplyTo: \"services/team-%02d/**\"\n---\n", s)+prose("Part", 20))
}

func madePackage(p int) string {
	return fmt.Sprintf("services/team-%02d/apps/app-%03d/src/modules/package-%04d", p/packagesPerTeam, p/packagesPerApp, p)
}

func (r *repository) addPackage(p int) {
	home := madePackage(p)
	switch p % packagesPerContextFile {
	case 0:
		r.add(home+"/CLAUDE.md", "@notes.md\n\n"+prose("Package", 30))
		r.add(home+"/notes.md", prose("Notes", 10))
	case 4:
		r.add(home+"/AGENTS.md", prose("Package", 30))
	}
	r.add(home+"/index.ts", "export {};\n")
	for f := range 12 {
		r.add(fmt.Sprintf("%s/part-%02d.ts", home, f), "export const part = 1;\n")
		r.add(fmt.Sprintf("%s/tests/unit/part-%02d.test.ts", home, f), "import {} from \"vitest\";\n")
	}
	for f := range 6 {
		r.add(fmt.Sprintf("%s/store/table-%02d.sql", home, f), "select 1;\n")
	}
}

// writeTo makes the repository in an empty folder on the disk.
func (r *repository) writeTo(dir string) error {
	for folder := range r.folders {
		if err := os.MkdirAll(filepath.Join(dir, filepath.FromSlash(folder)), 0o755); err != nil {
			return err
		}
	}
	for name, file := range r.files {
		if err := writeEntry(filepath.Join(dir, filepath.FromSlash(name)), file); err != nil {
			return err
		}
	}
	return nil
}

func writeEntry(name string, file *fstest.MapFile) error {
	if file.Mode&fs.ModeSymlink != 0 {
		return os.Symlink(filepath.FromSlash(string(file.Data)), name)
	}
	return os.WriteFile(name, file.Data, 0o644)
}
