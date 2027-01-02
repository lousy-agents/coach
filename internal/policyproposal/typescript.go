package policyproposal

import (
	"fmt"
	"path"
	"slices"
	"strings"
)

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
	proposal := Derive(sources.Files).withoutCompilerEnforcement()
	outcome.Cycles, outcome.Unrelated = proposal.Cycles, proposal.Unrelated
	if len(proposal.Rules) == 0 {
		return noTypeScriptRules(outcome, sources.Files), nil
	}
	policy := proposal.Policy(sources.Roots)
	policy.Language = languageTypeScript
	return adoptable(repository, request.Output, outcome, proposal, policy)
}

// noTypeScriptRules says the parts are unrelated only where every import in them resolved: one that did not may be the
// import that relates two of them.
func noTypeScriptRules(outcome Outcome, files []File) Outcome {
	path, specifier, count := unresolvedInUnits(files)
	if count == 0 {
		return noRules(outcome, noDirection)
	}
	return noRules(outcome, fmt.Sprintf("%d of the imports in the parts of the code did not resolve, the first %q in %s, so coach cannot say how the parts depend on each other. Coach follows committed TypeScript files, so it cannot follow a .vue file or a file left out of git, and a correct import of one needs no change. Repair an import that is broken and run coach codesignal --init again", count, specifier, path))
}

// unresolvedInUnits counts the unresolved imports of the files that belong to a unit, and gives the first by path.
func unresolvedInUnits(files []File) (first, specifier string, count int) {
	units := buildUnitGraph(files)
	ordered := slices.SortedFunc(slices.Values(files), func(a, b File) int { return strings.Compare(a.Path, b.Path) })
	for _, file := range ordered {
		if _, ok := units.unitHolding(path.Dir(file.Path)); !ok || len(file.Unresolved) == 0 {
			continue
		}
		if count == 0 {
			first, specifier = file.Path, file.Unresolved[0]
		}
		count += len(file.Unresolved)
	}
	return first, specifier, count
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
