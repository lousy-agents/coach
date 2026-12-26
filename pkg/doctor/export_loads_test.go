package doctor

import (
	"context"
	"maps"
	"slices"
)

// RunHearingLoads runs in and returns, with the report, the real files the run takes Claude Code to load: its memory files
// and the AGENTS.md files it reads, and what they import.
func RunHearingLoads(in Input) (Report, []string) {
	var a analyzer
	loaded := []string{}
	report, _, err := a.runListening(context.Background(), in, hearing{onChecked: func(w *walker) { loaded = loadedReals(w) }})
	if err != nil {
		panic(err)
	}
	return report, loaded
}

// loadedReals returns, sorted, the real files that w loaded by themselves or through an import.
func loadedReals(w *walker) []string {
	loaded := slices.Collect(maps.Keys(w.imports.loadedAt))
	for _, edge := range w.imports.edges {
		if edge.fact.Status == EdgeOK {
			loaded = append(loaded, edge.fact.To)
		}
	}
	slices.Sort(loaded)
	return append([]string{}, slices.Compact(loaded)...)
}

// InstructionFormatOf returns the instruction format of the file at path, or "" for one that is no instruction file.
func InstructionFormatOf(path string) string { return mustBuiltinSpec().instructionFormatOf(path) }
