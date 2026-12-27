package doctor_test

import (
	"maps"
	"path"
	"slices"
)

// sessionModel goes through a small repository as Claude Code 2.1.358 was seen to (docs/doctor/claude-code-load-set.md), in
// the plainest way: each session by itself, remembering nothing. It holds the files each file names; one that names itself
// is empty.
type sessionModel struct {
	files  map[string][]string
	loaded map[string]bool
}

func (m sessionModel) isBlank(name string) bool { return slices.Contains(m.files[name], name) }

// sessionReading is one way through the files, which reads each once. What it reads is loaded when it loads.
type sessionReading struct {
	model sessionModel
	met   map[string]bool
	loads bool
}

func (m sessionModel) reading() *sessionReading {
	return &sessionReading{model: m, met: map[string]bool{}, loads: true}
}

func (r *sessionReading) read(name string, hop int) {
	targets, there := r.model.files[name]
	if !there || r.met[name] {
		return
	}
	r.met[name] = true
	if r.loads {
		r.model.loaded[name] = true
	}
	if hop == 4 || r.model.isBlank(name) {
		return
	}
	for _, target := range targets {
		r.read(target, hop+1)
	}
}

func inFolder(folder string, names ...string) []string {
	paths := []string{}
	for _, name := range names {
		paths = append(paths, path.Join(folder, name))
	}
	return paths
}

// stoodIn reports whether a memory file of folder that the session has not met gives text.
func (m sessionModel) stoodIn(folder string, met map[string]bool) bool {
	return slices.ContainsFunc(inFolder(folder, "CLAUDE.md", ".claude/CLAUDE.md", "CLAUDE.local.md"), func(name string) bool {
		_, there := m.files[name]
		return there && !m.isBlank(name) && !met[name]
	})
}

// session is one in which Claude Code reads a file in the last of folders, each in the one before it, below the root.
func (m sessionModel) session(folders []string) {
	memory, named, agents := m.reading(), m.reading(), m.reading()
	named.loads = false
	isRootOpen := !m.stoodIn(".", nil)
	for _, folder := range folders {
		isOpen := !m.stoodIn(folder, named.met)
		for _, name := range inFolder(folder, "CLAUDE.md", ".claude/CLAUDE.md", "CLAUDE.local.md") {
			memory.read(name, 0)
			named.read(name, 0)
		}
		memory.read(path.Join(folder, ".claude/rules/r.md"), 0)
		agents.loads = isOpen
		if isRootOpen {
			agents.read(path.Join(folder, "AGENTS.md"), 0)
			agents.read(path.Join(folder, ".claude/AGENTS.md"), 0)
		}
	}
}

func (m sessionModel) sessions() []string {
	m.session([]string{"."})
	m.session([]string{"a"})
	m.session([]string{"a", "a/.claude"})
	m.session([]string{"a", "a/b"})
	m.session([]string{"a", "a/b", "a/b/.claude"})
	m.session([]string{"a", "a/b", "a/b/c"})
	m.session([]string{"q"})
	return slices.Sorted(maps.Keys(m.loaded))
}
