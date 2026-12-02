package projectmodel

import (
	"fmt"
	"strings"
	"testing"
	"testing/fstest"
)

// The repository chooses the names, so the number of extends targets forwarded is capped.
func TestSidecarCapsHowManyExtendsTargetsItForwards(t *testing.T) {
	const cap = 256
	snapshot := fstest.MapFS{
		"tsconfig.json": {Data: []byte(`{"extends":"./c0.json"}`)},
		"src/a.ts":      {Data: []byte("export const a = 1;\n")},
	}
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

// A config past the byte cap is not followed, so the collector never reads an unbounded file to find its extends.
func TestSidecarDoesNotFollowAnOversizedConfig(t *testing.T) {
	oversized := append([]byte(`{"extends":"./base.json"}`), make([]byte, 1<<20+1)...)
	checkExtendsForwarding(t, extendsForwardingCase{
		name: "a config past the byte cap is not followed",
		snapshot: fstest.MapFS{
			"tsconfig.json": {Data: oversized},
			"base.json":     {Data: []byte(`{}`)},
			"src/a.ts":      {Data: []byte("export const a = 1;\n")},
		},
		withhold: []string{"base.json"},
	})
}

// A config of exactly the byte cap is still followed, so the cap is an inclusive bound.
func TestSidecarFollowsAConfigAtTheByteCap(t *testing.T) {
	const extendsLine = `{"extends":"./base.json"}`
	atCap := append([]byte(extendsLine), make([]byte, 1<<20-len(extendsLine))...)
	checkExtendsForwarding(t, extendsForwardingCase{
		name: "a config of exactly the byte cap is followed",
		snapshot: fstest.MapFS{
			"tsconfig.json": {Data: atCap},
			"base.json":     {Data: []byte(`{}`)},
			"src/a.ts":      {Data: []byte("export const a = 1;\n")},
		},
		forward: []string{"base.json"},
	})
}
