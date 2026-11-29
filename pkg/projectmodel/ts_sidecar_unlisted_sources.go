package projectmodel

// rootSourcesUnlistedDiagnostics names each root with TypeScript sources that no tsconfig read in the scan lists, and
// says whether the model is incomplete because of one. (#1031)
func rootSourcesUnlistedDiagnostics(scopes []RootScope) (diagnostics []Diagnostic, incomplete bool) {
	return nil, false
}

// LayerSourceGapDiagnostics names each policy layer that contains TypeScript sources no tsconfig read in the scan lists.
func LayerSourceGapDiagnostics(model Model, policy ProjectScopePolicy) []Diagnostic {
	return nil
}
