//go:build unix

package tstoolchain

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAFieldSpelledInAnotherCaseIsRefusedWhateverItHolds(t *testing.T) {
	for _, manifest := range []string{
		`{"Exports":{"./unstable/sync":"./dist/a.js"}}`,
		`{"EXPORTS":{}}`,
		`{"Imports":{"#a":"./dist/a.js"}}`,
		`{"exports":{"./unstable/sync":"../x.js"},"Exports":{"./unstable/sync":"./dist/a.js"}}`,
	} {
		if !manifestLeavesPackage(compilerWithManifest(t, manifest)) {
			t.Errorf("manifestLeavesPackage(%s) = false, want a field in another case refused", manifest)
		}
	}
}

func TestATargetIsReadWithTheCharactersAURLParserDropsRemoved(t *testing.T) {
	for _, target := range []string{"./.\t./a.js", "./.\n./a.js", "./.\r./a.js", "./dist/.\t./.\t./a.js"} {
		if isPackageTarget(target) {
			t.Errorf("isPackageTarget(%q) = true, want the parent segment read through the character a URL parser drops", target)
		}
	}
	if !isPackageTarget("./dist/a\t.js") {
		t.Error("a tab inside a file name does not make a target invalid")
	}
}

func TestATargetWithACharacterAURLParserDropsIsJudgedByThePathItNames(t *testing.T) {
	dir := compilerWithManifest(t, "{\"exports\":{\"./unstable/sync\":\"./di\\tst/linked.js\"}}")
	outside := filepath.Join(t.TempDir(), "outside.js")
	if err := os.WriteFile(outside, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "dist", "linked.js")); err != nil {
		t.Fatal(err)
	}

	if !manifestLeavesPackage(dir) {
		t.Fatal("manifestLeavesPackage = false, want the target judged by the path a URL parser reads, which links outside")
	}
}
