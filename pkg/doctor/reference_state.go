package doctor

import "slices"

// referenceState is what the broken-reference rule builds while the run reads the instruction files.
type referenceState struct {
	rule criterion
	// paths lists, for each real file the rule reads, the instruction paths that lead to it, in path order, and done
	// holds those the run read or could not.
	paths map[string][]string
	done  map[string]bool
	held  heldReferences
	// checked counts the references checked so far, against max_references, and stopped is set once one passed it.
	checked int
	stopped bool
	// fates remembers why each missing path is missing.
	fates      map[string]missingFate
	fateMemory missingMemory
	// folders holds each folder above a missing path that is there, with the ignore rules inside it.
	folders map[string]missingFolder
	// found holds the findings so far, never many more than twice max_findings_per_rule, and leftOut how many past the
	// limit were dropped.
	found   []Finding
	leftOut int
	notices []Notice
	// submodules is what .gitmodules names, once a missing target made the run read it.
	submodules *submodulePaths
}

// noteReferenceFiles notes the files the broken-reference rule reads: the instruction files, among agents, of the
// formats its catalog entry names.
func (w *walker) noteReferenceFiles(agents []walkedFile) {
	rule, found := w.spec.referenceRule()
	if !found {
		return
	}
	w.references.rule = rule
	w.references.paths, w.references.done = map[string][]string{}, map[string]bool{}
	w.references.fates, w.references.folders = map[string]missingFate{}, map[string]missingFolder{}
	for _, file := range agents {
		if !w.tick() {
			return
		}
		if !w.awaitsRoots(file) {
			w.noteReferenceFile(file)
		}
	}
}

// noteReferenceFile notes file when the rule reads it. The import checks may add one after the others.
func (w *walker) noteReferenceFile(file walkedFile) {
	if !slices.Contains(w.references.rule.args.brokenReference.InstructionFormats, w.spec.instructionFormatOf(file.path)) {
		return
	}
	paths := w.references.paths[file.real]
	at, _ := slices.BinarySearch(paths, file.path)
	w.references.paths[file.real] = slices.Insert(paths, at, file.path)
}

// awaits reports a real file whose references the rule reads and has not read yet.
func (s *referenceState) awaits(real string) bool {
	return !s.stopped && len(s.paths[real]) > 0 && !s.done[real]
}

// noteRead notes that the run read real, or could not, so it is not opened again for its references, and holds the
// ones it found until the file's turn comes.
func (s *referenceState) noteRead(real string, references []reference, limit int) {
	if !s.awaits(real) {
		return
	}
	s.done[real] = true
	s.held.add(real, references)
	if s.held.count/2 > limit {
		s.held.trim(limit, func(real string) string { return s.paths[real][0] })
	}
}

// take returns the references held for real and holds them no longer.
func (s *referenceState) take(real string) []reference { return s.held.take(real) }

// stop ends the rule: nothing more is read or checked for it.
func (s *referenceState) stop() {
	s.stopped, s.held.byFile = true, nil
}

// keep adds a finding, and once there are twice as many as limit allows drops those past it, so a file of broken links
// costs memory bounded by limit.
func (s *referenceState) keep(finding Finding, limit int) {
	s.found = append(s.found, finding)
	if len(s.found)/2 > limit {
		s.cut(limit)
	}
}

// cut sorts the findings by location and drops those past limit. The ones it keeps are the first by location of all
// those kept so far.
func (s *referenceState) cut(limit int) {
	slices.SortFunc(s.found, compareLocations)
	if over := len(s.found) - limit; over > 0 {
		clear(s.found[limit:])
		s.found = s.found[:limit]
		s.leftOut = saturatingAdd(s.leftOut, over)
	}
}

// finishReferences puts the findings in order and cuts them to max_findings_per_rule, with one notice that counts the
// ones left out.
func (w *walker) finishReferences() {
	limit := w.limits.MaxFindingsPerRule
	w.references.cut(limit)
	if w.references.leftOut > 0 {
		w.references.notices = append(w.references.notices, newNotice(NoticeLimitReached, ".", NoticeDetail{
			Limit: "max_findings_per_rule", Value: int64(limit), RuleID: w.references.rule.ID, Count: w.references.leftOut,
		}))
	}
}
