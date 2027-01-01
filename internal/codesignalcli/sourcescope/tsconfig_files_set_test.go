package sourcescope

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTheFilesEntriesOfAConfigAreBuiltIntoASetOfNormalisedPaths(t *testing.T) {
	files := []string{"./src/a.ts", "lib/../src/b.ts"}

	set := tsConfig{Files: &files}.withFileSet().fileSet

	for _, want := range []string{"src/a.ts", "src/b.ts"} {
		if _, ok := set[want]; !ok {
			t.Errorf("the set lacks %q: %v", want, set)
		}
	}
}

func TestAConfigWithASetNamesFilesBySetAndNotByTheListAgain(t *testing.T) {
	files := []string{"src/listed.ts"}
	config := tsConfig{Files: &files, fileSet: map[string]struct{}{"src/other.ts": {}}}

	if config.namesFile("src/listed.ts") || !config.namesFile("src/other.ts") {
		t.Error("a config with a set names the files in the set, and no others")
	}
}

func TestAConfigReadFromAFileHasItsFilesInASet(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "tsconfig.json")
	if err := os.WriteFile(path, []byte(`{"files":["src/listed.ts"]}`), 0o644); err != nil {
		t.Fatal(err)
	}

	config, _, ok := loadReferencedTSConfig(root, path)
	set := config.fileSet
	if !ok {
		t.Fatal("the config is not read")
	}

	if _, ok := set["src/listed.ts"]; !ok {
		t.Errorf("a config read from a file has no set of its files: %v", set)
	}
}

func TestAConfigWithNoFilesNamesNoFile(t *testing.T) {
	if (tsConfig{}).namesFile("src/a.ts") || (tsConfig{}).withFileSet().namesFile("src/a.ts") {
		t.Error("a config that lists no files names none")
	}
}

func TestTheFilesBytesLimitIsExactlyTheTotalOfTheEntries(t *testing.T) {
	entry := strings.Repeat("a", maxTSConfigSpecBytes)
	count := maxTSConfigFilesBytes / maxTSConfigSpecBytes
	atLimit := make([]string, count)
	for i := range atLimit {
		atLimit[i] = entry
	}
	over := append(append([]string{}, atLimit...), "b")

	if !(tsConfig{Files: &atLimit}).withinSpecLimits() {
		t.Error("files totalling exactly the byte limit are within it")
	}
	if (tsConfig{Files: &over}).withinSpecLimits() {
		t.Error("files totalling one byte over the limit are not within it")
	}
}
