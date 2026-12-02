package projectmodel

import (
	"testing"
	"testing/fstest"
)

func TestNameNpmPackageExtendsRewordsOnlyABaseTheConfigNames(t *testing.T) {
	const config = `{"extends":"@vue/tsconfig/tsconfig.dom.json"}`
	const notFound = "File '@vue/tsconfig/tsconfig.dom.json' not found."
	snapshot := fstest.MapFS{"tsconfig.app.json": {Data: []byte(config)}}

	tests := []struct {
		name       string
		diagnostic Diagnostic
		snapshot   fstest.MapFS
		renamed    bool
	}{
		{"a bare package the config extends", Diagnostic{Code: "ts_config_diagnostic", Message: notFound, Path: "tsconfig.app.json"}, snapshot, true},
		{"another diagnostic code", Diagnostic{Code: "ts_other", Message: notFound, Path: "tsconfig.app.json"}, snapshot, false},
		{"a message that is not a missing file", Diagnostic{Code: "ts_config_diagnostic", Message: "Cannot read file 'x'.", Path: "tsconfig.app.json"}, snapshot, false},
		{"a relative specifier", Diagnostic{Code: "ts_config_diagnostic", Message: "File './base.json' not found.", Path: "tsconfig.app.json"}, fstest.MapFS{"tsconfig.app.json": {Data: []byte(`{"extends":"./base.json"}`)}}, false},
		{"a base the config does not name", Diagnostic{Code: "ts_config_diagnostic", Message: "File 'src/missing.ts' not found.", Path: "tsconfig.app.json"}, snapshot, false},
		{"no config path", Diagnostic{Code: "ts_config_diagnostic", Message: notFound}, snapshot, false},
		{"a config absent from the snapshot", Diagnostic{Code: "ts_config_diagnostic", Message: notFound, Path: "tsconfig.app.json"}, fstest.MapFS{}, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			model := Model{Coverage: Coverage{Diagnostics: []Diagnostic{test.diagnostic}}}

			got := nameNpmPackageExtends(model, test.snapshot).Coverage.Diagnostics[0].Message

			if renamed := got != test.diagnostic.Message; renamed != test.renamed {
				t.Fatalf("renamed = %v, want %v: %q", renamed, test.renamed, got)
			}
		})
	}
}
