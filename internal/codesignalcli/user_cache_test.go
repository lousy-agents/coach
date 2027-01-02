package codesignalcli

import (
	"path/filepath"
	"testing"
)

// The cache errors tell the person to set XDG_CACHE_HOME, which os.UserCacheDir reads on neither macOS nor
// Windows, so the platform's directory here stands for theirs.
func TestAnAbsoluteXDGCacheHomeIsTheCacheRootOnEveryPlatform(t *testing.T) {
	platform := filepath.Join(t.TempDir(), "Library", "Caches")
	chosen := filepath.Join(t.TempDir(), "chosen")
	cases := []struct{ name, set, want string }{
		{"absolute", chosen, chosen},
		{"unset", "", platform},
		{"relative", "relative/cache", platform},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := userCacheRoot(c.set, func() (string, error) { return platform, nil })

			if err != nil || got != c.want {
				t.Errorf("userCacheRoot(%q) = %q, %v; want %q", c.set, got, err, c.want)
			}
		})
	}
}
