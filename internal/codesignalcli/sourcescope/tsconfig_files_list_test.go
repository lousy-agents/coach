package sourcescope

import (
	"fmt"
	"strings"
	"testing"
)

// filesList is a tsconfig that lists count literal files, the first of which is src/listed.ts.
func filesList(count int) string {
	entries := make([]string, 0, count)
	entries = append(entries, `"src/listed.ts"`)
	for i := 1; i < count; i++ {
		entries = append(entries, fmt.Sprintf(`"gen/f%d.ts"`, i))
	}
	return `{"files":[` + strings.Join(entries, ",") + `]}`
}

func TestAConfigThatListsManyLiteralFilesIsEvaluatedUpToTheFilesLimit(t *testing.T) {
	atLimit := classifyTS(t, map[string]string{"tsconfig.json": filesList(100000)}, "src/listed.ts")
	overLimit := classifyTS(t, map[string]string{"tsconfig.json": filesList(100001)}, "src/listed.ts")

	if atLimit["src/listed.ts"] != Production {
		t.Errorf("a config of 100000 files labels src/listed.ts %q, want %q", atLimit["src/listed.ts"], Production)
	}
	if overLimit["src/listed.ts"] != Unknown {
		t.Errorf("a config of 100001 files labels src/listed.ts %q, want %q: it is not evaluated", overLimit["src/listed.ts"], Unknown)
	}
}

func TestALiteralFilesEntryMatchesWhateverSpellingNamesTheSameFile(t *testing.T) {
	spellings := []string{"src/listed.ts", "./src/listed.ts", "src//listed.ts", "src/./listed.ts", "lib/../src/listed.ts"}
	for _, spelling := range spellings {
		labels := classifyTS(t, map[string]string{"tsconfig.json": `{"files":["` + spelling + `"]}`}, "src/listed.ts", "src/other.ts")

		if labels["src/listed.ts"] != Production || labels["src/other.ts"] != Unknown {
			t.Errorf("files [%q] label = %v, want src/listed.ts %q and src/other.ts %q", spelling, labels, Production, Unknown)
		}
	}
}
