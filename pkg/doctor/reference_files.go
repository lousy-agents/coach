package doctor

import "slices"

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

// forget takes back what noteReferenceFile noted for file, which no agent loads after all.
func (s *referenceState) forget(file walkedFile) {
	at, found := slices.BinarySearch(s.paths[file.real], file.path)
	if !found {
		return
	}
	s.paths[file.real] = slices.Delete(s.paths[file.real], at, at+1)
	if len(s.paths[file.real]) == 0 && s.held.byFile != nil {
		s.take(file.real)
	}
}
