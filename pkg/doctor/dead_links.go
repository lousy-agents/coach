package doctor

// deadLinks lists, for each link that leads to nothing, the agent files' paths that the walk and the copies met it at.
type deadLinks struct {
	// at lists the paths by the link's real path, and met those in the order the run came to them.
	at  map[string][]string
	met []string
	// looks counts the paths past the first of each link, up to max_link_copies.
	looks int
	// leftOut counts, for each link, the paths past that, and skipped the copies of each plan that were not looked at.
	leftOut map[string]leftOutPaths
	skipped map[*dirPlan]int
	// noticedAt holds the path of the notice that a copy gave each entry at an agent file's path, which at may leave out.
	noticedAt map[string]string
}

// leftOutPaths counts the paths of one link that the run did not list, and those of them that a rule reports it at.
type leftOutPaths struct{ all, reported int }

func newDeadLinks() deadLinks {
	return deadLinks{at: map[string][]string{}, leftOut: map[string]leftOutPaths{}, skipped: map[*dirPlan]int{}, noticedAt: map[string]string{}}
}

// skip counts one more copy of plan that is not looked at for its links to nothing.
func (d *deadLinks) skip(plan *dirPlan) {
	if plan.hasDead {
		d.skipped[plan]++
	}
}

// isDangling reports the notice of a link that leads to nothing at an agent file's path.
func (n planNotice) isDangling() bool {
	return n.agent && n.entry.kind == entryUnresolved && isDangling(n.entry.target.reason)
}

// noteDead notes path as one more that leads to the link at real, which leads to nothing.
func (w *walker) noteDead(real, path string) {
	switch _, isMet := w.dead.at[real]; {
	case !isMet:
		w.dead.met = append(w.dead.met, real)
	case w.deadIsFull():
		w.leaveOutDead(real, path, 1)
		return
	default:
		w.dead.looks++
	}
	w.dead.at[real] = append(w.dead.at[real], path)
}

func (w *walker) deadIsFull() bool { return w.dead.looks >= w.limits.MaxLinkCopies }

func (w *walker) leaveOutDead(real, path string, times int) {
	left := w.dead.leftOut[real]
	left.all += times
	if w.spec.reportsLinkAt(path) {
		left.reported += times
	}
	w.dead.leftOut[real] = left
}

// leaveOutSkipped counts the paths that the skipped copies would have given each link. A plan's context stands for the path
// of each of its copies.
func (w *walker) leaveOutSkipped() {
	for plan, times := range w.dead.skipped {
		w.leaveOutPlan(plan, times)
	}
}

func (w *walker) leaveOutPlan(plan *dirPlan, times int) {
	for _, n := range plan.notices {
		if n.isDangling() && w.tick() {
			w.leaveOutDead(joinRepoPath(plan.real, n.entry.name), plan.ctx+"/"+n.entry.name, times)
		}
	}
}
