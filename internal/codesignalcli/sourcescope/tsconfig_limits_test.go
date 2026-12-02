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

func TestAConfigWhoseFilesListIsOverTheLimitIsNotEvaluated(t *testing.T) {
	config := `{"files":[` + quotedList(maxTSConfigSpecs+1, "f") + `]}`

	labels := classifyTS(t, map[string]string{"tsconfig.json": config}, "f0")

	if labels["f0"] != Unknown {
		t.Errorf("a files list over the limit labels f0 %q, want %q", labels["f0"], Unknown)
	}
}

func TestConfigsPastTheSnapshotBudgetAreNotEvaluated(t *testing.T) {
	perConfig := maxTSConfigSpecs
	configs := maxSnapshotTSConfigSpecs/perConfig + 1
	files := map[string]string{}
	var probes []string
	for i := 0; i < configs; i++ {
		dir := fmt.Sprintf("c%02d", i)
		files[dir+"/tsconfig.json"] = `{"include":[` + quotedList(perConfig-1, "q") + `,"src"]}`
		probes = append(probes, dir+"/src/x.ts")
	}

	labels := classifyTS(t, files, probes...)

	if labels[probes[0]] != Production {
		t.Errorf("the first config labels its file %q, want %q: the control must show that evaluating a config changes the label", labels[probes[0]], Production)
	}
	if lastWithin := probes[len(probes)-2]; labels[lastWithin] != Production {
		t.Errorf("the config that spends the snapshot's budget exactly labels its file %q, want %q", labels[lastWithin], Production)
	}
	if last := probes[len(probes)-1]; labels[last] != Unknown {
		t.Errorf("a config past the snapshot's budget labels its file %q, want %q", labels[last], Unknown)
	}
}

func quotedList(count int, prefix string) string {
	entries := make([]string, 0, count)
	for i := 0; i < count; i++ {
		entries = append(entries, fmt.Sprintf("%q", fmt.Sprintf("%s%d", prefix, i)))
	}
	return strings.Join(entries, ",")
}

func TestAnEntryOverTheLengthLimitInExcludeOrFilesMakesTheConfigNotEvaluated(t *testing.T) {
	long := strings.Repeat("a/", maxTSConfigSpecBytes/2) + "x.ts"
	tests := map[string]string{
		"exclude": `{"include":["src"],"exclude":["` + long + `"]}`,
		"files":   `{"include":["src"],"files":["` + long + `"]}`,
	}
	for name, config := range tests {
		labels := classifyTS(t, map[string]string{"tsconfig.json": config}, "src/x.ts")

		if labels["src/x.ts"] != Unknown {
			t.Errorf("a long entry in %s labels src/x.ts %q, want %q", name, labels["src/x.ts"], Unknown)
		}
	}
}
