// Package verifiedcompiler fetches a supported TypeScript compiler from the
// public npm registry into a coach-owned cache directory outside any
// scanned repository, verifying every file against a pinned lockfile this
// binary ships, and hands callers that cache copy instead of trusting
// whatever bytes a scanned repository's own node_modules/typescript holds.
//
// Each supported version's pins/<version>/package.json and
// package-lock.json are generated once with `npm install
// --package-lock-only` against the real registry and checked with `npm
// audit signatures` before being committed here (see
// mise's typescript-pin-refresh task). `npm ci --ignore-scripts` then
// refuses to materialize anything whose published integrity hash does not
// match that lockfile -- that check, not a runtime registry call, is what
// makes a tampered or substituted package fail closed.
package verifiedcompiler

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

//go:embed pins
var pinsFS embed.FS

// ErrUnsupportedVersion is returned when no pinned package.json/package-lock.json pair ships for the requested version.
var ErrUnsupportedVersion = errors.New("coach: no pinned npm lockfile for this TypeScript version")

// ErrNPMNotFound is returned when no usable npm executable is on PATH,
// or the only one found resolves inside the scanned repository (for
// example its own node_modules/.bin, which a package-manager child
// process's PATH can prepend) and is therefore never trusted.
var ErrNPMNotFound = errors.New("coach: no npm executable on PATH outside the scanned repository")

// ErrOffline is returned when nothing is cached yet for this version and the npm fetch could not reach a registry.
var ErrOffline = errors.New("coach: TypeScript could not be fetched and nothing is cached for this version")

// VerifyError wraps a failed npm ci/audit run with its captured output, trimmed to a bounded size.
type VerifyError struct {
	Version string
	Stderr  string
	Err     error
}

func (e *VerifyError) Error() string {
	return fmt.Sprintf("coach: verifying TypeScript %s: %v: %s", e.Version, e.Err, e.Stderr)
}

func (e *VerifyError) Unwrap() error { return e.Err }

const maxCapturedOutput = 4 << 10

// Materialized is a verified TypeScript install outside any scanned repository: the compiler package directory and
// its platform-native sibling directory, both to be used exactly as a project-origin candidate's would be.
type Materialized struct {
	CompilerDir string
	NativeDir   string
}

// npmPathResolver is a test seam.
var npmPathResolver = exec.LookPath

// Ensure returns a verified, cached install of version, fetching and
// verifying it with npm on first use. repositoryRoot is never read from
// and is used only to refuse an npm resolved from inside it.
func Ensure(ctx context.Context, version, repositoryRoot, cacheRoot string) (Materialized, error) {
	pin, err := loadPin(version)
	if err != nil {
		return Materialized{}, err
	}

	versionDir := filepath.Join(cacheRoot, "typescript", version)
	nativeName := nativePackageUnscopedName()
	if materialized, ok := verifiedCacheHit(versionDir, version, nativeName); ok {
		return materialized, nil
	}

	npmPath, npmErr := resolveTrustedNPM(repositoryRoot)
	if npmErr != nil {
		return Materialized{}, npmErr
	}

	scratch, err := os.MkdirTemp("", "coach-ts-verify-*")
	if err != nil {
		return Materialized{}, fmt.Errorf("coach: creating TypeScript verification scratch directory: %w", err)
	}
	defer os.RemoveAll(scratch)

	if err := os.WriteFile(filepath.Join(scratch, "package.json"), pin.packageJSON, 0o644); err != nil {
		return Materialized{}, fmt.Errorf("coach: writing pinned package.json: %w", err)
	}
	if err := os.WriteFile(filepath.Join(scratch, "package-lock.json"), pin.packageLockJSON, 0o644); err != nil {
		return Materialized{}, fmt.Errorf("coach: writing pinned package-lock.json: %w", err)
	}

	if err := runNPM(ctx, npmPath, scratch, "ci", "--ignore-scripts", "--no-audit", "--no-fund"); err != nil {
		if isOfflineNPMFailure(err) {
			return Materialized{}, fmt.Errorf("%w: %w", ErrOffline, err)
		}
		return Materialized{}, err
	}

	installedVersion, exists, unreadable := readTypescriptVersionAt(filepath.Join(scratch, "node_modules", "typescript"))
	if unreadable || !exists || installedVersion != version {
		return Materialized{}, fmt.Errorf("coach: npm ci installed TypeScript %q, expected %q", installedVersion, version)
	}

	if err := os.MkdirAll(filepath.Dir(versionDir), 0o755); err != nil {
		return Materialized{}, fmt.Errorf("coach: preparing TypeScript verification cache directory: %w", err)
	}
	// Atomic from this process's point of view: a concurrent coach process
	// verifying the same version races harmlessly, since both install from
	// the identical pinned lockfile; whichever rename lands first wins and
	// the loser's scratch directory is removed by its own defer.
	if err := os.Rename(filepath.Join(scratch, "node_modules"), versionDir); err != nil {
		if !os.IsExist(err) && !errors.Is(err, fs.ErrExist) {
			if _, statErr := os.Stat(versionDir); statErr != nil {
				return Materialized{}, fmt.Errorf("coach: caching verified TypeScript install: %w", err)
			}
		}
	}

	materialized, ok := verifiedCacheHit(versionDir, version, nativeName)
	if !ok {
		return Materialized{}, fmt.Errorf("coach: verified TypeScript install at %s is missing its native package %q after caching", versionDir, nativeName)
	}
	return materialized, nil
}

func verifiedCacheHit(versionDir, version, nativeName string) (Materialized, bool) {
	compilerDir := filepath.Join(versionDir, "typescript")
	installed, exists, unreadable := readTypescriptVersionAt(compilerDir)
	if unreadable || !exists || installed != version {
		return Materialized{}, false
	}
	nativeDir := filepath.Join(versionDir, "@typescript", nativeName)
	if info, err := os.Stat(nativeDir); err != nil || !info.IsDir() {
		return Materialized{}, false
	}
	return Materialized{CompilerDir: compilerDir, NativeDir: nativeDir}, true
}

// resolveTrustedNPM finds npm on PATH and refuses one that resolves inside
// repositoryRoot: a package-manager child process (`npm run ...`) can
// prepend a repository's own node_modules/.bin to PATH, and an npm
// executable under the scanned repository's control is exactly what this
// package exists to never trust.
func resolveTrustedNPM(repositoryRoot string) (string, error) {
	path, err := npmPathResolver("npm")
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrNPMNotFound, err)
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrNPMNotFound, err)
	}
	if repositoryRoot != "" {
		root, err := filepath.Abs(repositoryRoot)
		if err == nil && (abs == root || strings.HasPrefix(abs, root+string(filepath.Separator))) {
			return "", fmt.Errorf("%w: %s resolves inside the scanned repository", ErrNPMNotFound, abs)
		}
	}
	return abs, nil
}

func runNPM(ctx context.Context, npmPath, dir string, args ...string) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, npmPath, args...)
	cmd.Dir = dir
	cmd.Env = os.Environ()
	var stderr strings.Builder
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		captured := stderr.String()
		if len(captured) > maxCapturedOutput {
			captured = captured[:maxCapturedOutput] + "..."
		}
		return &VerifyError{Stderr: captured, Err: err}
	}
	return nil
}

func isOfflineNPMFailure(err error) bool {
	var verifyErr *VerifyError
	if !errors.As(err, &verifyErr) {
		return false
	}
	lower := strings.ToLower(verifyErr.Stderr)
	for _, marker := range []string{"enotfound", "econnrefused", "etimedout", "network", "offline"} {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}

func nativePackageUnscopedName() string {
	return "typescript-" + runtime.GOOS + "-" + npmArch()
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
