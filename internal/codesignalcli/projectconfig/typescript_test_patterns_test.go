package projectconfig

import (
	"strings"
	"testing"
)

func TestParseTypeScriptTestPatterns(t *testing.T) {
	policy := func(patterns string) []byte {
		return []byte(`{"schema_version":"1","roots":["."],"typescript_test_patterns":` + patterns + `}`)
	}
	tooMany := `["` + strings.Repeat(`a/**","`, MaxTypeScriptTestPatterns) + `b/**"]`
	tests := []struct {
		name, patterns, wantError string
	}{
		{"valid", `["e2e/**","*.e2e.ts"]`, ""},
		{"empty list", `[]`, ""},
		{"empty pattern", `[""]`, "non-empty"},
		{"absolute", `["/e2e/**"]`, "absolute"},
		{"parent segment", `["a/../b"]`, ".."},
		{"dot segment", `["./a"]`, "."},
		{"trailing slash", `["e2e/"]`, "empty segment"},
		{"backslash", `["e2e\\a"]`, "backslash"},
		{"brace", `["e2e/{a,b}"]`, "brace and bracket"},
		{"bracket", `["e2e/[ab].ts"]`, "brace and bracket"},
		{"negation", `["!e2e/**"]`, "negation"},
		{"too long", `["` + strings.Repeat("a", MaxTypeScriptTestPatternBytes+1) + `"]`, "exceeds"},
		{"duplicate", `["a","a"]`, "duplicate"},
		{"too many", tooMany, "budget"},
	}
	for _, test := range tests {
		_, err := Parse(policy(test.patterns))
		switch {
		case test.wantError == "" && err != nil:
			t.Errorf("%s: Parse() error = %v", test.name, err)
		case test.wantError != "" && (err == nil || !strings.Contains(err.Error(), test.wantError)):
			t.Errorf("%s: Parse() error = %v, want it to contain %q", test.name, err, test.wantError)
		}
	}
}
