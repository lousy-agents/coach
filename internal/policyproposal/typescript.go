package policyproposal

import "strings"

// Prerequisite is what has to be in place before imports can be read.
type Prerequisite struct {
	// Action is the NextAction kind that supplies it.
	Action string
	// Reason says what is missing.
	Reason string
	// Instruction is the one step to take, as a clause.
	Instruction string
}

func proposeTypeScript(repository Repository, request Request, outcome Outcome) (Outcome, error) {
	if err := refuseOutput(repository, request.Output, outcome); err != nil {
		return Outcome{}, err
	}
	sources, err := repository.TypeScriptSources()
	if err != nil {
		return Outcome{}, err
	}
	if sources.Missing != nil {
		return needsPrerequisite(outcome, sources.Missing), nil
	}
	if len(sources.Unread) > 0 {
		return unreadTypeScript(outcome, sources), nil
	}
	proposal, unfollowed := Derive(sources.Files).withoutCompilerEnforcement().withholding(sources.Unfollowed)
	outcome.UnfollowedPackages = unfollowed
	outcome.NotFollowed = proposal.NotFollowed
	if proposal.NotFollowed.Count > 0 {
		outcome.UntracedImports = untracedSpecifiers(sources.Files)
	}
	outcome.Cycles, outcome.Unrelated = proposal.Cycles, proposal.Unrelated
	if len(proposal.Rules) == 0 {
		return noRules(outcome, noRulesReason(outcome)), nil
	}
	policy := proposal.Policy(sources.Roots)
	policy.Language = languageTypeScript
	return adoptable(repository, request.Output, outcome, proposal, policy)
}

// withoutCompilerEnforcement drops the marks that hold only for Go, whose compiler rejects import cycles.
func (p Proposal) withoutCompilerEnforcement() Proposal {
	for i := range p.Rules {
		p.Rules[i].CompilerEnforced = false
	}
	return p
}

func needsPrerequisite(outcome Outcome, missing *Prerequisite) Outcome {
	outcome.Status = StatusNeedsPrerequisite
	outcome.Missing, outcome.Reason = missing, missing.Reason
	outcome.NextAction = NextAction{Kind: missing.Action, RequiresPerson: true}
	return outcome
}

// unreadTypeScript asks for a rerun only where an edit can supply everything that was not read.
func unreadTypeScript(outcome Outcome, sources Sources) Outcome {
	if !sources.Unsupported {
		return unread(outcome, "TypeScript", sources.Unread)
	}
	return noRules(outcome, unreadReason("TypeScript")+"Coach cannot read it yet: "+strings.Join(sources.Unread, " "))
}

func noRulesReason(outcome Outcome) string {
	switch {
	case len(outcome.UnfollowedPackages) > 0:
		return "Coach does not follow every name of " + strings.Join(outcome.UnfollowedPackages, ", ") + " to committed source, as where package.json points at build output or gives it another name, and proposes no rule that such an import could break"
	case outcome.NotFollowed.Count > 0:
		return "Coach cannot trace the imports of " + strings.Join(outcome.UntracedImports, ", ") + ", which may name any package, and proposes no rule that one could break"
	default:
		return noDirection
	}
}
