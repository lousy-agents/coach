package codesignal

import (
	"fmt"
	"maps"
	"strings"
)

// maxNamedSinkImplementations bounds how many implementations the evidence of an interface sink names.
const maxNamedSinkImplementations = 5

// withSinkImplementations is machineEvidence plus, for a sink that is an interface method whose implementations are
// all pinned sinks, those implementations under "sink_implementations". A pinned sink has none and adds nothing.
func withSinkImplementations(machineEvidence map[string]string, implementations []string) map[string]string {
	if len(implementations) == 0 {
		return machineEvidence
	}
	list := strings.Join(implementations, ", ")
	if len(implementations) > maxNamedSinkImplementations {
		list = fmt.Sprintf("%s, and %d more", strings.Join(implementations[:maxNamedSinkImplementations], ", "), len(implementations)-maxNamedSinkImplementations)
	}
	extended := maps.Clone(machineEvidence)
	extended["sink_implementations"] = list
	return extended
}

// sinkImplementationsClause is what the evidence adds after an interface sink: that its implementations are all
// pinned sinks, naming them.
func sinkImplementationsClause(machineEvidence map[string]string) string {
	list, ok := machineEvidence["sink_implementations"]
	if !ok {
		return ""
	}
	return ", whose implementations are all pinned sinks: " + list + ","
}
