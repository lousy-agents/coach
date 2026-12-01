package configauthoring

import "strings"

func compilerUndeterminedReason(check CompilerReadiness) string {
	if check.Passed {
		return ""
	}
	if check.Code == "" {
		return "the TypeScript compiler check did not pass"
	}
	reason := "the TypeScript compiler check reports " + check.Code
	if check.FoundVersion != "" {
		reason += ", found " + check.FoundVersion
	}
	if len(check.SupportedVersions) > 0 {
		reason += ", supported " + strings.Join(check.SupportedVersions, ", ")
	}
	if check.Code == "typescript_compiler_missing" {
		reason += "; install the project's dependencies, then rerun this command"
	}
	return reason
}
