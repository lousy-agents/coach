//go:build unix

package sourcescope

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lousy-agents/coach/internal/codesignalcli/boundedfs"
)

// jsonConfigOfSize is a JSON object of exactly size bytes that selects src, so a read of it shows in how files are labelled.
func jsonConfigOfSize(size int) string {
	const frame = `{"include":["src"],"pad":""}`
	return `{"include":["src"],"pad":"` + strings.Repeat("x", size-len(frame)) + `"}`
}

func readConfigIn(t *testing.T, name string, prepare func(path string)) (tsConfig, bool, error) {
	t.Helper()
	root := t.TempDir()
	path := filepath.Join(root, name)
	prepare(path)
	return readTSConfigFile(root, path)
}

func writeConfigOfSize(t *testing.T, path string, size int) {
	t.Helper()
	if err := os.WriteFile(path, []byte(jsonConfigOfSize(size)), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestAConfigAtTheCapIsReadAndOneByteOverIsNot(t *testing.T) {
	_, atCapFound, atCapErr := readConfigIn(t, "tsconfig.json", func(path string) { writeConfigOfSize(t, path, boundedfs.MaxConfigBytes) })
	_, overFound, overErr := readConfigIn(t, "tsconfig.json", func(path string) { writeConfigOfSize(t, path, boundedfs.MaxConfigBytes+1) })

	if atCapErr != nil || !atCapFound {
		t.Errorf("a config of exactly %d bytes = (found %v, %v), want it read", boundedfs.MaxConfigBytes, atCapFound, atCapErr)
	}
	if !errors.Is(overErr, boundedfs.ErrTooLarge) || overFound {
		t.Errorf("a config of %d bytes = (found %v, %v), want boundedfs.ErrTooLarge and not read", boundedfs.MaxConfigBytes+1, overFound, overErr)
	}
}

func TestAConfigOverTheCapContributesNothingAndTheConfigsAfterItAreStillRead(t *testing.T) {
	labels := classifyTS(t, map[string]string{
		"a/tsconfig.json": jsonConfigOfSize(boundedfs.MaxConfigBytes + 1),
		"b/tsconfig.json": `{"include":["src"]}`,
	}, "b/src/x.ts", "b/other/z.ts")

	want := map[string]string{"b/src/x.ts": Production, "b/other/z.ts": Unknown}
	for path, label := range want {
		if labels[path] != label {
			t.Errorf("%s = %q, want %q", path, labels[path], label)
		}
	}
}

func TestAnExtendedBaseOverTheCapContributesNothing(t *testing.T) {
	read := classifyTS(t, map[string]string{
		"tsconfig.json": `{"extends":"./base.json"}`,
		"base.json":     jsonConfigOfSize(boundedfs.MaxConfigBytes),
	}, "other/z.ts")
	notRead := classifyTS(t, map[string]string{
		"tsconfig.json": `{"extends":"./base.json"}`,
		"base.json":     jsonConfigOfSize(boundedfs.MaxConfigBytes + 1),
	}, "other/z.ts")

	if read["other/z.ts"] != Unknown {
		t.Fatalf("a base of %d bytes labels other/z.ts %q, want %q: the control must show that reading the base changes the label", boundedfs.MaxConfigBytes, read["other/z.ts"], Unknown)
	}
	if notRead["other/z.ts"] == Unknown {
		t.Errorf("a base over the cap labels other/z.ts %q, want it not read", notRead["other/z.ts"])
	}
}

func TestAConfigThatIsNotThereIsNotFoundAndIsNotAnError(t *testing.T) {
	_, found, err := readConfigIn(t, "tsconfig.json", func(string) {})

	if found || err != nil {
		t.Errorf("a missing config = (found %v, %v), want not found and no error", found, err)
	}
}
