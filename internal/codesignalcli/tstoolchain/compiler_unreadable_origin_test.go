package tstoolchain

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/lousy-agents/coach/internal/codesignalcli/compilerstubs"
)

// An unreadable project package makes the project origin ineligible, so the scan falls through to mise. Setup fails
// only when no origin is eligible.
func TestEvaluateCompilerOriginsFallsThroughFromUnreadableProjectPackageToMise(t *testing.T) {
	dir := t.TempDir()
	supported := NewestSupportedTypescriptVersion()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"devDependencies":{"typescript":"`+supported+`"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "node_modules", "typescript"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "node_modules", "typescript", "package.json"), []byte("{bad"), 0o644); err != nil {
		t.Fatal(err)
	}
	compilerDir := writeFakeCompilerInstall(t, t.TempDir(), supported)
	stubGlobalMise(t, supported)

	aggregate := EvaluateOrigins(miseInstalling(supported, compilerDir), dir, []string{"."})
	if aggregate.Winner == nil {
		t.Fatalf("winner = nil, want mise's copy once the unreadable project package is ineligible; candidates=%+v", aggregate.candidates)
	}
	if aggregate.Winner.Origin != OriginMiseGlobal {
		t.Errorf("winner origin = %q, want %q", aggregate.Winner.Origin, OriginMiseGlobal)
	}
}

func TestEvaluateCompilerOriginsHasNoWinnerOnlyWhenNoOriginIsEligible(t *testing.T) {
	dir := t.TempDir()
	supported := NewestSupportedTypescriptVersion()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"devDependencies":{"typescript":"`+supported+`"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "node_modules", "typescript"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "node_modules", "typescript", "package.json"), []byte("{bad"), 0o644); err != nil {
		t.Fatal(err)
	}
	original := DetectGlobalMiseTypescriptVersion
	t.Cleanup(func() { DetectGlobalMiseTypescriptVersion = original })
	DetectGlobalMiseTypescriptVersion = func(context.Context) (string, bool) { return "", false }
	nothing := CompilerSources{Locate: func(context.Context, string) (string, bool) { return "", false }, Digests: compilerstubs.Digests}

	aggregate := EvaluateOrigins(nothing, dir, []string{"."})
	if aggregate.Winner != nil {
		t.Errorf("winner = %+v, want none when the project package is unreadable and no mise copy exists", aggregate.Winner)
	}
}
