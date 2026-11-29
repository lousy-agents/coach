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
	pinnedTypeScriptKey = "de53312d32f569012274c2d6fbab3a619837151b9c4b5adfe00982002ea95c7d"
	pinnedGoKey         = "47676d88ef552f9abe3b6955060987526a02db885df9550779633046f7c8c28f"
	pinnedProgramID     = "3b3c120f0f2524c2e470707f9a79c5c380b4fbb49f9a5a3c07d394bc37eed5aa"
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
