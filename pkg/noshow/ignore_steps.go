package noshow

import "cmp"

// ignoreWork is what the run spent on matching ignore patterns, against max_ignore_steps.
type ignoreWork struct {
	steps int
	// spent is set at the step past the limit. The steps are counted in groups, so a few more patterns may still be tried,
	// but what they say no longer counts.
	spent bool
	// checking marks a question from a check about a path the walk does not decide (askDespiteStop).
	checking bool
	// notices holds the notice of a limit that ran out in such a question. It is kept from the walk's, since the walk was
	// not cut there.
	notices []Notice
	noticed bool
}

// spendOnIgnore counts steps against max_ignore_steps and as the run's work, and reports whether the run may go on. The
// step past the limit stops the walk as max_entries does. Only the count decides, so a tree and a limit always give the
// same report (AC-3.3).
func (w *walker) spendOnIgnore(source *ignoreSource, steps int) bool {
	if w.ignoreWork.spent {
		w.stopped = true
		return false
	}
	w.ignoreWork.steps += steps
	source.steps += steps
	if w.ignoreWork.steps > w.limits.MaxIgnoreSteps {
		w.ignoreWork.spent, w.stopped = true, true
		return false
	}
	return w.workSteps(steps)
}

// noteIgnoreSpent gives the run's one max_ignore_steps notice, once the limit is used up: at the folder where the walk
// stopped, or at "." when the walk was over and a check asked.
func (w *walker) noteIgnoreSpent(at string) {
	if !w.ignoreWork.spent || w.ignoreWork.noticed {
		return
	}
	w.ignoreWork.noticed = true
	detail := NoticeDetail{Limit: "max_ignore_steps", Value: int64(w.limits.MaxIgnoreSteps), IgnoreSource: w.costliestIgnoreSource()}
	if w.ignoreWork.checking {
		w.ignoreWork.notices = append(w.ignoreWork.notices, newNotice(NoticeLimitReached, ".", detail))
		return
	}
	w.notice(NoticeLimitReached, at, detail)
}

// costliestIgnoreSource names the ignore file whose patterns took most steps, the first by name where several did.
func (w *walker) costliestIgnoreSource() string {
	most := ignoreSource{}
	consider := func(source *ignoreSource) {
		if source != nil && cmp.Or(cmp.Compare(source.steps, most.steps), cmp.Compare(most.name, source.name)) > 0 {
			most = *source
		}
	}
	for _, list := range w.ignore.builtin.excludes {
		consider(list.source)
	}
	for _, file := range w.ignoreFiles {
		consider(file.rules.source)
	}
	return most.name
}

// askDespiteStop runs ask, a question from a check about a path that ignore rules may match. A limit that stopped the walk
// does not stop the checks, so it runs as if the walk had not stopped. It reports false when max_ignore_steps is used up,
// before ask or in it, so that nothing says what the rules make of the path.
func (w *walker) askDespiteStop(ask func()) bool {
	stopped := w.stopped
	w.stopped, w.ignoreWork.checking = false, true
	defer func() { w.stopped, w.ignoreWork.checking = stopped || w.err != nil, false }()
	if !w.ignoreWork.spent {
		ask()
	}
	w.noteIgnoreSpent(".")
	return !w.ignoreWork.spent
}
