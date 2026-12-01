package configauthoring

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/lousy-agents/coach/internal/codesignalcli/internal/gitfixture"
	"github.com/lousy-agents/coach/pkg/projectmodel"
)

// coverageSourcesRepo is a repository whose HEAD tracks the TypeScript sources the coverage preview matches against, with a
// usable compiler installed beside it, so the sources can be determined.
func coverageSourcesRepo(t *testing.T) string {
	t.Helper()
	dir := gitfixture.Init(t)
	gitfixture.CommitFile(t, dir, "package.json", `{"devDependencies":{"typescript":"7.0.2"}}`+"\n")
	gitfixture.CommitFile(t, dir, "tsconfig.json", `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"}}`+"\n")
	gitfixture.CommitFile(t, dir, "apps/api/a.ts", "export const A = 1;\n")
	gitfixture.CommitFile(t, dir, "apps/web/w.ts", "export const W = 1;\n")
	gitfixture.CommitFile(t, dir, "libs/shared/x.ts", "export const X = 1;\n")
	gitfixture.CommitFile(t, dir, "libsx/legacy/y.ts", "export const Y = 1;\n")
	writeUsableTypeScriptCompiler(t, dir, "7.0.2")
	return dir
}

func writeUsableTypeScriptCompiler(t *testing.T, dir, version string) {
	t.Helper()
	unscoped := fmt.Sprintf("typescript-%s-%s", runtime.GOOS, npmArchForFixture())
	files := map[string]string{
		filepath.Join(dir, "node_modules", "typescript", "package.json"):            fmt.Sprintf(`{"name":"typescript","version":%q}`+"\n", version),
		filepath.Join(dir, "node_modules", "@typescript", unscoped, "package.json"): fmt.Sprintf(`{"name":%q,"version":%q}`+"\n", "@typescript/"+unscoped, version),
	}
	for path, contents := range files {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// runAuthoringIn runs the guided authoring prompts for the repository dir, as runAuthoring does with no repository.
func runAuthoringIn(t *testing.T, dir string, discovered projectmodel.TSRootDiscoveryResult, lines ...string) (Result, string) {
	t.Helper()
	out := &bytes.Buffer{}
	in := strings.NewReader(strings.Join(lines, "\n") + "\n")
	return Author(dir, in, out, out, discovered, "", false, false, readRepositorySources), out.String()
}

// npmArchForFixture is the architecture part of the native compiler package's name, as npm writes it.
func npmArchForFixture() string {
	switch runtime.GOARCH {
	case "amd64":
		return "x64"
	case "386":
		return "ia32"
	default:
		return runtime.GOARCH
	}
}
