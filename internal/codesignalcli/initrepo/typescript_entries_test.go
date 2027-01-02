package initrepo

import (
	"encoding/json"
	"testing"
	"testing/fstest"
)

func TestManifestLeadsToSource(t *testing.T) {
	snapshot := fstest.MapFS{
		"p/src/index.ts":    {},
		"p/types.d.ts":      {},
		"p/plain.js":        {},
		"indexed/index.ts":  {},
		"scripted/index.js": {},
		"bare/src/x.ts":     {},
	}
	for _, c := range []struct {
		name, dir, manifest string
		want                bool
	}{
		{"main is source", "p", `{"main":"./src/index.ts"}`, true},
		{"main is emitted from source", "p", `{"main":"./src/index.js"}`, true},
		{"main is build output", "p", `{"main":"./dist/index.js"}`, false},
		{"main is committed JavaScript", "p", `{"main":"./plain.js"}`, false},
		{"exports string", "p", `{"exports":"./src/index.ts"}`, true},
		{"one standard condition is build output", "p", `{"exports":{".":{"types":"./types.d.ts","default":"./dist/index.js"}}}`, false},
		{"only a custom condition", "p", `{"exports":{"@x/source":"./src/index.ts"}}`, false},
		{"a second subpath is build output", "p", `{"exports":{".":"./src/index.ts","./b":"./dist/b.js"}}`, false},
		{"a subpath an import has reached", "p", `{"exports":{".":"./src/index.ts","./reached":"./dist/b.js"}}`, true},
		{"a data subpath is not code", "p", `{"exports":{".":"./src/index.ts","./package.json":"./package.json"}}`, true},
		{"a wildcard over a committed folder", "p", `{"exports":{"./*":"./src/*.ts"}}`, true},
		{"a wildcard over build output", "p", `{"exports":{"./*":"./dist/*.js"}}`, false},
		{"no entry field, an index", "indexed", `{}`, true},
		{"no entry field, a JavaScript index", "scripted", `{}`, false},
		{"no entry field and no index", "bare", `{}`, true},
	} {
		var declared manifest
		if err := json.Unmarshal([]byte(c.manifest), &declared); err != nil {
			t.Fatal(err)
		}
		if got := declared.leadsToSource(snapshot, c.dir, func(subpath string) bool { return subpath == "./reached" }); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestByNameImportsThatCount(t *testing.T) {
	seen := byNameImports{dirs: map[string]string{"@shop/db": "packages/db"}}
	for _, c := range []struct {
		to   string
		want bool
	}{
		{"external:@shop/db", true},
		{"unresolved:@shop/db/client", true},
		{"external:@shop/db-tools", false},
		{"external:@shop/db/theme.css", false},
	} {
		if _, got := seen.named(c.to); got != c.want {
			t.Errorf("%s: got %v, want %v", c.to, got, c.want)
		}
	}
}

func TestImportReachesOnlyTheSubpathItNames(t *testing.T) {
	reaches := byNameImports{reached: []string{"import { q } from '@shop/db/client'"}}.reaches("@shop/db")
	for subpath, want := range map[string]bool{"./client": true, ".": false, "./clien": false, "./server": false} {
		if got := reaches(subpath); got != want {
			t.Errorf("%s: got %v, want %v", subpath, got, want)
		}
	}
}
