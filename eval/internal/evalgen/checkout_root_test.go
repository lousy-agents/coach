package evalgen_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/lousy-agents/coach/eval/internal/evalgen"
)

func TestTheCheckoutIsFoundFromARelativeStart(t *testing.T) {
	for name, start := range map[string]string{"the working directory": ".", "a parent of it": "../.."} {
		t.Run(name, func(t *testing.T) { expectCompilerFoundFrom(t, start) })
	}
}

func expectCompilerFoundFrom(t *testing.T, start string) {
	t.Helper()
	t.Setenv("EVAL_TSC", "")
	tsc := checkoutWithCompiler(t)

	tools, err := evalgen.ResolveTypeScriptTools(start)

	if err != nil {
		t.Fatalf("a checkout that holds the compiler, searched from %q: %v", start, err)
	}
	want, _ := filepath.EvalSymlinks(tsc)
	got, _ := filepath.EvalSymlinks(tools.TSC)
	if got != want {
		t.Errorf("the compiler is %s, want %s", got, want)
	}
}

// checkoutWithCompiler makes a checkout whose js/semantics holds a compiler of the pinned version, makes the
// working directory a directory of its eval module, and returns the compiler's path.
func checkoutWithCompiler(t *testing.T) string {
	t.Helper()
	checkout := t.TempDir()
	inner := filepath.Join(checkout, "eval", "cmd", "inner")
	bin := filepath.Join(checkout, "js", "semantics", "node_modules", ".bin")
	mustMakeDirectories(t, inner, bin)
	if err := os.WriteFile(filepath.Join(checkout, "eval", "go.mod"), []byte("module x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	tsc := writeScript(t, bin, "tsc", "echo 'Version "+evalgen.PinnedTypeScript+"'")
	t.Chdir(inner)
	return tsc
}

func mustMakeDirectories(t *testing.T, directories ...string) {
	t.Helper()
	for _, directory := range directories {
		if err := os.MkdirAll(directory, 0o755); err != nil {
			t.Fatal(err)
		}
	}
}
