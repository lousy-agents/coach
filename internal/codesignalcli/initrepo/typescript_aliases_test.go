package initrepo

import (
	"maps"
	"slices"
	"testing"
	"testing/fstest"
)

func TestPathsTargetsThatNameAPackageByItsBuild(t *testing.T) {
	snapshot := fstest.MapFS{"packages/core/src/index.ts": {}}
	packages := map[string]manifest{"packages/core": {Name: "@x/core"}}
	for target, built := range map[string]bool{
		"packages/core/dist/index": true,
		"packages/core/dist/*":     true,
		"packages/*/dist":          true,
		"packages/core/src/index":  false,
		"packages/core/src/*":      false,
		"packages/*/src":           false,
		"packages/*":               false,
		"packages/core":            false,
		"*":                        false,
		"vendor/dist/index":        false,
	} {
		got := map[string]bool{}
		noteBuilt(snapshot, target, packages, got)
		if got["packages/core"] != built {
			t.Errorf("%s: got %v, want %v", target, got["packages/core"], built)
		}
	}
}

func TestOtherNamesOfAPackage(t *testing.T) {
	packages := map[string]manifest{"packages/core": {Name: "@x/core"}}
	declared := declarations{manifests: map[string]nameTable{
		"packages/app": {
			Dependencies: map[string]string{
				"aliased": "workspace:@x/core@*", "registry": "npm:@x/core", "linked": "link:../core",
				"filed": "file:../core", "@x/core": "workspace:*", "ranged": "workspace:^1.0.0",
				"outside": "file:../../../core", "elsewhere": "npm:other@1",
			},
			Imports: map[string]any{"#k": "@x/core", "#deep/*": "@x/core/*", "#own": "./src/k.js"},
		},
	}}
	want := []string{"#deep", "#k", "aliased", "filed", "linked", "registry"}
	if got := slices.Sorted(maps.Keys(declared.otherNames(packages))); !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
