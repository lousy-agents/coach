package codesignalcli

import "testing"

func TestIsTSConfigIsTheFileNameAlone(t *testing.T) {
	for name, want := range map[string]bool{
		"tsconfig.json":           true,
		"a/tsconfig.json":         true,
		"tsconfig.tsconfig.json":  false,
		"tsconfig.base.json":      false,
		"a/tsconfig.base.json":    false,
		"package.json":            false,
		"nested/mytsconfig.json":  false,
		"nested/tsconfig.json.bk": false,
	} {
		if got := isTSConfig(name); got != want {
			t.Errorf("isTSConfig(%q) = %v; want %v", name, got, want)
		}
	}
}
