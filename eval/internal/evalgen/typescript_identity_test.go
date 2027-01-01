package evalgen_test

import (
	"testing"

	"github.com/lousy-agents/coach/eval/internal/evalgen"
)

// identityCell and the values below pin which versions feed the TypeScript cache key and the TypeScript stream seed.
// A change to anything the Go generator shares (vocabulary, route, policy writer, hook) bumps evalgen.GeneratorVersion,
// and must then change both values; a TypeScript-only change bumps evalgen.TypeScriptGeneratorVersion and does the
// same. Update them together with the version, and read the diff of the trees.
var identityCell = evalgen.Cell{Layers: 4, Packages: 3, Entry: "method", Depth: 3, Field: "nested", Direction: "write", Trap: "complexity"}

const (
	pinnedTypeScriptKey = "351b6dd8d12ca263e8d88a7552a655c604ca639baba7cc865d1f3d543b4cd5cb"
	pinnedGoKey         = "71712cf35cdcbc761e59e2e9b0a8080a7c3653f3a4f7b3aa0b36f3b3ff2a8ff3"
	pinnedProgramID     = "d56a47a742793d5442ff8b2cc69cf6777e2c855023adb8c00e351fd9a942ad60"
)

func TestTheCacheKeysOfBothLanguagesArePinned(t *testing.T) {
	if got := evalgen.Key(evalgen.LanguageTypeScript, identityCell, 3, "tuning", ""); got != pinnedTypeScriptKey {
		t.Errorf("TypeScript key = %s, want %s", got, pinnedTypeScriptKey)
	}
	if got := evalgen.Key(evalgen.LanguageGo, identityCell, 3, "tuning", ""); got != pinnedGoKey {
		t.Errorf("Go key = %s, want %s", got, pinnedGoKey)
	}
}

func TestTheTypeScriptStreamIsSeededWithBothGeneratorVersions(t *testing.T) {
	program, err := evalgen.GenerateTypeScript(identityCell, 3)
	if err != nil {
		t.Fatal(err)
	}

	if program.ID != pinnedProgramID {
		t.Errorf("program_id = %s, want %s", program.ID, pinnedProgramID)
	}
}
