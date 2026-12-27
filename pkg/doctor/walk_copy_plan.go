package doctor

import (
	"slices"
	"strings"
)

// copyState is what the copies through links keep for the rest of the run.
type copyState struct {
	// count is how many folders, followed links and files the copies reached, against max_link_copies.
	count int
	// summaries holds what the search learned of a real folder seen in one context (folderSummary).
	summaries map[folderView]folderSummary
	// quietness holds each folderView isQuiet settled.
	quietness map[folderView]quietness
	// ordered holds each real folder's entries in copy order, with links resolved.
	ordered map[string][]orderedEntry
	// plans holds what a copy of a real folder does, by real folder and context.
	plans map[string]*dirPlan
	// counted holds each real folder the walk did not list whose entries a copy or a search counted against
	// max_entries.
	counted map[string]bool
	// cycles holds, for each link that closes a cycle, the first of its paths in byte order.
	cycles map[string]string
	// agentCycles holds every path of such a link at which an agent may look for files, and once cyclesFollowed is set the
	// links behind them too.
	agentCycles    []agentCycle
	cyclesFollowed bool
	// plansNoticed holds each plan whose notices were all reported already, so a later path skips them without
	// looking.
	plansNoticed map[*dirPlan]bool
	// noticed holds each real entry that already has a notice at one of its paths: keyed by its real path for a
	// special file or a dangling link, its real path and "/" for a folder's names, and "max_depth:" and its real path
	// for a cut at max_depth.
	noticed map[string]bool
	// ignoredNotices holds each plan one of whose notices an ignore rule skipped at some path, so every later copy
	// looks at its notices again.
	ignoredNotices map[*dirPlan]bool
}

func newCopyState() copyState {
	return copyState{
		summaries: map[folderView]folderSummary{}, quietness: map[folderView]quietness{}, counted: map[string]bool{}, plans: map[string]*dirPlan{}, cycles: map[string]string{},
		noticed: map[string]bool{}, plansNoticed: map[*dirPlan]bool{}, ordered: map[string][]orderedEntry{},
		ignoredNotices: map[*dirPlan]bool{},
	}
}

// dirPlan is what a copy of one real folder does in one context: the entries it copies or follows, in copy order, and
// the notices that only that context makes undecided. Working it out once per folder and context keeps a folder that
// many links reach from costing its whole listing at every one of them (consensus panel Q15).
type dirPlan struct {
	// real is the folder, and ctx the context.
	real, ctx string
	items     []orderedEntry
	// notices are the entries a copy reports a notice for, in copy order, so each lands on the first of its paths in
	// byte order (review round 6, R6-L1).
	notices []planNotice
	// badNamesUndecided marks a name that is not UTF-8 where an agent file could be (unreadable-directory).
	badNamesUndecided bool
	// hasDead marks a plan whose notices hold a link to nothing at an agent file's path, which each copy leads to once more.
	hasDead bool
	// follows holds whether the copy follows each link among items (planFollows).
	follows linkAnswers
}

// planNotice is an entry a copy reports. agent marks one that leaves a check undecided at an agent file's path in this
// context, a special file (unreadable-file), a link out of the tree (symlink-outside-root) or a dangling one
// (symlink-unresolved), reported at its first such path;
// otherwise it is what the walk would have reported in a folder it never listed, reported at the entry's first path.
type planNotice struct {
	entry orderedEntry
	agent bool
}

// planItem is one entry a copy goes through, with the plan and the place in it that it came from.
type planItem struct {
	plan  *dirPlan
	index int
	entry orderedEntry
}

// followAnswer is a plan's settled answer to whether a copy follows one of its links.
type followAnswer int8

const (
	followUnasked followAnswer = iota
	followNo
	followYes
)

// copyPlan returns the plan for copying the real folder dir.real at dir.path. walked marks a folder the walk listed at
// its own path, where it reported what the folder holds.
func (w *walker) copyPlan(dir walkDir, entries []orderedEntry, walked bool) *dirPlan {
	pair := w.pairParent(baseName(dir.path))
	key := dir.real + unnamed + dir.ctx + unnamed + pair
	if plan, found := w.copies.plans[key]; found {
		return plan
	}
	plan := &dirPlan{real: dir.real, ctx: dir.ctx}
	for _, e := range entries {
		*plan = plan.with(e, w.planRole(dir.ctx, pair, e), walked)
	}
	plan.follows.answers = make([]followAnswer, len(plan.items))
	w.copies.plans[key] = plan
	return plan
}

// planRole is what a copy does with one entry.
type planRole int

const (
	roleNone planRole = iota
	roleCopy
	roleAgentNotice
	roleUndecidedNames
)

func (p dirPlan) with(e orderedEntry, role planRole, walked bool) dirPlan {
	switch {
	case role == roleCopy:
		p.items = append(p.items, e)
	case role == roleAgentNotice:
		p.notices = append(p.notices, planNotice{entry: e, agent: true})
		p.hasDead = p.hasDead || p.notices[len(p.notices)-1].isDangling()
	case role == roleUndecidedNames:
		p.badNamesUndecided = true
	case !walked && hasOrdinaryNotice(e.kind):
		p.notices = append(p.notices, planNotice{entry: e})
	}
	return p
}

func hasOrdinaryNotice(kind entryKind) bool {
	return kind == entrySpecial || kind == entryOutside || kind == entryUnresolved
}

func (w *walker) planRole(ctx, pair string, e orderedEntry) planRole {
	path := ctx + "/" + e.name
	switch e.kind {
	case entryFile:
		return roleCopy
	case entrySubdir, entryDirLink:
		return roleIf(!w.skippedName(pair, e.name), roleCopy)
	case entrySpecial:
		return roleIf(w.spec.isAgentFile(path), roleAgentNotice)
	case entryOutside:
		return roleIf(w.spec.mayHoldAgentFiles(path, shapeLink), roleAgentNotice)
	case entryUnresolved:
		return roleIf(isDangling(e.target.reason) && w.spec.mayHoldAgentFiles(path, shapeLink), roleAgentNotice)
	case entryBadName:
		return roleIf(mayHoldFiles(e.mode) || w.spec.isAgentFile(path), roleUndecidedNames)
	}
	return roleNone
}

func roleIf(condition bool, role planRole) planRole {
	if condition {
		return role
	}
	return roleNone
}

func isDangling(reason NoticeReason) bool {
	return reason == ReasonNotExist || reason == ReasonLoop
}

// skippedName is skipped inside a folder whose pairParent is pair: what decides a skip is a name, never the path above
// it.
func (w *walker) skippedName(pair, name string) bool {
	if slices.Contains(w.spec.Skips.DirectoryNames, name) {
		return true
	}
	return pair != "" && slices.Contains(w.spec.Skips.ParentChildDirectories, parentChildDirectory{Parent: pair, Child: name})
}

// pairParent is the part of a folder's name a plan depends on: the name itself where a skip pair names it as a parent.
func (w *walker) pairParent(name string) string {
	if slices.ContainsFunc(w.spec.Skips.ParentChildDirectories, func(pair parentChildDirectory) bool {
		return pair.Parent == name
	}) {
		return name
	}
	return ""
}

func baseName(path string) string {
	return path[strings.LastIndex(path, "/")+1:]
}
