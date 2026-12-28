package noshow

// keyProblems gathers the problems with the keys that say which files a file is for, each real file's once.
type keyProblems struct {
	files []keyProblemFile
	// at is where each real file stands in files, by the key that its problems are about.
	at map[string]int
	// kept is how many problems files holds.
	kept    int
	notices []Notice
}

// keyProblemFile is a file with problems, at the first path that leads to it, with the others that the agent loads it at.
type keyProblemFile struct {
	path     string
	others   []string
	problems []keyProblem
	// leftOut is how many problems with single patterns are not in problems.
	leftOut int
}

// note keeps the problems found at file with key. Files come in path order, so past limit problems with patterns, which one
// file can have many of, the rest are only counted.
func (p *keyProblems) note(file walkedFile, key string, read keyReading, limit int) {
	id := key + " " + file.real
	if at, found := p.at[id]; found {
		p.files[at].others = append(p.files[at].others, file.path)
		return
	}
	kept := min(len(read.unmatchable.found), max(limit-p.kept, 0))
	p.kept += kept
	found := keyProblemFile{path: file.path, problems: read.unmatchable.keyProblems(kept), leftOut: read.unmatchable.leftOut + len(read.unmatchable.found) - kept}
	if read.problem.status != "" {
		found.problems = append(found.problems, read.problem)
	}
	if len(found.problems)+found.leftOut == 0 {
		return
	}
	if p.at == nil {
		p.at = map[string]int{}
	}
	p.at[id] = len(p.files)
	p.files = append(p.files, found)
}
