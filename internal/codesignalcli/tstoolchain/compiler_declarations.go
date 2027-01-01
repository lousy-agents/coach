package tstoolchain

import (
	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
)

// declarationMismatches lists the selected roots whose manifest disagrees
// with the winning compiler. A winning non-project origin disagrees with any
// differing declaration; when the project origin itself wins, a stale exact pin
// or a range that does not admit the installed version disagrees.
func (a compilerAggregate) declarationMismatches() []projectreadiness.DeclarationMismatch {
	if a.Winner == nil {
		return nil
	}
	projectWon := a.Winner.Origin == OriginProject
	var mismatches []projectreadiness.DeclarationMismatch
	for _, declaration := range a.project.declarations {
		if declaration.declared == a.Winner.Version {
			continue
		}
		if projectWon && !IsExactVersion(declaration.declared) && !DeclarationExcludesVersion(declaration.declared, a.Winner.Version) {
			continue
		}
		mismatches = append(mismatches, projectreadiness.DeclarationMismatch{Root: declaration.root, Declared: shownValue(declaration.declared)})
	}
	return mismatches
}

func (a compilerAggregate) namedDeclaration() string {
	if a.project.rejectedDeclaration != "" {
		return a.project.rejectedDeclaration
	}
	if len(a.project.declarations) > 0 {
		return a.project.declarations[0].declared
	}
	return ""
}

// excludedDeclarations lists the selected roots whose declared range does not admit the winning compiler, which is what a
// scan reports: a range that admits it asks for nothing else.
func (a compilerAggregate) excludedDeclarations() []projectreadiness.DeclarationMismatch {
	var excluded []projectreadiness.DeclarationMismatch
	for _, declaration := range a.project.declarations {
		if DeclarationExcludesVersion(declaration.declared, a.Winner.Version) {
			excluded = append(excluded, projectreadiness.DeclarationMismatch{Root: declaration.root, Declared: shownValue(declaration.declared)})
		}
	}
	return excluded
}

// declaredRanges is what every selected root declares, which together decide the version to name.
func (a compilerAggregate) declaredRanges() []string {
	ranges := []string{a.project.rejectedDeclaration}
	for _, declaration := range a.project.declarations {
		ranges = append(ranges, declaration.declared)
	}
	return ranges
}
