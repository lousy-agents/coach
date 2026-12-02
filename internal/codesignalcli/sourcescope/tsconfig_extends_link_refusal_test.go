package sourcescope

import (
	"os"
	"path/filepath"
	"testing"
)

// linkTree writes files under root and makes each links entry a symbolic link to its target, relative to the link.
func linkTree(t *testing.T, root string, files, links map[string]string) {
	t.Helper()
	for path, content := range files {
		full := filepath.Join(root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for path, target := range links {
		full := filepath.Join(root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, full); err != nil {
			t.Fatal(err)
		}
	}
}

// Each case flips one clause of extendsRefusedByLink on its own (AGENTS.md guard-clause rule).
func TestExtendsRefusedByLinkRefusesOnlyWhatTheProjectAnalysisRefuses(t *testing.T) {
	cases := []struct {
		name    string
		files   map[string]string
		links   map[string]string
		dir     string
		extends string
		want    bool
	}{
		{"an explicit base under a linked directory is refused",
			map[string]string{"snap/real/tsconfig.json": "{}"}, map[string]string{"snap/pkg/linkdir": "../real"},
			"snap/pkg", "./linkdir/tsconfig.json", true},
		{"a base that does not exist is not a link, so it is not refused",
			map[string]string{"snap/pkg/tsconfig.json": "{}"}, nil,
			"snap/pkg", "./missing.json", false},
		{"a bare specifier is a package name, not a path, so a link of that name is not refused",
			map[string]string{"snap/real/tsconfig.json": "{}"}, map[string]string{"snap/pkg/linkdir": "../real"},
			"snap/pkg", "linkdir/tsconfig.json", false},
		{"an absolute path is not folded into the snapshot, so a link it would land on is not refused",
			map[string]string{"snap/real/tsconfig.json": "{}"}, map[string]string{"snap/pkg/x": "../real"},
			"snap/pkg", "/x/tsconfig.json", false},
		{"a base climbing above the snapshot is never looked at, though a link sits there",
			map[string]string{"real/tsconfig.json": "{}", "snap/pkg/tsconfig.json": "{}"}, map[string]string{"link": "real"},
			"snap/pkg", "../../link/tsconfig.json", false},
		{"a parent extends from the snapshot root is never looked at, though the parent holds a linked package.json",
			map[string]string{"real/package.json": `{"tsconfig":"./tsconfig.json"}`, "snap/tsconfig.json": "{}"}, map[string]string{"package.json": "real/package.json"},
			"snap", "..", false},
		{"a parent extends whose package.json field names a regular config is not refused, though the directory's tsconfig.json is a link",
			map[string]string{"snap/pkg/package.json": `{"tsconfig":"./tsconfig.base.json"}`, "snap/pkg/tsconfig.base.json": "{}", "snap/real/tsconfig.json": "{}"},
			map[string]string{"snap/pkg/tsconfig.json": "../real/tsconfig.json"},
			"snap/pkg/app", "..", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			linkTree(t, root, tc.files, tc.links)
			if err := os.MkdirAll(filepath.Join(root, filepath.FromSlash(tc.dir)), 0o755); err != nil {
				t.Fatal(err)
			}
			got := extendsRefusedByLink(filepath.Join(root, "snap"), filepath.Join(root, filepath.FromSlash(tc.dir)), tc.extends)
			if got != tc.want {
				t.Errorf("extendsRefusedByLink(%q) = %v, want %v", tc.extends, got, tc.want)
			}
		})
	}
}

// A base that is a link to a regular file inside the snapshot is not read: resolving it reports no config.
func TestResolveExtendedTSConfigDoesNotReadABaseThatIsALinkToARegularFile(t *testing.T) {
	root := t.TempDir()
	linkTree(t, root, map[string]string{"real/base.json": `{"include":["src"]}`, "pkg/tsconfig.json": "{}"}, map[string]string{"pkg/base.json": "../real/base.json"})

	if _, _, _, ok := resolveExtendedTSConfig(root, filepath.Join(root, "pkg"), "./base.json"); ok {
		t.Fatal("resolveExtendedTSConfig read a base through a link")
	}
}

// A refusal one hop down, in a base the config extends, is carried to the config, so it selects no file.
func TestARefusalInABaseIsCarriedToTheConfigThatExtendsIt(t *testing.T) {
	root := t.TempDir()
	linkTree(t, root, map[string]string{
		"pkg/tsconfig.json":  `{"extends":"./base.json","include":["src"]}`,
		"pkg/base.json":      `{"extends":"./linkdir/tsconfig.json"}`,
		"real/tsconfig.json": `{"files":[]}`,
		"pkg/src/a.ts":       "export const a = 1;\n",
	}, map[string]string{"pkg/linkdir": "../real"})

	set, ok, err := loadTSConfigSet(root)
	if err != nil || !ok {
		t.Fatalf("loadTSConfigSet: ok=%v err=%v", ok, err)
	}
	if set.selects("pkg/src/a.ts") {
		t.Error("pkg/src/a.ts is selected by a config whose base runs into a link")
	}
}
