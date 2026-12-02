package projectmodel

import (
	"fmt"
	"strings"
	"testing"
	"testing/fstest"
)

func forwardedPaths(t *testing.T, snapshot fstest.MapFS) []string {
	t.Helper()
	collected := collectTSSidecarFiles(snapshot, []string{"."}, GoBudgets{})
	paths := make([]string, 0, len(collected.files))
	for _, file := range collected.files {
		paths = append(paths, file.Path)
	}
	return paths
}

func containsPath(paths []string, want string) bool {
	for _, p := range paths {
		if p == want {
			return true
		}
	}
	return false
}

func TestSidecarForwardsAnExtendsTargetNotNamedTSConfig(t *testing.T) {
	paths := forwardedPaths(t, fstest.MapFS{
		"tsconfig.json":     {Data: []byte(`{"extends":"./configs/base.json"}`)},
		"configs/base.json": {Data: []byte(`{"include":["../src"]}`)},
		"src/a.ts":          {Data: []byte("export const a = 1;\n")},
	})
	if !containsPath(paths, "configs/base.json") {
		t.Fatalf("the base the config extends is forwarded so the sidecar can read it, got %v", paths)
	}
}

func TestSidecarFollowsAnExtendsChainThroughTargets(t *testing.T) {
	paths := forwardedPaths(t, fstest.MapFS{
		"tsconfig.json":    {Data: []byte(`{"extends":"./base.json"}`)},
		"base.json":        {Data: []byte(`{"extends":"./shared/root.json"}`)},
		"shared/root.json": {Data: []byte(`{"compilerOptions":{}}`)},
		"src/a.ts":         {Data: []byte("export const a = 1;\n")},
	})
	if !containsPath(paths, "shared/root.json") {
		t.Fatalf("a base that extends another is followed to the end of the chain, got %v", paths)
	}
}

func TestSidecarNeverForwardsAnExtendsTargetUnderNodeModules(t *testing.T) {
	paths := forwardedPaths(t, fstest.MapFS{
		"tsconfig.json":              {Data: []byte(`{"extends":"./node_modules/pkg/base.json"}`)},
		"node_modules/pkg/base.json": {Data: []byte(`{"include":["src"]}`)},
		"src/a.ts":                   {Data: []byte("export const a = 1;\n")},
	})
	if containsPath(paths, "node_modules/pkg/base.json") {
		t.Fatalf("nothing under node_modules is forwarded, got %v", paths)
	}
}

func TestSidecarNeverForwardsAnExtendsTargetOutsideTheSnapshot(t *testing.T) {
	paths := forwardedPaths(t, fstest.MapFS{
		"pkg/tsconfig.json": {Data: []byte(`{"extends":"../../outside.json"}`)},
		"outside.json":      {Data: []byte(`{}`)},
		"pkg/src/a.ts":      {Data: []byte("export const a = 1;\n")},
	})
	if containsPath(paths, "outside.json") {
		t.Fatalf("a target that climbs out of the snapshot is not forwarded, got %v", paths)
	}
}

func TestSidecarFollowsACycleOfExtendsOnce(t *testing.T) {
	paths := forwardedPaths(t, fstest.MapFS{
		"tsconfig.json": {Data: []byte(`{"extends":"./a.json"}`)},
		"a.json":        {Data: []byte(`{"extends":"./b.json"}`)},
		"b.json":        {Data: []byte(`{"extends":"./a.json"}`)},
	})
	if !containsPath(paths, "a.json") || !containsPath(paths, "b.json") {
		t.Fatalf("both members of a cycle are forwarded, each once, got %v", paths)
	}
}

// The repository chooses the names, so the number of extends targets forwarded is capped.
func TestSidecarCapsHowManyExtendsTargetsItForwards(t *testing.T) {
	const cap = 256
	snapshot := fstest.MapFS{"tsconfig.json": {Data: []byte(`{"extends":"./c0.json"}`)}, "src/a.ts": {Data: []byte("export const a = 1;\n")}}
	for i := 0; i < cap+50; i++ {
		snapshot[fmt.Sprintf("c%d.json", i)] = &fstest.MapFile{Data: []byte(fmt.Sprintf(`{"extends":"./c%d.json"}`, i+1))}
	}
	targets := 0
	for _, p := range forwardedPaths(t, snapshot) {
		if strings.HasPrefix(p, "c") && strings.HasSuffix(p, ".json") {
			targets++
		}
	}
	if targets != cap {
		t.Fatalf("forwarded extends targets = %d, want the cap %d", targets, cap)
	}
}

// A config past the byte cap is not followed, so the sidecar reports the base it cannot read rather than the collector
// reading an unbounded file.
func TestSidecarDoesNotFollowAnOversizedConfig(t *testing.T) {
	oversized := append([]byte(`{"extends":"./base.json"}`), make([]byte, 1<<20+1)...)
	paths := forwardedPaths(t, fstest.MapFS{
		"tsconfig.json": {Data: oversized},
		"base.json":     {Data: []byte(`{}`)},
		"src/a.ts":      {Data: []byte("export const a = 1;\n")},
	})
	if containsPath(paths, "base.json") {
		t.Fatalf("a config past the byte cap is not followed, got %v", paths)
	}
}
