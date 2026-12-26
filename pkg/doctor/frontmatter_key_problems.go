package doctor

// keyStatus says what became of a key that says which files a file is for, in the words of check_args.problems.
type keyStatus string

const (
	// Claude Code uses no key of the file: its frontmatter does not parse, is too long, or is not one mapping.
	keyUnparsed     keyStatus = "unparsed"
	keyTooLong      keyStatus = "too-long"
	keyNotInMapping keyStatus = "not-a-mapping"
	// keyHasNoText: the key gives something, and no string.
	keyHasNoText keyStatus = "no-text"
	// VS Code reads no string from the key: it gives a list or keys of its own, or is written where VS Code does not see it.
	keyIsList    keyStatus = "list"
	keyIsMapping keyStatus = "mapping"
	keyNotRead   keyStatus = "not-read"
	// VS Code reads the key, and a YAML parser would not read the same from it.
	keyNotYAML keyStatus = "not-yaml"
	// keyTextAfterQuotes: not YAML either, as more text follows the value's quotes, which VS Code leaves out.
	keyTextAfterQuotes keyStatus = "text-after-quotes"
	keyReadsDiffer     keyStatus = "reads-differ"
	keyNotClosed       keyStatus = "not-closed"
)

// keyStatusValues are the values check_args.problems may hold, by the key they are about.
var keyStatusValues = map[string]map[keyStatus]bool{
	rulePathsKey: setOf(keyUnparsed, keyTooLong, keyNotInMapping, keyHasNoText),
	applyToKey:   setOf(keyIsList, keyIsMapping, keyNotRead, keyNotYAML, keyTextAfterQuotes, keyReadsDiffer, keyNotClosed),
}

// keyProblem is a problem with a key, and where the key is written. Its status is "" when there is none.
type keyProblem struct {
	status   keyStatus
	key      string
	at       Range
	evidence RepositoryText
}

// problem is the problem status of the key name, placed where it is written as a key, or else where it first
// holds its name, or else at its start: an escape or an alias can write a key's name without its letters.
func (f keyFinder) problem(name string, status keyStatus) keyProblem {
	if problem := f.writtenProblem(name, status); problem.status != "" {
		return problem
	}
	place, found := f.find(name, isWrittenAnywhere)
	if !found {
		place = keyPlace{start: f.start, end: f.start + len(lineText(f.text[f.start:f.end]))}
	}
	return place.problem(f.text, name, status)
}

// writtenProblem is problem for a key that is written as one, and no problem when none is.
func (f keyFinder) writtenProblem(name string, status keyStatus) keyProblem {
	place, found := f.first([]string{name})
	if !found {
		return keyProblem{}
	}
	return place.problem(f.text, name, status)
}

func (p keyPlace) problem(text []byte, name string, status keyStatus) keyProblem {
	place := newLineCursor(text)
	return keyProblem{status: status, key: name, at: place.rangeOf(p.start, p.end), evidence: cutRepositoryText(text[p.start:p.end])}
}
