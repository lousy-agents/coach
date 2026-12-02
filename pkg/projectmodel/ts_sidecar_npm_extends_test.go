package projectmodel

import (
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
)

const (
	npmNotFound  = "File '@vue/tsconfig/tsconfig.dom.json' not found."
	npmConfig    = `{"extends":"@vue/tsconfig/tsconfig.dom.json"}`
	npmConfigDir = "tsconfig.app.json"
)

type npmExtendsCase struct {
	name       string
	diagnostic Diagnostic
	snapshot   fstest.MapFS
	renamed    bool
}

func configDiagnostic(message string) Diagnostic {
	return Diagnostic{Code: "ts_config_diagnostic", Message: message, Path: npmConfigDir}
}

func npmSnapshot(contents string) fstest.MapFS {
	return fstest.MapFS{npmConfigDir: {Data: []byte(contents)}}
}

func TestNameNpmPackageExtendsRewordsOnlyABaseTheConfigNames(t *testing.T) {
	tests := []npmExtendsCase{
		{"a bare package the config extends", configDiagnostic(npmNotFound), npmSnapshot(npmConfig), true},
		{"another diagnostic code", Diagnostic{Code: "ts_other", Message: npmNotFound, Path: npmConfigDir}, npmSnapshot(npmConfig), false},
		{"a message that is not a missing file", configDiagnostic("Cannot read file 'x'."), npmSnapshot(npmConfig), false},
		{"a relative specifier", configDiagnostic("File './base.json' not found."), npmSnapshot(`{"extends":"./base.json"}`), false},
		{"a base the config does not name", configDiagnostic("File 'src/missing.ts' not found."), npmSnapshot(npmConfig), false},
		{"a config absent from the snapshot", configDiagnostic(npmNotFound), fstest.MapFS{}, false},
		{"an absolute specifier", configDiagnostic("File '/abs/base.json' not found."), npmSnapshot(`{"extends":"/abs/base.json"}`), false},
		{"a specifier with a backslash", configDiagnostic(`File '@x\base.json' not found.`), npmSnapshot(`{"extends":"@x\\base.json"}`), false},
		{"a specifier with a drive letter", configDiagnostic("File 'c:/base.json' not found."), npmSnapshot(`{"extends":"c:/base.json"}`), false},
		{"a config past the size cap", configDiagnostic(npmNotFound), npmSnapshot(npmConfig + strings.Repeat(" ", maxTSSidecarExtendsConfigBytes)), false},
		{"a base the config escapes in JSON", configDiagnostic("File '@scope/pkg/tsconfig.json' not found."), npmSnapshot(`{"extends":"@scope\/pkg/tsconfig.json"}`), true},
		{"a base two relative configs away", configDiagnostic("File '@tsconfig/node20/tsconfig.json' not found."), fstest.MapFS{
			npmConfigDir: {Data: []byte(`{"extends":"./base.json"}`)},
			"base.json":  {Data: []byte(`{"extends":"@tsconfig/node20/tsconfig.json"}`)},
		}, true},
		{"a relative path into node_modules", configDiagnostic("Cannot read file 'node_modules/x/tsconfig.json'."), npmSnapshot(`{"extends":"./node_modules/x/tsconfig.json"}`), true},
		{"a relative path into node_modules from a nested config", Diagnostic{Code: "ts_config_diagnostic", Message: "Cannot read file '/node_modules/x/tsconfig.json'.", Path: "app/tsconfig.json"}, fstest.MapFS{
			"app/tsconfig.json": {Data: []byte(`{"extends":"../node_modules/x/tsconfig.json"}`)},
		}, true},
		{"a relative path that is not under node_modules", configDiagnostic("Cannot read file 'missing-base.json'."), npmSnapshot(`{"extends":"./missing-base.json"}`), false},
		{"a node_modules path the config does not name", configDiagnostic("Cannot read file 'node_modules/y/tsconfig.json'."), npmSnapshot(`{"extends":"./node_modules/x/tsconfig.json"}`), false},
		{"a node_modules path written without a leading dot", configDiagnostic("Cannot read file 'node_modules/x/tsconfig.json'."), npmSnapshot(`{"extends":"node_modules/x/tsconfig.json"}`), false},
		{"a base only a cycle of relative configs leads to", configDiagnostic(npmNotFound), fstest.MapFS{
			npmConfigDir: {Data: []byte(`{"extends":"./a.json"}`)},
			"a.json":     {Data: []byte(`{"extends":"./tsconfig.app.json"}`)},
		}, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) { expectRenamed(t, test) })
	}
}

func expectRenamed(t *testing.T, test npmExtendsCase) {
	t.Helper()
	model := Model{Coverage: Coverage{Diagnostics: []Diagnostic{test.diagnostic}}}

	got := nameNpmPackageExtends(model, test.snapshot).Coverage.Diagnostics[0].Message

	if renamed := got != test.diagnostic.Message; renamed != test.renamed {
		t.Fatalf("renamed = %v, want %v: %q", renamed, test.renamed, got)
	}
}

func TestNameNpmPackageExtendsNamesTheConfigThatExtendsThePackage(t *testing.T) {
	snapshot := fstest.MapFS{
		npmConfigDir: {Data: []byte(`{"extends":"./base.json"}`)},
		"base.json":  {Data: []byte(`{"extends":"@tsconfig/node20/tsconfig.json"}`)},
	}
	model := Model{Coverage: Coverage{Diagnostics: []Diagnostic{configDiagnostic("File '@tsconfig/node20/tsconfig.json' not found.")}}}

	got := nameNpmPackageExtends(model, snapshot).Coverage.Diagnostics[0].Message

	if !strings.HasPrefix(got, "base.json extends '@tsconfig/node20/tsconfig.json', which is in an npm package.") {
		t.Fatalf("the message names the leaf, not the config that extends the package: %q", got)
	}
}

func TestNameNpmPackageExtendsSaysWhatWasAnalysedAndHintsAtARelativeFile(t *testing.T) {
	bare := Model{Coverage: Coverage{Diagnostics: []Diagnostic{configDiagnostic("File 'base.json' not found.")}}}

	got := nameNpmPackageExtends(bare, npmSnapshot(`{"extends":"base.json"}`)).Coverage.Diagnostics[0].Message

	for _, want := range []string{"The project's files were still analysed, and project rules ran on them, with only the settings Coach could read.", "If this scan used --fail-on-incomplete-coverage, run it without that flag", "with default compiler settings", "a file in this repository is written './base.json'"} {
		if !strings.Contains(got, want) {
			t.Errorf("message lacks %q: %q", want, got)
		}
	}
	scoped := nameNpmPackageExtends(Model{Coverage: Coverage{Diagnostics: []Diagnostic{configDiagnostic(npmNotFound)}}}, npmSnapshot(npmConfig)).Coverage.Diagnostics[0].Message
	if strings.Contains(scoped, "written './") {
		t.Errorf("a scoped package is not a misspelt relative file: %q", scoped)
	}
}

func TestNameNpmPackageExtendsKeepsDiagnosticsInCanonicalOrder(t *testing.T) {
	other := configDiagnostic("Option 'x' is not supported.")
	model := Model{Coverage: Coverage{Diagnostics: []Diagnostic{configDiagnostic(npmNotFound), other}}}

	got := nameNpmPackageExtends(model, npmSnapshot(npmConfig)).Coverage.Diagnostics

	if got[0].Message != other.Message {
		t.Fatalf("the reworded diagnostic sorts after %q, as the model's own order does: %+v", other.Message, got)
	}
}

func TestNameNpmPackageExtendsGivesABareNameWithNoExtensionNoRelativeHint(t *testing.T) {
	model := Model{Coverage: Coverage{Diagnostics: []Diagnostic{configDiagnostic("File 'my-tsconfig' not found.")}}}

	got := nameNpmPackageExtends(model, npmSnapshot(`{"extends":"my-tsconfig"}`)).Coverage.Diagnostics[0].Message

	if !strings.HasPrefix(got, "tsconfig.app.json extends 'my-tsconfig', which is in an npm package.") || strings.Contains(got, "written './") {
		t.Fatalf("a bare name with no .json is a package name, with no hint to write it as a file: %q", got)
	}
}

func TestNameNpmPackageExtendsKeepsTheCompilersTextForAChainPastTheWalkBound(t *testing.T) {
	long := fstest.MapFS{}
	for i := 0; i <= maxTSSidecarExtendsTargets+10; i++ {
		long[chainConfig(i)] = &fstest.MapFile{Data: []byte(`{"extends":"./` + chainConfig(i+1) + `"}`)}
	}
	long[chainConfig(maxTSSidecarExtendsTargets+11)] = &fstest.MapFile{Data: []byte(npmConfig)}

	test := npmExtendsCase{name: "past the bound", diagnostic: Diagnostic{Code: "ts_config_diagnostic", Message: npmNotFound, Path: chainConfig(0)}, snapshot: long, renamed: false}

	expectRenamed(t, test)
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
		t.Run(test.name, func(t *testing.T) {
			model := Model{Coverage: Coverage{Diagnostics: []Diagnostic{configDiagnostic(npmNotFound)}}}

			got := nameNpmPackageExtends(model, test.snapshot).Coverage.Diagnostics[0].Message

			if !strings.HasPrefix(got, test.want) {
				t.Fatalf("want a message that starts %q, got %q", test.want, got)
			}
		})
	}
}

func TestNameNpmPackageExtendsDoesNotSayFilesWereAnalysedWhenNoneWere(t *testing.T) {
	model := Model{Coverage: Coverage{Counts: map[string]int{"files_analyzed": 0}, Diagnostics: []Diagnostic{configDiagnostic(npmNotFound)}}}

	got := nameNpmPackageExtends(model, npmSnapshot(npmConfig)).Coverage.Diagnostics[0].Message

	if strings.Contains(got, "still analysed") || !strings.Contains(got, "No file of this project was analysed") {
		t.Fatalf("with no file analysed the message says so: %q", got)
	}
}
