package doctor

// linkAnswers is what a plan's copies do with its links: answers holds each settled answer, and kept, once every link
// is answered, the items a copy still goes through, so a later copy skips the links it would not follow without
// looking at them again.
type linkAnswers struct {
	answers []followAnswer
	kept    []int
}

// settle keeps every item but the links a copy does not follow, once each link is answered. A link to the root is
// never answered, as every copy of it records a cycle, so it is kept.
func (a *linkAnswers) settle(items []orderedEntry) {
	kept := make([]int, 0, len(items))
	for i, e := range items {
		switch {
		case e.kind != entryDirLink || e.target.real == "." || a.answers[i] == followYes:
			kept = append(kept, i)
		case a.answers[i] == followUnasked:
			return
		}
	}
	a.kept = kept
}

// followedLink reports whether the copy of dir enters the link e to a folder, recording a cycle where it would follow
// one back to a folder it is already inside. Each cycle a copy records counts against max_link_copies, so a folder
// full of links back to itself, reached at many paths, costs no more than the limit (consensus panel Q18, rule 6).
func (w *walker) followedLink(dir walkDir, cut string, chain []string, item planItem) bool {
	e := item.entry
	if e.target.real == "." {
		w.copiedCycle(joinRepoPath(dir.real, e.name), dir.path+"/"+e.name, cut)
		return false
	}
	followed, ok := w.planFollows(dir, cut, item)
	if followed && ok && onCopyChain(chain, e.target.real) {
		w.copiedCycle(joinRepoPath(dir.real, e.name), dir.path+"/"+e.name, cut)
		return false
	}
	return followed && ok
}

func (w *walker) copiedCycle(real, path, cut string) {
	if !w.cycleLimitReached(cut) {
		w.recordCycle(real, path)
	}
}

// planFollows answers followsLink for one entry of a plan, once per plan: every copy of the same real folder in the
// same context asks the same question, so a folder that many links reach answers each of its links once rather than
// at every copy (consensus panel Q15).
func (w *walker) planFollows(dir walkDir, cut string, item planItem) (bool, bool) {
	answers := &item.plan.follows
	if answer := answers.answers[item.index]; answer != followUnasked {
		return answer == followYes, true
	}
	followed, ok := w.followsLink(dir, item.entry, cut)
	if ok {
		answers.answers[item.index] = followNo
		if followed {
			answers.answers[item.index] = followYes
		}
	}
	return followed, ok
}
