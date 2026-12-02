//go:build unix

package tstoolchain

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOnlyATargetUnderThePackageIsAPackageTarget(t *testing.T) {
	accepted := []string{"./dist/api/sync/api.js", "./a.js", "./a/b/c.mjs"}
	refused := []string{"../a.js", "/abs/a.js", "a.js", "./", "./a//b.js", "./a/../b.js", "./a/./b.js", "./node_modules/a.js", "./NODE_MODULES/a.js", `./a\..\b.js`, "./%2e%2e/a.js", "https://example.com/a.js", ""}
	for _, target := range accepted {
		if !isPackageTarget(target) {
			t.Errorf("isPackageTarget(%q) = false, want true", target)
		}
	}
	for _, target := range refused {
		if isPackageTarget(target) {
			t.Errorf("isPackageTarget(%q) = true, want false", target)
		}
	}
}

func compilerWithExports(t *testing.T, exports string) (compilerDir string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "typescript")
	if err := os.MkdirAll(filepath.Join(dir, "dist"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "dist", "a.js"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"typescript","exports":`+exports+`}`), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestExportsThatNameFilesUnderThePackageDoNotLeaveIt(t *testing.T) {
	dir := compilerWithExports(t, `{"./unstable/sync":"./dist/a.js","./unstable/ast":{"node":"./dist/a.js","default":"./dist/a.js"},"./unstable/fs":"./dist/missing.js","./other":"../../x.js"}`)

	if exportsLeavePackage(dir) {
		t.Fatal("exportsLeavePackage = true, want the exports of the loaded subpaths accepted, a subpath nothing loads ignored")
	}
}

func TestEachLoadedSubpathAndEachConditionIsJudged(t *testing.T) {
	for _, exports := range []string{
		`{"./unstable/sync":"../x.js"}`,
		`{"./unstable/ast":"../x.js"}`,
		`{"./unstable/fs":"../x.js"}`,
		`{"./unstable/sync":{"node":"../x.js"}}`,
		`{"./unstable/sync":{"import":"../x.js"}}`,
		`{"./unstable/sync":{"default":"../x.js"}}`,
	} {
		if !exportsLeavePackage(compilerWithExports(t, exports)) {
			t.Errorf("exportsLeavePackage(%s) = false, want true", exports)
		}
	}
}

func TestAnExportsTargetWhoseLinkLeadsOutsideThePackageLeavesIt(t *testing.T) {
	dir := compilerWithExports(t, `{"./unstable/sync":"./dist/linked.js"}`)
	outside := filepath.Join(t.TempDir(), "outside.js")
	if err := os.WriteFile(outside, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "dist", "linked.js")); err != nil {
		t.Fatal(err)
	}

	if !exportsLeavePackage(dir) {
		t.Fatal("exportsLeavePackage = false, want a target that links outside the package refused")
	}
}

func TestAnExportsTargetWhoseLinkStaysInThePackageDoesNotLeaveIt(t *testing.T) {
	dir := compilerWithExports(t, `{"./unstable/sync":"./dist/linked.js"}`)
	if err := os.Symlink(filepath.Join(dir, "dist", "a.js"), filepath.Join(dir, "dist", "linked.js")); err != nil {
		t.Fatal(err)
	}

	if exportsLeavePackage(dir) {
		t.Fatal("exportsLeavePackage = true, want a link inside the package accepted")
	}
}

func TestAPackageJSONThatCannotBeReadOrParsedNamesNothing(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "typescript")
	broken := compilerWithExports(t, `{"./unstable/sync":"./dist/a.js"}`)
	if err := os.WriteFile(filepath.Join(broken, "package.json"), []byte("{ not json"), 0o644); err != nil {
		t.Fatal(err)
	}

	if exportsLeavePackage(missing) || exportsLeavePackage(broken) {
		t.Fatal("exportsLeavePackage = true for a package.json that is absent or unparseable, want false: it is judged where it is read")
	}
}

func TestATargetThatIsInvalidForNodeIsRefusedEvenWhenItLandsInsideThePackage(t *testing.T) {
	dir := compilerWithExports(t, `{"./unstable/sync":"./dist/../dist/a.js"}`)

	if !exportsLeavePackage(dir) {
		t.Fatal("exportsLeavePackage = false, want a target with a parent segment refused, though it resolves under the package")
	}
}

func TestAnInstalledCompilerWhoseExportsLeaveItsPackageIsNamedByItsPackageJSON(t *testing.T) {
	_, repo, _ := containmentFixture(t)
	compiler := filepath.Join(repo, "node_modules", "typescript")
	if err := os.MkdirAll(compiler, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(compiler, "package.json"), []byte(`{"exports":{"./unstable/sync":"../../pkg/a.js"}}`), 0o644); err != nil {
		t.Fatal(err)
	}

	if got := compilerLeavingRepository(repo, repo); got != "node_modules/typescript/package.json" {
		t.Fatalf("compilerLeavingRepository = %q, want the compiler's package.json", got)
	}
}
