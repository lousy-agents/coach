package sourcescope

import (
	"reflect"
	"testing"
)

func TestIncludeSpecGlobsReadAComponentThatStartsWithADotAsAFileAndAsADirectory(t *testing.T) {
	cases := []struct {
		spec string
		want []string
	}{
		{"src", []string{"src/**/*"}},
		{".config", []string{".config", ".config/**/*"}},
		{"./.config/", []string{".config", ".config/**/*"}},
		{".config.d", []string{".config.d", ".config.d/**/*"}},
		{".eslintrc.ts", []string{".eslintrc.ts", ".eslintrc.ts/**/*"}},
		{"x/.c.ts", []string{"x/.c.ts", "x/.c.ts/**/*"}},
		{".c?", []string{".c?", ".c?*", ".c?/**/*", ".c*", ".c*/**/*"}},
		{"src/.h*", []string{"src/.h*", "src/.h**", "src/.h*/**/*", "src/.h*", "src/.h*/**/*"}},
		{".*.ts", []string{".*.ts", ".*.ts*", ".*.ts/**/*", ".*", ".*/**/*"}},
		{"x/.c?.ts", []string{"x/.c?.ts", "x/.c?.ts*", "x/.c?.ts/**/*", "x/.c*", "x/.c*/**/*"}},
		{"pkg.v2", []string{"pkg.v2"}},
		{"x.", []string{"x."}},
		{"src/*.ts", []string{"src/*.ts"}},
		{"src/ap?", []string{"src/ap?"}},
		{"src/app*", []string{"src/app*"}},
		{".", []string{"**/*"}},
		{"./", []string{"**/*"}},
	}
	for _, tc := range cases {
		if got := includeSpecGlobs(tc.spec); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("includeSpecGlobs(%q) = %q, want %q", tc.spec, got, tc.want)
		}
	}
}
