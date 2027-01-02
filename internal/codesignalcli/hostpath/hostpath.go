// Package hostpath keeps coach, and every program it starts, from finding a
// program in the repository being scanned. A package manager, direnv or a tool
// manager can put a repository directory on PATH, and a name looked up there
// runs whatever the repository holds.
package hostpath

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
)

// startedTools are the names coach itself looks up on PATH.
var startedTools = []string{"git", "go", "node", "npm", "mise", "pnpm", "bun"}

// childTools are the further names that the programs coach starts look up.
var childTools = []string{"gcc", "g++", "cc", "c++", "clang", "clang++", "pkg-config", "gopackagesdriver", "sh", "bash", "env", "as", "ld", "ar", "ssh", "gfortran", "swig"}

// packageManagerVariables mark an environment a package manager built for a
// script or command it runs, into which it exports the repository's .npmrc,
// node-options among it.
var packageManagerVariables = []string{"npm_command", "npm_lifecycle_event", "npm_config_user_agent", "npm_execpath"}

// Confinement is what Confine took out of the environment.
type Confinement struct {
	// OnlyInRepository maps each tool coach starts that PATH offered only from
	// inside the repository to the directory that offered it.
	OnlyInRepository map[string]string
}

// Confine removes from this process's PATH every entry that is empty or
// relative, and every entry that leads into the repository holding
// workingDir or into one of its worktrees. Child processes inherit the
// result. It starts no program, so it can run before the first one.
func Confine(workingDir string) Confinement {
	repository := locate(workingDir)
	var kept, dropped []string
	for _, entry := range filepath.SplitList(os.Getenv("PATH")) {
		switch {
		case !filepath.IsAbs(entry):
		case repository.offers(entry):
			dropped = append(dropped, entry)
		default:
			kept = append(kept, entry)
		}
	}
	_ = os.Setenv("PATH", strings.Join(kept, string(os.PathListSeparator)))
	repository.confineVariables()

	only := map[string]string{}
	for _, tool := range startedTools {
		if _, found := firstHolding(kept, tool); found {
			continue
		}
		if dir, found := firstHolding(dropped, tool); found {
			only[tool] = dir
		}
	}
	return Confinement{OnlyInRepository: only}
}

func firstHolding(entries []string, tool string) (string, bool) {
	for _, entry := range entries {
		for _, suffix := range executableSuffixes {
			if isProgram(filepath.Join(entry, tool+suffix)) {
				return entry, true
			}
		}
	}
	return "", false
}

// offers reports whether looking a program up in entry can run a file of the
// repository: the entry lies in it, or holds a link into it under the name of
// a tool coach or one of its children starts.
func (r repository) offers(entry string) bool {
	if r.holds(entry) {
		return true
	}
	return slices.ContainsFunc(slices.Concat(startedTools, childTools), func(tool string) bool {
		return slices.ContainsFunc(executableSuffixes, func(suffix string) bool {
			target, err := filepath.EvalSymlinks(filepath.Join(entry, tool+suffix))
			return err == nil && r.holds(target)
		})
	})
}

// nodeVariables can make node load code. programVariables name a program, or
// flags and files that choose one, for go and the compilers it runs.
var (
	nodeVariables    = []string{"NODE_OPTIONS", "NODE_PATH", "NODE_COMPILE_CACHE"}
	programVariables = []string{"CC", "CXX", "FC", "AR", "PKG_CONFIG", "CGO_CFLAGS", "CGO_CXXFLAGS", "CGO_LDFLAGS", "GOFLAGS", "GOENV", "GOROOT",
		"GOCACHEPROG", "GOPACKAGESDRIVER", "BASH_ENV", "LD_PRELOAD", "LD_LIBRARY_PATH", "OPENSSL_CONF"}
)

func (r repository) confineVariables() {
	underManager := slices.ContainsFunc(packageManagerVariables, func(name string) bool { return os.Getenv(name) != "" })
	for _, name := range slices.Concat(nodeVariables, programVariables) {
		value := os.Getenv(name)
		// A relative GOENV names a file of whichever directory go runs in,
		// which can be a copy of the repository.
		relativeGoEnv := name == "GOENV" && value != "" && value != "off" && !filepath.IsAbs(value)
		if r.namedBy(value) || relativeGoEnv || underManager && slices.Contains(nodeVariables, name) {
			_ = os.Unsetenv(name)
		}
	}
}

// namedBy reports whether a variable's value names a file of the repository:
// as the whole value or an entry of a list, as a word of it, alone or joined
// to a flag as in -B/dir, or as a repository directory written inside it,
// which finds a path with a space in it.
func (r repository) namedBy(value string) bool {
	words := strings.FieldsFunc(value, func(c rune) bool {
		return unicode.IsSpace(c) || c == '=' || c == filepath.ListSeparator
	})
	for _, candidate := range append(filepath.SplitList(value), words...) {
		candidate = strings.Trim(candidate, `"'`)
		if at := strings.IndexByte(candidate, filepath.Separator); at >= 0 && strings.HasPrefix(candidate, "-") {
			candidate = candidate[at:]
		}
		if filepath.IsAbs(candidate) && r.holds(candidate) {
			return true
		}
	}
	return slices.ContainsFunc(r.roots, func(root string) bool { return writes(value, root) && r.holds(root) })
}

// writes reports whether value has root written in it as a whole path or as
// the start of a longer one, and not as the start of a sibling's name.
func writes(value, root string) bool {
	for {
		at := strings.Index(value, root)
		if at < 0 {
			return false
		}
		value = value[at+len(root):]
		if value == "" || strings.ContainsRune(string([]rune{filepath.Separator, filepath.ListSeparator, '/', ' ', '\t', '"', '\''}), rune(value[0])) {
			return true
		}
	}
}
