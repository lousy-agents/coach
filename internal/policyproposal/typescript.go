package policyproposal

// typeScript answers for a TypeScript project, which has no proposal yet: its policy where it has one, and otherwise
// the authoring command that can write one where nothing is in the way.
func typeScript(repository Repository, revision string) (Outcome, error) {
	path, existing, err := policyPathFor(repository, languageTypeScript)
	if err != nil {
		return Outcome{}, err
	}
	if existing.Found {
		return alreadyConfigured(Outcome{Revision: revision, Language: languageTypeScript, PolicyPath: path, FileRules: []string{}}, existing), nil
	}
	next := "coach codesignal --baseline --suggest-project-config --project-language typescript"
	// An explicit --output creates no directory.
	if path != canonicalPolicyPath {
		next = "mkdir -p .lousy-agents && " + next + " --output " + path
	}
	return Outcome{}, &UsageError{Message: "coach codesignal --init does not propose TypeScript policies yet. Next: in a terminal, run " + next}
}
