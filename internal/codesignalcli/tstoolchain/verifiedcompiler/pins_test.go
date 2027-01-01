package verifiedcompiler

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/lousy-agents/coach/internal/codesignalcli/tstoolchain"
)

type pinnedLockfile struct {
	Packages map[string]struct {
		Version   string `json:"version"`
		Resolved  string `json:"resolved"`
		Integrity string `json:"integrity"`
	} `json:"packages"`
}

func TestEverySupportedVersionShipsALockfileForIt(t *testing.T) {
	for _, version := range tstoolchain.SupportedTypescriptVersions {
		t.Run(version, func(t *testing.T) {
			pinned, err := loadPin(version)
			if err != nil {
				t.Fatal(err)
			}
			var lock pinnedLockfile
			if err := json.Unmarshal(pinned.packageLockJSON, &lock); err != nil {
				t.Fatal(err)
			}
			if got := lock.Packages["node_modules/typescript"].Version; got != version {
				t.Errorf("the lockfile resolves typescript %q", got)
			}
			for name, entry := range lock.Packages {
				if name == "" {
					continue
				}
				if !strings.HasPrefix(entry.Resolved, "https://registry.npmjs.org/") || !strings.HasPrefix(entry.Integrity, "sha512-") {
					t.Errorf("%s is not pinned to the npm registry with a sha512: %q %q", name, entry.Resolved, entry.Integrity)
				}
			}
		})
	}
}
