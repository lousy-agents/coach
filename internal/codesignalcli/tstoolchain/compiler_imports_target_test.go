//go:build unix

package tstoolchain

import (
	"os"
	"path/filepath"
	"testing"
)

func compilerWithManifest(t *testing.T, manifest string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "typescript")
	if err := os.MkdirAll(filepath.Join(dir, "dist"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "dist", "a.js"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestImportsThatNameFilesUnderThePackageDoNotLeaveIt(t *testing.T) {
	dir := compilerWithManifest(t, `{"imports":{"#a":"./dist/a.js","#enums/*":{"types":"./dist/*.d.ts","default":"./dist/*.js"},"#b":["./dist/a.js",{"node":"./dist/a.js"}]}}`)

	if manifestLeavesPackage(dir) {
		t.Fatal("manifestLeavesPackage = true, want imports that name files under the package accepted")
	}
}

func TestAnImportsTargetThatIsNotAFileUnderThePackageLeavesIt(t *testing.T) {
	for _, imports := range []string{
		`{"#a":"otherpkg/a.js"}`,
		`{"#a":"../a.js"}`,
		`{"#a":"/abs/a.js"}`,
		`{"#a":"https://example.com/a.js"}`,
		`{"#enums/*":{"types":"./dist/*.d.ts","default":"otherpkg/*.js"}}`,
		`{"#a":["./dist/a.js","otherpkg/a.js"]}`,
		`{"#a":{"node":{"import":"otherpkg/a.js"}}}`,
	} {
		if !manifestLeavesPackage(compilerWithManifest(t, `{"imports":`+imports+`}`)) {
			t.Errorf("manifestLeavesPackage(imports %s) = false, want true", imports)
		}
	}
}

func TestALiteralImportsTargetThatLinksOutsideThePackageLeavesIt(t *testing.T) {
	dir := compilerWithManifest(t, `{"imports":{"#a":"./dist/linked.js"}}`)
	outside := filepath.Join(t.TempDir(), "outside.js")
	if err := os.WriteFile(outside, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "dist", "linked.js")); err != nil {
		t.Fatal(err)
	}

	if !manifestLeavesPackage(dir) {
		t.Fatal("manifestLeavesPackage = false, want a literal imports target that links outside refused")
	}
}
