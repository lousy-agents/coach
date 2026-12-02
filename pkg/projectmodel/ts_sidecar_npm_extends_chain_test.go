package projectmodel

import (
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
)

func TestNameNpmPackageExtendsKeepsTheCompilersTextForAChainPastTheWalkBound(t *testing.T) {
	test := npmExtendsCase{name: "past the bound", diagnostic: Diagnostic{Code: "ts_config_diagnostic", Message: npmNotFound, Path: chainConfig(0)}, snapshot: longChain(maxTSSidecarExtendsTargets + 10), renamed: false}

	expectRenamed(t, test)
}

// longChain is configs c0.json to c<length>.json, each extending the next, and the last one extending the package.
func longChain(length int) fstest.MapFS {
	chain := fstest.MapFS{}
	for i := 0; i < length; i++ {
		chain[chainConfig(i)] = &fstest.MapFile{Data: []byte(`{"extends":"./` + chainConfig(i+1) + `"}`)}
	}
	chain[chainConfig(length)] = &fstest.MapFile{Data: []byte(npmConfig)}
	return chain
}

func chainConfig(i int) string { return "c" + strconv.Itoa(i) + ".json" }

func TestNameNpmPackageExtendsNamesTheConfigNearestTheLeafThenTheFirstListed(t *testing.T) {
	tests := []struct {
		name     string
		snapshot fstest.MapFS
		want     string
	}{
		{"two bases at the same depth: the first listed", fstest.MapFS{
			npmConfigDir: {Data: []byte(`{"extends":["./a.json","./b.json"]}`)},
			"a.json":     {Data: []byte(npmConfig)},
			"b.json":     {Data: []byte(npmConfig)},
		}, "a.json extends"},
		{"a deeper base listed first and a nearer one second: the nearer", fstest.MapFS{
			npmConfigDir: {Data: []byte(`{"extends":["./a.json","./b.json"]}`)},
			"a.json":     {Data: []byte(`{"extends":"./deep.json"}`)},
			"deep.json":  {Data: []byte(npmConfig)},
			"b.json":     {Data: []byte(npmConfig)},
		}, "b.json extends"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) { expectNamedConfig(t, test.snapshot, test.want) })
	}
}

func expectNamedConfig(t *testing.T, snapshot fstest.MapFS, want string) {
	t.Helper()
	model := Model{Coverage: Coverage{Diagnostics: []Diagnostic{configDiagnostic(npmNotFound)}}}

	got := nameNpmPackageExtends(model, snapshot).Coverage.Diagnostics[0].Message

	if !strings.HasPrefix(got, want) {
		t.Fatalf("want a message that starts %q, got %q", want, got)
	}
}

func TestNameNpmPackageExtendsSaysWhatTheScanAnalysedInAll(t *testing.T) {
	tests := []struct {
		name   string
		counts map[string]int
		want   string
	}{
		{"none", map[string]int{"files_analyzed": 0}, "The project analysis read no file with the settings Coach could read."},
		{"one", map[string]int{"files_analyzed": 1}, "The project analysis read 1 file, using only the settings Coach could read."},
		{"several", map[string]int{"files_analyzed": 2}, "The project analysis read 2 files, using only the settings Coach could read."},
		{"no count", nil, ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) { expectScanAnalysed(t, test.counts, test.want) })
	}
}

func expectScanAnalysed(t *testing.T, counts map[string]int, want string) {
	t.Helper()
	model := Model{Coverage: Coverage{Counts: counts, Diagnostics: []Diagnostic{configDiagnostic(npmNotFound)}}}

	got := nameNpmPackageExtends(model, npmSnapshot(npmConfig)).Coverage.Diagnostics[0].Message

	if want != "" && !strings.Contains(got, want) {
		t.Fatalf("want %q in %q", want, got)
	}
	if strings.Contains(got, "project rules ran") || strings.Contains(got, "still analysed") {
		t.Fatalf("the message says nothing about which project or which rules: %q", got)
	}
	if want == "" && strings.Contains(got, "The project analysis read") {
		t.Fatalf("a model with no count says nothing about what was analysed: %q", got)
	}
}

func TestNameNpmPackageExtendsDoesNotClaimDefaultSettings(t *testing.T) {
	model := Model{Coverage: Coverage{Diagnostics: []Diagnostic{configDiagnostic(npmNotFound)}}}

	got := nameNpmPackageExtends(model, npmSnapshot(npmConfig)).Coverage.Diagnostics[0].Message

	if strings.Contains(got, "default compiler settings") || !strings.Contains(got, "the settings this configuration states itself") {
		t.Fatalf("a config with its own compilerOptions is read with them, not with defaults: %q", got)
	}
}
