package sourcescope

import (
	"fmt"
	"testing"
)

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

func TestConfigsPastTheSnapshotsFilesBudgetAreNotEvaluated(t *testing.T) {
	perConfig := maxTSConfigFiles
	configs := maxSnapshotTSConfigFiles/perConfig + 1
	files := map[string]string{}
	var probes []string
	for i := 0; i < configs; i++ {
		dir := fmt.Sprintf("c%02d", i)
		files[dir+"/tsconfig.json"] = `{"files":["src/listed.ts",` + quotedList(perConfig-1, "g") + `]}`
		probes = append(probes, dir+"/src/listed.ts")
	}

	labels := classifyTS(t, files, probes...)

	if labels[probes[0]] != Production || labels[probes[len(probes)-2]] != Production {
		t.Errorf("configs within the files budget label %v, want %q", labels, Production)
	}
	if last := probes[len(probes)-1]; labels[last] != Unknown {
		t.Errorf("a config past the files budget labels its file %q, want %q", labels[last], Unknown)
	}
}
