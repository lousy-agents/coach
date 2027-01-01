package verifiedcompiler

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/lousy-agents/coach/internal/codesignalcli/subprocess"
)

// MinimumNPMVersion is the oldest npm this package is verified to reject a
// tarball that does not match its lockfile with. npm 6 cannot read the
// lockfiles shipped here.
const MinimumNPMVersion = "8.14.0"

// hostNPM is an npm from the caller's PATH, with the PATH it is to run under.
type hostNPM struct {
	executable string
	path       string
}

// findHostNPM looks only at PATH entries outside repositoryRoot, so neither
// npm nor the node its launcher asks env for can be a file the scanned
// repository supplies: a surrounding `npm run`, direnv or a tool manager can
// each put a repository directory on PATH.
func findHostNPM(repositoryRoot string) (hostNPM, bool) {
	var kept []string
	for _, entry := range filepath.SplitList(os.Getenv("PATH")) {
		if filepath.IsAbs(entry) && !inside(repositoryRoot, entry) {
			kept = append(kept, entry)
		}
	}
	for _, entry := range kept {
		candidate := filepath.Join(entry, npmExecutableName)
		info, err := os.Stat(candidate)
		if err != nil || info.IsDir() || !executable(info) || inside(repositoryRoot, candidate) {
			continue
		}
		return hostNPM{executable: candidate, path: strings.Join(kept, string(os.PathListSeparator))}, true
	}
	return hostNPM{}, false
}

// inside reports whether name is root or lies under it, judged both as
// spelled and with links resolved.
func inside(root, name string) bool {
	if root == "" {
		return false
	}
	for _, r := range spellings(root) {
		for _, n := range spellings(name) {
			rel, err := filepath.Rel(r, n)
			if err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
				return true
			}
		}
	}
	return false
}

func spellings(name string) []string {
	abs, err := filepath.Abs(name)
	if err != nil {
		return nil
	}
	if resolved := resolveExisting(abs); resolved != abs {
		return []string{abs, resolved}
	}
	return []string{abs}
}

// resolveExisting follows the links of the part of abs that exists, so a
// directory not yet created is judged by where it would be created.
func resolveExisting(abs string) string {
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		return resolved
	}
	parent := filepath.Dir(abs)
	if parent == abs {
		return abs
	}
	return filepath.Join(resolveExisting(parent), filepath.Base(abs))
}

// packageManagerVariables mark an environment a package manager built for a
// script or command it runs.
var packageManagerVariables = []string{"npm_command", "npm_lifecycle_event", "npm_config_user_agent", "npm_execpath"}

// environment is the person's own, so their registry, proxy and CA settings
// apply, without NODE_OPTIONS, NODE_PATH and NODE_COMPILE_CACHE, which can load
// code into npm and which a package manager points into the repository. Under a package manager, the
// repository's .npmrc has been exported as npm_config_ variables, including
// which user and global config files to read, so all of them are dropped and
// npm reads the person's default files.
func (n hostNPM) environment() []string {
	underManager := slices.ContainsFunc(packageManagerVariables, func(name string) bool { return os.Getenv(name) != "" })
	env := []string{}
	for _, entry := range os.Environ() {
		name, _, _ := strings.Cut(entry, "=")
		lower := strings.ToLower(name)
		switch {
		case lower == "path", lower == "node_options", lower == "node_path", lower == "node_compile_cache":
		case underManager && strings.HasPrefix(lower, "npm_config_"):
		default:
			env = append(env, entry)
		}
	}
	return append(env, "PATH="+n.path)
}

func (n hostNPM) version(ctx context.Context, dir string) (string, error) {
	data, exitErr, err := subprocess.ProbeAt(ctx, 30*time.Second, 4<<10, dir, n.environment(), n.executable, "--version")
	if err == nil {
		err = exitErr
	}
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}

func olderThanMinimum(version string) bool {
	got, want := versionNumbers(version), versionNumbers(MinimumNPMVersion)
	for i := range want {
		if got[i] != want[i] {
			return got[i] < want[i]
		}
	}
	return false
}

func versionNumbers(version string) (numbers [3]int) {
	core, _, _ := strings.Cut(version, "-")
	for i, part := range strings.SplitN(core, ".", 3) {
		numbers[i], _ = strconv.Atoi(part)
	}
	return numbers
}
