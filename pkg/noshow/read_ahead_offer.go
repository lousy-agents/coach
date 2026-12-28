package noshow

import (
	"io/fs"
	"slices"
	"unicode/utf8"
)

// What one offer may cost. The walk's own goroutine makes offers too, between two looks at the context, and stop waits for
// a reader that makes one. Whatever is not offered, the walk lists itself.
const (
	// aheadMatchSteps is how many steps of matching an offer spends on whether one folder is ignored.
	aheadMatchSteps = 4 << 10
	// aheadOfferSteps is how many it spends on all the folders of one listing, at most.
	aheadOfferSteps = 512 << 10
	// aheadOffers is how many folders of one listing are offered.
	aheadOffers = 8 << 10
	// aheadContextGap is how many entries an offer goes through between two looks at the context.
	aheadContextGap = 1 << 10
)

// offer offers the folders among entries, those of dir, whose ignore rules, its own .gitignore included, are in
// dir.ignore. It starts with those the walk reaches first, and ends early once it has cost enough, or at a folder that
// takes too many steps by itself, since the ones after it would take as many. Once the context has ended it offers none,
// since the rules may then be cut short.
func (a *readAhead) offer(dir walkDir, entries []listedEntry) {
	if a == nil || dir.depth >= a.limits.MaxDepth || a.hasTooManyPatterns(dir.ignore) {
		return
	}
	rules := a.ownMatcher()
	var offered []*aheadFolder
	for i, entry := range entries {
		if len(offered) >= aheadOffers || rules.spent >= rules.budget || i%aheadContextGap == 0 && a.ctx.Err() != nil {
			break
		}
		if !a.mayWalk(dir, entry) {
			continue
		}
		path := joinRepoPath(dir.path, entry.name)
		walked := rules.isWalked(dir.ignore, path)
		if rules.steps > aheadMatchSteps {
			break
		}
		if walked {
			offered = append(offered, &aheadFolder{
				dir: walkDir{path: path, real: path, depth: dir.depth + 1, ignore: dir.ignore}, done: make(chan struct{}),
			})
		}
	}
	a.queue(offered, rules.budget-rules.spent)
}

// hasTooManyPatterns reports ignore rules that take more steps than an offer spends on one folder, unless an early pattern
// decides, since trying one takes a step at least. Matching with them here would mostly do the walk's work twice.
func (a *readAhead) hasTooManyPatterns(frames ignoreFrames) bool {
	patterns := 0
	for _, lists := range [][]ignoreList{frames, a.ignore.builtin.excludes} {
		for _, list := range lists {
			patterns += len(list.patterns)
		}
	}
	return patterns > aheadMatchSteps
}

// mayWalk reports an entry that the walk enters as a folder unless it is ignored.
func (a *readAhead) mayWalk(dir walkDir, entry listedEntry) bool {
	return entry.mode.IsDir() && entry.mode&fs.ModeSymlink == 0 && utf8.ValidString(entry.name) && !a.skipped(dir.path, entry.name)
}

// queue puts offered, in the order the walk reaches them, before all that was offered earlier, and gives back the steps the
// offer has left.
func (a *readAhead) queue(offered []*aheadFolder, stepsLeft int) {
	slices.Reverse(offered)
	a.mu.Lock()
	a.matchSteps += stepsLeft
	for _, folder := range offered {
		a.folders[folder.dir.real] = folder
	}
	a.next = append(a.next, offered...)
	a.mu.Unlock()
	if len(offered) > 0 {
		a.changed.Broadcast()
	}
}

// aheadRules decides which folders of one listing the ignore rules leave out, as the walk does, but counts no step toward
// the run's own: the walk asks about each folder again.
type aheadRules struct {
	builtin builtinIgnore
	// steps counts those of the folder asked about, and spent those of all, of which budget are allowed.
	steps, spent, budget int
}

// ownMatcher returns rules for one offer to use, since matching keeps state between paths, and sets steps aside for it. No
// offer gets more than its share of those left, so others made at the same time get some too.
func (a *readAhead) ownMatcher() *aheadRules {
	rules := &aheadRules{}
	a.mu.Lock()
	rules.budget = min(aheadOfferSteps, (a.matchSteps+aheadReaders)/(aheadReaders+1))
	a.matchSteps -= rules.budget
	a.mu.Unlock()
	rules.builtin = builtinIgnore{excludes: a.ignore.builtin.excludes, matching: &ignoreMatching{spend: rules.spend}}
	return rules
}

func (r *aheadRules) spend(_ *ignoreSource, steps int) bool {
	r.steps += steps
	r.spent += steps
	return r.steps <= aheadMatchSteps
}

// isWalked reports a folder that no ignore rule leaves out. It is no answer once steps is past aheadMatchSteps.
func (r *aheadRules) isWalked(frames ignoreFrames, path string) bool {
	r.steps = 0
	return !r.builtin.ignored(frames, path, true)
}
