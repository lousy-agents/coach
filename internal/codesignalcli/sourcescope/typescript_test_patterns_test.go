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
