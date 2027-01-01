package noshow

import (
	"cmp"
	"slices"
)

// importReading is what the import checks found by one reading of claudeMdExcludes.
type importReading struct {
	// asked holds the paths they asked excludes about, and the answers. A reading that gives the same answers to them finds
	// the same.
	asked map[string]bool
	// blocking are the imports whose findings block, sorted, and open those that the report's own reading leaves open in a
	// scoped run. A notice says already that only a full run decides those, whichever reading holds.
	blocking []blockedImport
	open     map[blockedImport]bool
	// undecided is set when the reading would leave the run incomplete for more than the report's own does.
	undecided bool
	// loadsOutside is set when it would load a link out of the repository that the report's own leaves out.
	loadsOutside bool
}

// blockedImport is an import, by the real file it is in, or a link that leads to nothing, by its real path, and the rule
// whose finding there blocks.
type blockedImport struct {
	rule, real   string
	line, column int
}

func (b blockedImport) compare(other blockedImport) int {
	return cmp.Or(cmp.Compare(b.rule, other.rule), cmp.Compare(b.real, other.real), cmp.Compare(b.line, other.line), cmp.Compare(b.column, other.column))
}

// changes reports whether r blocks on other imports than main, the report's own reading, or may.
func (r importReading) changes(main importReading) bool {
	return r.undecided || !slices.Equal(r.blockingBut(main.open), main.blocking)
}

func (r importReading) blockingBut(open map[blockedImport]bool) []blockedImport {
	return slices.DeleteFunc(slices.Clone(r.blocking), func(blocked blockedImport) bool { return open[blocked] })
}

// readWith runs the import checks again as if excludes were what keeps Claude Code from loading files, and returns what
// they find. It reports nothing and changes nothing the report is made from; main are the report's own imports. Each
// file is still opened once: the run keeps what it read.
func (w *walker) readWith(excludes claudeExcludes) importReading {
	main, mainExcludes, mainAsked := w.imports, w.excludes, w.asked
	defer func() { w.imports, w.excludes, w.asked, w.rereading = main, mainExcludes, mainAsked, false }()
	w.excludes, w.asked, w.rereading = excludes, map[string]bool{}, true
	w.imports = newImportState(nil)
	candidates, _ := w.candidates()
	w.followImports(w.reachLoadedFiles(candidates), candidates)
	w.finishImports()
	return importReading{asked: w.asked, blocking: w.blockingImports(), undecided: w.leavesMoreUndecided(main), loadsOutside: w.loadsExcludedLink()}
}

// fix says what makes the run able to tell what r would load.
func (r importReading) fix() string {
	if r.loadsOutside {
		return "move the file that the link leads to into the repository, or remove the link"
	}
	return ""
}

// loadsExcludedLink reports whether Claude Code would load a link out of the repository that the report leaves out.
func (w *walker) loadsExcludedLink() bool {
	return slices.ContainsFunc(w.excludedLinks, func(path string) bool { return !w.isExcluded(path) })
}

// leavesMoreUndecided reports whether the reading in w.imports leaves something undecided that main, the report's own,
// does not: what one of its notices says, or a link out of the repository that main excludes.
func (w *walker) leavesMoreUndecided(main importState) bool {
	return slices.ContainsFunc(w.imports.notices, func(given Notice) bool {
		return given.Incomplete && !slices.ContainsFunc(main.notices, given.equal)
	}) || w.loadsExcludedLink()
}

// blockingImports returns the imports that a built-in rule's finding blocks on, and the links that lead to nothing at a file
// that Claude Code would load, sorted.
func (w *walker) blockingImports() []blockedImport {
	blocking := []blockedImport{}
	for _, c := range w.spec.Criteria {
		if matches := c.edgeStatuses(); matches != nil && *c.Blocking {
			blocking = append(blocking, w.blockedBy(c.ID, matches)...)
		}
	}
	blocking = append(blocking, w.blockingLinks()...)
	slices.SortFunc(blocking, blockedImport.compare)
	return slices.Compact(blocking)
}

// openImports returns the places that the checks left open for a file that they did not read, once for each rule that finds
// imports.
func (w *walker) openImports() map[blockedImport]bool {
	open := map[blockedImport]bool{}
	for _, c := range w.spec.Criteria {
		if c.edgeStatuses() == nil {
			continue
		}
		for _, edge := range w.imports.opened {
			open[edge.blockedBy(c.ID)] = true
		}
	}
	return open
}

func (w *walker) blockedBy(rule string, matches func(EdgeStatus) bool) []blockedImport {
	blocked := []blockedImport{}
	for _, edge := range w.imports.edges {
		if edge.isFoundBy(matches) && !edge.isSoft() && !edge.onlyWarns() {
			blocked = append(blocked, edge.blockedBy(rule))
		}
	}
	return blocked
}

func (e importEdge) blockedBy(rule string) blockedImport {
	return blockedImport{rule: rule, real: e.fromReal, line: e.fact.Range.StartLine, column: e.fact.Range.StartColumn}
}
