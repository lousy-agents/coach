package doctor

import (
	"cmp"
	"slices"
)

// openRules are the rules a scoped run cannot decide at a path, by the path and why.
type openRules map[openPlace]*openRule

type openPlace struct {
	path   string
	reason NoticeReason
	// fix is what to do there, when it is not what the reason alone says.
	fix string
}

type openRule struct {
	ids []string
	fix string
	// at is the first text that the rules are left open for, when it is one.
	at Range
}

func (o *openRules) add(place openPlace, id, fix string, at Range) {
	if *o == nil {
		*o = openRules{}
	}
	rule, found := (*o)[place]
	if !found {
		rule = &openRule{fix: fix, at: at}
		(*o)[place] = rule
	}
	if !slices.Contains(rule.ids, id) {
		rule.ids = append(rule.ids, id)
	}
}

// leaveOpen notes that the run cannot decide the rule with id at place, for the text at at. A second reading of the imports notes nothing.
func (w *walker) leaveOpen(place openPlace, id string, at Range) {
	if !w.rereading {
		w.scope.open.add(place, id, w.openFix(place), at)
	}
}

// The fixes are for whoever reads the report, often an agent that cannot tell how the caller runs doctor.
const (
	runInFullFix = "a check of the whole repository decides the rules that rule_ids names"
	// commandFix is for a command or skill that no memory file the run read imports.
	commandFix = "nothing to fix unless a memory file in another folder, such as a CLAUDE.md there, imports this command or skill; " + runInFullFix
)

func (w *walker) openFix(place openPlace) string {
	if place.fix != "" {
		return place.fix
	}
	if place.reason == ReasonLoadStatus && w.isCommandOrSkill(place.path) {
		return commandFix
	}
	return runInFullFix
}

// notices says of each path what a full run would decide. None leaves the run incomplete: Scope.FullScanAdvised says it for
// all of them (consensus round 32, Q2).
func (o openRules) notices() []Notice {
	places := make([]openPlace, 0, len(o))
	for place := range o {
		places = append(places, place)
	}
	slices.SortFunc(places, func(a, b openPlace) int {
		return cmp.Or(cmp.Compare(a.path, b.path), cmp.Compare(a.reason, b.reason), cmp.Compare(a.fix, b.fix))
	})
	notices := []Notice{}
	for _, place := range places {
		rule := o[place]
		slices.Sort(rule.ids)
		notices = append(notices, newNotice(NoticeScopeUndecided, place.path, NoticeDetail{
			Reason: place.reason, Line: rule.at.StartLine, Column: rule.at.StartColumn, RuleIDs: rule.ids, Fix: rule.fix,
		}))
	}
	return notices
}

// undecided returns the notices of what a scoped run could not decide.
func (s *runScope) undecided() []Notice {
	if s == nil {
		return nil
	}
	return s.open.notices()
}

// advisesFullScan reports a run with a rule left open, or with a path where nothing is: what was deleted or renamed there may
// be named by files that the run did not read (consensus round 33, Q3).
func (s *runScope) advisesFullScan() bool { return s != nil && (len(s.open) > 0 || s.missing) }
