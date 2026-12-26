package doctor

import "strings"

// reference is one Markdown link or frontmatter value that may name a path: target is the target as written, evidence
// the start of the text the finding quotes, and at where the target is in the file.
type reference struct {
	target, evidence string
	at               Range
	// inFrontmatter marks a frontmatter value. Any other reference is a Markdown link, whose target may hold
	// CommonMark's backslash escapes and entities.
	inFrontmatter bool
}

// address returns the target as the address a renderer reads: for a link, with CommonMark's escapes and entities
// decoded. charge counts the bytes that decoding reads.
func (r reference) address(charge func(int) bool) string {
	if r.inFrontmatter {
		return r.target
	}
	return withoutEscapes(r.target, charge)
}

// referenceReading is one path a target may mean. plain marks the target as an address without its line number, which is
// the one that ignore rules are written for.
type referenceReading struct {
	path  string
	plain bool
}

// readings returns the paths a target may mean, the likeliest first: its address without its fragment and query and with
// its percent-encodings decoded, and the target as written, each then without the line number it may end in. A target
// that is only a fragment or a query, or is empty, reads as the empty path, which is the folder of the file that holds
// it. No reading makes a backslash a separator (AC-5.2).
func (r reference) readings(charge func(int) bool) []referenceReading {
	address, _, _ := strings.Cut(r.address(charge), "#")
	address, _, _ = strings.Cut(address, "?")
	address = percentDecoded(address, charge)
	readings := withLineNumber(make([]referenceReading, 0, 4), address)
	readings[len(readings)-1].plain = true
	if r.target != address {
		readings = withLineNumber(readings, r.target)
	}
	return readings
}

// targets returns the readings with what the run needs to know of each before it looks for it.
func (r reference) targets(charge func(int) bool) []referenceTarget {
	targets := make([]referenceTarget, 0, 4)
	for _, reading := range r.readings(charge) {
		targets = append(targets, newReferenceTarget(reading))
	}
	return targets
}

// withLineNumber adds target to readings, and target without the line number it ends in, if it does.
func withLineNumber(readings []referenceReading, target string) []referenceReading {
	readings = append(readings, referenceReading{path: target})
	if path := withoutLineNumber(target); path != target {
		readings = append(readings, referenceReading{path: path})
	}
	return readings
}

// withoutLineNumber drops the :line or :line:column an editor or a compiler ends a path with (consensus panel round 18,
// Q3).
func withoutLineNumber(target string) string {
	path := withoutNumber(withoutNumber(target))
	if path == "" {
		return target
	}
	return path
}

// withoutNumber drops a colon and the digits after it from target's end.
func withoutNumber(target string) string {
	path := strings.TrimRight(target, "0123456789")
	if len(path) == len(target) || !strings.HasSuffix(path, ":") {
		return target
	}
	return path[:len(path)-1]
}
