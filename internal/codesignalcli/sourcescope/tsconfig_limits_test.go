package sourcescope

import (
	"fmt"
	"strings"
	"testing"
)

func includeList(count int, entry func(i int) string) string {
	entries := make([]string, 0, count)
	for i := 0; i < count; i++ {
		entries = append(entries, fmt.Sprintf("%q", entry(i)))
	}
	return `{"include":[` + strings.Join(entries, ",") + `]}`
}

func TestAConfigAtTheEntryLimitIsEvaluatedAndOneOverIsNot(t *testing.T) {
	entry := func(i int) string { return fmt.Sprintf("p%d", i) }
	atLimit := classifyTS(t, map[string]string{"tsconfig.json": includeList(maxTSConfigSpecs, entry)}, "p0/x.ts", "other/y.ts")
	overLimit := classifyTS(t, map[string]string{"tsconfig.json": includeList(maxTSConfigSpecs+1, entry)}, "p0/x.ts", "other/y.ts")

	if atLimit["p0/x.ts"] != Production {
		t.Errorf("a config of %d entries labels p0/x.ts %q, want %q: the control must show that evaluating the config changes the label", maxTSConfigSpecs, atLimit["p0/x.ts"], Production)
	}
	if overLimit["p0/x.ts"] != Unknown {
		t.Errorf("a config of %d entries labels p0/x.ts %q, want %q: it is not evaluated", maxTSConfigSpecs+1, overLimit["p0/x.ts"], Unknown)
	}
}

func TestAnEntryAtTheLengthLimitIsEvaluatedAndOneByteOverIsNot(t *testing.T) {
	at := strings.Repeat("a/", (maxTSConfigSpecBytes-len("x.ts"))/2) + "x.ts"
	over := "b" + at
	atLimit := classifyTS(t, map[string]string{"tsconfig.json": `{"include":["` + at + `"]}`}, at)
	overLimit := classifyTS(t, map[string]string{"tsconfig.json": `{"include":["` + over + `"]}`}, over)

	if atLimit[at] != Production {
		t.Errorf("an entry of %d bytes labels its file %q, want %q", len(at), atLimit[at], Production)
	}
	if overLimit[over] != Unknown {
		t.Errorf("an entry of %d bytes labels its file %q, want %q", len(over), overLimit[over], Unknown)
	}
}

func TestEveryKindOfEntryCountsTowardTheLimit(t *testing.T) {
	half := maxTSConfigSpecs/2 + 1
	config := `{"include":[` + quotedList(half, "i") + `],"exclude":[` + quotedList(half, "e") + `]}`

	labels := classifyTS(t, map[string]string{"tsconfig.json": config}, "i0/x.ts")

	if labels["i0/x.ts"] != Unknown {
		t.Errorf("include and exclude entries together over the limit label i0/x.ts %q, want %q", labels["i0/x.ts"], Unknown)
	}
}

func TestAFilesListLongerThanThePatternLimitIsStillEvaluated(t *testing.T) {
	config := `{"files":[` + quotedList(maxTSConfigSpecs+1, "f") + `]}`

	labels := classifyTS(t, map[string]string{"tsconfig.json": config}, "f0")

	if labels["f0"] != Production {
		t.Errorf("a files list longer than the pattern limit labels f0 %q, want %q: literal files are looked up, not compiled", labels["f0"], Production)
	}
}

func TestAConfigWhoseFilesBytesAreOverTheLimitIsNotEvaluated(t *testing.T) {
	long := strings.Repeat("a/", (maxTSConfigSpecBytes-len("x.ts"))/2) + "x.ts"
	entries := make([]string, 0, maxTSConfigFilesBytes/len(long)+2)
	entries = append(entries, `"src/listed.ts"`)
	for i := 0; i <= maxTSConfigFilesBytes/len(long); i++ {
		entries = append(entries, fmt.Sprintf(`"%d%s"`, i%10, long[1:]))
	}
	config := `{"files":[` + strings.Join(entries, ",") + `]}`

	labels := classifyTS(t, map[string]string{"tsconfig.json": config}, "src/listed.ts")

	if labels["src/listed.ts"] != Unknown {
		t.Errorf("a files list past the byte limit labels src/listed.ts %q, want %q", labels["src/listed.ts"], Unknown)
	}
}

func quotedList(count int, prefix string) string {
	entries := make([]string, 0, count)
	for i := 0; i < count; i++ {
		entries = append(entries, fmt.Sprintf("%q", fmt.Sprintf("%s%d", prefix, i)))
	}
	return strings.Join(entries, ",")
}
