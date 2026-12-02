//go:build unix

package tstoolchain

import (
	"os"
	"path/filepath"
	"testing"
)

func TestATargetThatIsInvalidForNodeIsRefusedEvenWhenItLandsInsideThePackage(t *testing.T) {
	dir := compilerWithExports(t, `{"./unstable/sync":"./dist/../dist/a.js"}`)

	if !manifestLeavesPackage(dir) {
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
