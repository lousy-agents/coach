package projectmodel

import "testing"

// TypeScriptFirstPartySource is the rule the coverage preview and the scan's first-party rule share. The cases follow the
// code's rule (#1065's AC6 as amended for TypeScript: tsc skips node_modules and dot-prefixed directories, and nothing
// else), so a file under vendor, testdata or an underscore-prefixed directory is first-party.
func TestTypeScriptFirstPartySource(t *testing.T) {
	tests := []struct {
		name string
		root string
		path string
		want bool
	}{
		{"a source under the root is first-party", "app", "app/page.tsx", true},
		{"the repository root holds every source", ".", "libs/x.ts", true},
		{"a source outside the root is not under that root", "web", "app/page.ts", false},
		{"a root is a directory prefix, not a string prefix", "app", "application/x.ts", false},
		{"a declaration file is not first-party (isDeclarationFile)", "app", "app/types.d.ts", false},
		{"a file under node_modules is not first-party", "app", "app/node_modules/n/index.ts", false},
		{"a file under a dot-prefixed directory is not first-party", "app", "app/.gen/g.ts", false},
		{"a file under an underscore-prefixed directory is first-party for TypeScript", "app", "app/_lib/l.ts", true},
		{"a file under vendor is first-party for TypeScript", "app", "app/vendor/v.ts", true},
		{"a file under testdata is first-party for TypeScript", "app", "app/testdata/t.ts", true},
		{"a .mts file is not a TypeScript source for the scan", "app", "app/m.mts", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := TypeScriptFirstPartySource(tt.root, tt.path); got != tt.want {
				t.Fatalf("TypeScriptFirstPartySource(%q, %q) = %v, want %v", tt.root, tt.path, got, tt.want)
			}
		})
	}
}
