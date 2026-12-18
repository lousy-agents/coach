package sourcescope

import "testing"

func TestIsTypeScriptTestPath(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{"src/app.test.ts", true},
		{"src/app.test.tsx", true},
		{"src/app.spec.ts", true},
		{"src/app.spec.tsx", true},
		{"src/app.test.mts", true},
		{"src/app.test.cts", true},
		{"src/app.spec.mts", true},
		{"src/app.spec.cts", true},
		{"src/app.mts", false},
		{"src/app.cts", false},
		{"src/app.test.mjs", false},
		{"src/types.d.mts", false},
		{"app.test.ts", true},
		{"src/__tests__/legacy.ts", true},
		{"lib/deep/__tests__/x/y.ts", true},
		{"src/__mocks__/m.ts", true},
		{"__tests__/top.ts", true},
		{"src/app.ts", false},
		{"test/helper.ts", false},
		{"src/Button.stories.tsx", false},
		{"src/contest.ts", false},
		{"src/latest.ts", false},
		{"src/protest.tsx", false},
		{"src/test.ts", false},
		{"src/spec.ts", false},
		{"src/mytests/helper.ts", false},
		{"src/__tests__x/a.ts", false},
		{"src/tests__/a.ts", false},
		{"src/app.test.js", false},
		{"src/app.test.tsconfig.ts", false},
		{"src/types.d.ts", false},
		{"src/app.e2e.ts", false},
		{"cypress/e2e/login.cy.ts", true},
		{"cypress/component/Button.cy.tsx", true},
		{"src/app.cy.mts", true},
		{"src/app.cy.cts", true},
		{"src/app.test.mts", true},
		{"src/app.spec.cts", true},
		{"src/cy.ts", false},
		{"src/app.cypress.ts", false},
		{"src/app.bench.ts", false},
	}
	for _, test := range tests {
		if got := isTypeScriptTestPath(test.path); got != test.want {
			t.Errorf("isTypeScriptTestPath(%q) = %v, want %v", test.path, got, test.want)
		}
	}
}

func TestIsTypeScriptTestWithExtraPatterns(t *testing.T) {
	extra := []string{"e2e/**", "*.e2e.ts", "**/*.stories.tsx", "src/it/*.ts"}
	tests := []struct {
		path string
		want bool
	}{
		{"e2e/flow.ts", true},
		{"e2e/deep/flow.ts", true},
		{"packages/e2e/flow.ts", false},
		{"src/login.e2e.ts", true},
		{"login.e2e.ts", true},
		{"src/login.e2e.tsx", false},
		{"Button.stories.tsx", true},
		{"packages/ui/Button.stories.tsx", true},
		{"src/it/a.ts", true},
		{"src/it/deep/a.ts", false},
		{"lib/src/it/a.ts", false},
		{"src/app.test.ts", true},
		{"src/__tests__/a.ts", true},
		{"src/app.ts", false},
		{"test/helper.ts", false},
	}
	for _, test := range tests {
		if got := isTypeScriptTest(test.path, extra); got != test.want {
			t.Errorf("isTypeScriptTest(%q) = %v, want %v", test.path, got, test.want)
		}
		if got := isTypeScriptTest(test.path, nil); got != isTypeScriptTestPath(test.path) {
			t.Errorf("isTypeScriptTest(%q, nil) = %v, want the default answer", test.path, got)
		}
	}
}

func TestNewTestOnlyPathAppliesExtraPatternsToTypeScriptOnly(t *testing.T) {
	isTest := NewTestOnlyPath([]string{"e2e/**"})
	for path, want := range map[string]bool{"e2e/a.ts": true, "e2e/a.tsx": true, "e2e/a.mts": true, "e2e/a.go": false, "e2e/a.js": false} {
		if got := isTest(path); got != want {
			t.Errorf("NewTestOnlyPath(e2e/**)(%q) = %v, want %v", path, got, want)
		}
	}
}
