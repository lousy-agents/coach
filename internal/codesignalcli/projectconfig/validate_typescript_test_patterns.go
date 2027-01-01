package projectconfig

import (
	"fmt"
	"strings"
)

func validateTypeScriptTestPatterns(patterns []string) error {
	if len(patterns) > MaxTypeScriptTestPatterns {
		return fmt.Errorf("typescript_test_patterns exceed budget of %d entries", MaxTypeScriptTestPatterns)
	}
	seen := make(map[string]struct{}, len(patterns))
	for i, pattern := range patterns {
		if reason := typeScriptTestPatternProblem(pattern); reason != "" {
			return fmt.Errorf("typescript_test_patterns[%d] %q: %s", i, pattern, reason)
		}
		if _, exists := seen[pattern]; exists {
			return fmt.Errorf("typescript_test_patterns[%d] %q: duplicate pattern", i, pattern)
		}
		seen[pattern] = struct{}{}
	}
	return nil
}

func typeScriptTestPatternProblem(pattern string) string {
	switch {
	case pattern == "":
		return "must be a non-empty repository-relative glob"
	case len(pattern) > MaxTypeScriptTestPatternBytes:
		return fmt.Sprintf("exceeds %d bytes", MaxTypeScriptTestPatternBytes)
	case strings.Contains(pattern, "\\"):
		return "must use / separators and no backslash"
	case strings.HasPrefix(pattern, "/"):
		return "must be repository-relative, not absolute"
	case strings.HasPrefix(pattern, "!"):
		return "negation is not supported"
	case strings.ContainsAny(pattern, "{}[]"):
		return "brace and bracket expressions are not supported"
	}
	for _, segment := range strings.Split(pattern, "/") {
		switch segment {
		case "":
			return "must not hold an empty segment or end in /; write dir/** for a directory"
		case ".", "..":
			return "must not hold a . or .. segment"
		}
	}
	return ""
}
