package tstoolchain

import "testing"

func TestOnlyATargetUnderThePackageIsAPackageTarget(t *testing.T) {
	accepted := []string{"./dist/api/sync/api.js", "./a.js", "./a/b/c.mjs"}
	refused := []string{"../a.js", "/abs/a.js", "a.js", "./", "./a//b.js", "./a/../b.js", "./a/./b.js", "./node_modules/a.js", "./NODE_MODULES/a.js", `./a\..\b.js`, "./%2e%2e/a.js", "https://example.com/a.js", ""}
	for _, target := range accepted {
		if !isPackageTarget(target) {
			t.Errorf("isPackageTarget(%q) = false, want true", target)
		}
	}
	for _, target := range refused {
		if isPackageTarget(target) {
			t.Errorf("isPackageTarget(%q) = true, want false", target)
		}
	}
}
