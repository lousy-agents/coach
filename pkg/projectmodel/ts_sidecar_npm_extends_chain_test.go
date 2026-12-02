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

func TestNameNpmPackageExtendsDoesNotSayFilesWereAnalysedWhenNoneWere(t *testing.T) {
	model := Model{Coverage: Coverage{Counts: map[string]int{"files_analyzed": 0}, Diagnostics: []Diagnostic{configDiagnostic(npmNotFound)}}}

	got := nameNpmPackageExtends(model, npmSnapshot(npmConfig)).Coverage.Diagnostics[0].Message

	if strings.Contains(got, "still analysed") || !strings.Contains(got, "No file of this project was analysed") {
		t.Fatalf("with no file analysed the message says so: %q", got)
	}
}

func TestNameNpmPackageExtendsSaysFilesWereAnalysedWhenSomeWere(t *testing.T) {
	model := Model{Coverage: Coverage{Counts: map[string]int{"files_analyzed": 2}, Diagnostics: []Diagnostic{configDiagnostic(npmNotFound)}}}

	got := nameNpmPackageExtends(model, npmSnapshot(npmConfig)).Coverage.Diagnostics[0].Message

	if !strings.Contains(got, "still analysed") || strings.Contains(got, "No file of this project was analysed") {
		t.Fatalf("with files analysed the message says so: %q", got)
	}
}

func TestNameNpmPackageExtendsDoesNotClaimDefaultSettings(t *testing.T) {
	model := Model{Coverage: Coverage{Diagnostics: []Diagnostic{configDiagnostic(npmNotFound)}}}

	got := nameNpmPackageExtends(model, npmSnapshot(npmConfig)).Coverage.Diagnostics[0].Message

	if strings.Contains(got, "default compiler settings") || !strings.Contains(got, "the settings this configuration states itself") {
		t.Fatalf("a config with its own compilerOptions is read with them, not with defaults: %q", got)
	}
}
