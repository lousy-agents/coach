package configauthoring

import "strings"

// compilerNotSetNote is what a preview says when the compiler is unusable and the project's declared TypeScript range cannot
// supply the supported version: installing dependencies would not help, the scan says what to run, and approving the policy
// now loses nothing.
func compilerNotSetNote(check CompilerReadiness) string {
	if check.Passed || !check.DeclarationExcludesSupported || check.DeclaredVersion == "" {
		return ""
	}
	return "Coach cannot list this policy's files yet because the TypeScript compiler is not set up (this project declares " + check.DeclaredVersion + ", which cannot supply 7.0.2). You can approve this policy now. Its file coverage is checked on the next scan, which will tell you what to run first."
}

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
		reason += "; you can approve this policy now, and install the project's dependencies before the next scan, which checks its file coverage"
	}
	return reason
}
