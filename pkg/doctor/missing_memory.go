package doctor

// missingMemory counts the paths with nothing there that the run remembers in one map, and their bytes. A tree can name
// far more of them than it holds files, so both are bounded: the paths by twice max_references, and the bytes by
// maxMissingBytes. Forgetting one costs a second look and changes no answer.
type missingMemory struct {
	paths, bytes int
}

// maxMissingBytes is how many bytes of missing paths one map holds (consensus panel round 20, Q1).
const maxMissingBytes = 16 << 20

// add counts path, and reports false, counting nothing, when there is no room for it.
func (m *missingMemory) add(path string, limits Limits) bool {
	if m.paths >= saturatingAdd(limits.MaxReferences, limits.MaxReferences) || m.bytes+len(path) > maxMissingBytes {
		return false
	}
	m.paths++
	m.bytes += len(path)
	return true
}

// rememberFate keeps why target is missing, and forgets every other when there is no room for it.
func (w *walker) rememberFate(target string, fate missingFate) {
	if !w.references.fateMemory.add(target, w.limits) {
		clear(w.references.fates)
		w.references.fateMemory = missingMemory{}
		w.references.fateMemory.add(target, w.limits)
	}
	w.references.fates[target] = fate
}

// noteFact remembers what is at real. Once there is no room for another path with nothing there, the run asks about each
// again when it meets it.
func (w *walker) noteFact(real string, fact pathFact) {
	if fact.reason != ReasonNotExist || w.knownMissing.add(real, w.limits) {
		w.known[real] = fact
	}
}
