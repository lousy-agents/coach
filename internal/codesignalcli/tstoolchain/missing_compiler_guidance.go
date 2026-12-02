package tstoolchain

// missingCompilerGuidance is the wording for a missing compiler that an install cannot fix: a declaration the install
// cannot satisfy, or no TypeScript declared. A declaration an install can satisfy has none, and keeps its own reasons.
func missingCompilerGuidance(aggregate compilerAggregate) string {
	declared := aggregate.namedDeclaration()
	if reason := manifestReasonOf(aggregate); reason.kind == manifestLeavesRepository.kind {
		return MissingCompilerGuidance("", "", reason)
	}
	if declared == "" {
		return MissingCompilerGuidance("", "", manifestReasonOf(aggregate))
	}
	if DeclarationExcludesSupportedTypescript(declared) {
		found := ""
		if nativeInvalid, ok := aggregate.firstOfClass(ClassNativeInvalid); ok {
			found = nativeInvalid.Version
		}
		return MissingCompilerGuidance(declared, found, manifestUndeclared)
	}
	return ""
}
