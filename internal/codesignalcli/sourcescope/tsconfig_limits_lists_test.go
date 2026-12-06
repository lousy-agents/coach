package sourcescope

import (
	"strings"
	"testing"
)

func TestAnEntryOverTheLengthLimitInExcludeOrFilesMakesTheConfigNotEvaluated(t *testing.T) {
	long := strings.Repeat("a/", maxTSConfigSpecBytes/2) + "x.ts"
	tests := map[string]string{
		"exclude": `{"include":["src"],"exclude":["` + long + `"]}`,
		"files":   `{"include":["src"],"files":["` + long + `"]}`,
	}
	for name, config := range tests {
		labels := classifyTS(t, map[string]string{"tsconfig.json": config}, "src/x.ts")

		if labels["src/x.ts"] != Unknown {
			t.Errorf("a long entry in %s labels src/x.ts %q, want %q", name, labels["src/x.ts"], Unknown)
		}
	}
}
