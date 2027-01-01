// Package verifiedcompiler fetches a supported TypeScript compiler with the
// caller's npm into a cache outside the scanned repository, and hands callers
// that copy, so a repository's own node_modules is never run.
//
// Each pins/<version> directory holds a package.json and package-lock.json
// whose registry signatures were checked with `npm audit signatures` when
// they were added. `npm ci` refuses a tarball that does not match the
// integrity the lockfile pins, whichever registry or mirror serves it.
package verifiedcompiler

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/lousy-agents/coach/internal/codesignalcli/hostpath"
)

//go:embed pins
var pinsFS embed.FS

// Notice receives the one line that says a download is starting.
var Notice io.Writer = os.Stderr

const fetchWallTime = 5 * time.Minute

// Materialized is a fetched compiler package directory and its platform
// package directory.
type Materialized struct {
	CompilerDir string
	NativeDir   string
}

// FetchError is a compiler that could not be supplied. Message names one next
// step.
type FetchError struct {
	Message string
}

func (e *FetchError) Error() string { return "typescript_fetch_failed: " + e.Message }

func fetchFailed(format string, args ...any) error {
	return &FetchError{Message: fmt.Sprintf(format, args...)}
}

// Ensure returns the cached install of version under cacheRoot, fetching it
// on first use. Nothing under repositoryRoot is used to do so.
func Ensure(ctx context.Context, version, repositoryRoot, cacheRoot string) (Materialized, error) {
	pinned, err := loadPin(version)
	if err != nil {
		return Materialized{}, err
	}
	if !filepath.IsAbs(cacheRoot) || inside(repositoryRoot, cacheRoot) || hostpath.Supplies(repositoryRoot, resolveExisting(cacheRoot)) {
		return Materialized{}, fetchFailed("the cache directory %q is inside the scanned repository or relative; set XDG_CACHE_HOME to a directory outside it, then rerun", cacheRoot)
	}

	digest := sha256.Sum256(pinned.packageLockJSON)
	installDir := filepath.Join(cacheRoot, "typescript", version+"-"+runtime.GOOS+"-"+runtime.GOARCH+"-"+hex.EncodeToString(digest[:8]))
	if found, ok := cachedAt(installDir, version); ok {
		return found, nil
	}

	if err := os.MkdirAll(filepath.Dir(installDir), 0o700); err != nil {
		return Materialized{}, fetchFailed("cannot create the cache directory %q; set XDG_CACHE_HOME to a writable directory, then rerun", filepath.Dir(installDir))
	}
	staging, err := os.MkdirTemp(filepath.Dir(installDir), "staging-")
	if err != nil {
		return Materialized{}, fetchFailed("cannot write to %q; set XDG_CACHE_HOME to a writable directory, then rerun", filepath.Dir(installDir))
	}
	defer os.RemoveAll(staging)

	if err := fetch(ctx, version, repositoryRoot, staging, pinned); err != nil {
		return Materialized{}, err
	}
	if _, ok := installedAt(staging, version); !ok {
		return Materialized{}, fetchFailed("npm did not install TypeScript %s and its %s platform package; remove any npm setting that omits optional dependencies, then rerun", version, nativePackageUnscopedName())
	}

	if err := writeFileDigests(staging); err != nil {
		return Materialized{}, fetchFailed("cannot write to %q: %v", staging, err)
	}

	// A concurrent scan installs the same pinned bytes, so losing the rename
	// to it is success. A directory left incomplete is replaced.
	if err := os.Rename(staging, installDir); err != nil {
		if _, ok := cachedAt(installDir, version); !ok {
			_ = os.RemoveAll(installDir)
			if err := os.Rename(staging, installDir); err != nil {
				return Materialized{}, fetchFailed("cannot store TypeScript in %q; remove that directory, then rerun", installDir)
			}
		}
	}
	found, ok := cachedAt(installDir, version)
	if !ok {
		return Materialized{}, fetchFailed("the cached TypeScript in %q is incomplete; remove that directory, then rerun", installDir)
	}
	return found, nil
}

func fetch(ctx context.Context, version, repositoryRoot, staging string, pinned pin) error {
	npm, ok := findHostNPM(repositoryRoot)
	if !ok {
		return fetchFailed("coach needs npm %s or later on PATH, outside the scanned repository, to fetch TypeScript %s; install it, then rerun", MinimumNPMVersion, version)
	}
	for name, data := range map[string][]byte{"package.json": pinned.packageJSON, "package-lock.json": pinned.packageLockJSON} {
		if err := os.WriteFile(filepath.Join(staging, name), data, 0o600); err != nil {
			return fetchFailed("cannot write to %q: %v", staging, err)
		}
	}
	found, err := npm.version(ctx, staging)
	if err != nil {
		return fetchFailed("%s --version failed (%v); repair that npm or put npm %s or later first on PATH, then rerun", npm.executable, err, MinimumNPMVersion)
	}
	if olderThanMinimum(found) {
		return fetchFailed("npm %s on PATH is too old to fetch TypeScript %s; install npm %s or later, then rerun", found, version, MinimumNPMVersion)
	}

	fmt.Fprintf(Notice, "coach codesignal: downloading TypeScript %s with npm %s into coach's cache (first use only)\n", version, found)
	ctx, cancel := context.WithTimeout(ctx, fetchWallTime)
	defer cancel()
	cmd := exec.CommandContext(ctx, npm.executable, "ci",
		"--ignore-scripts", "--no-audit", "--no-fund", "--include=optional", "--global=false",
		"--workspaces=false", "--package-lock=true", "--package-lock-only=false", "--dry-run=false",
		"--fetch-retries=1", "--fetch-timeout=30000")
	cmd.Dir = staging
	cmd.Env = npm.environment()
	cmd.WaitDelay = 5 * time.Second
	output := &boundedOutput{}
	cmd.Stdout, cmd.Stderr = output, output
	if err := cmd.Run(); err != nil {
		if strings.Contains(output.String(), "EINTEGRITY") {
			return fetchFailed("the registry or mirror npm uses served something other than the published TypeScript %s (EINTEGRITY); point npm at a registry that serves the published package, then rerun", version)
		}
		return fetchFailed("npm could not fetch TypeScript %s (%s); check the network or your npm registry setting, then rerun", version, output.code(err))
	}
	return nil
}

func installedAt(dir, version string) (Materialized, bool) {
	modules := filepath.Join(dir, "node_modules")
	found := Materialized{
		CompilerDir: filepath.Join(modules, "typescript"),
		NativeDir:   filepath.Join(modules, "@typescript", nativePackageUnscopedName()),
	}
	installed, exists, unreadable := readTypescriptVersionAt(found.CompilerDir)
	if unreadable || !exists || installed != version {
		return Materialized{}, false
	}
	if _, err := os.Stat(filepath.Join(found.NativeDir, "lib")); err != nil {
		return Materialized{}, false
	}
	return found, true
}

func nativePackageUnscopedName() string {
	return "typescript-" + npmPlatform() + "-" + npmArch()
}

func npmPlatform() string {
	if runtime.GOOS == "windows" {
		return "win32"
	}
	return runtime.GOOS
}

func npmArch() string {
	switch runtime.GOARCH {
	case "amd64":
		return "x64"
	case "386":
		return "ia32"
	default:
		return runtime.GOARCH
	}
}
