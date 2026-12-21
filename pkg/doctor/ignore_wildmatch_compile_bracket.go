package doctor

import "strings"

// compileBracket compiles the bracket expression that starts at text[p], just after its "[", as git's dowild reads
// one: "!" or "^" negates it, a "]" right after the opening is literal, "a-z" is a byte range, "\" escapes, and
// "[:name:]" is a character class. It returns the token and where the pattern goes on after the closing "]". A
// bracket that never closes, or names a class git does not know, reports false, and compiles to wildBroken, which ends
// a match. It passes progress the end of each element it has read, so a bracket as long as the file counts its bytes
// as work as it goes, not only once it closes; it stops, as at a bracket that never closes, when progress reports
// false (review round 3; CI on PR 1408 saw a half-million "[:" bracket go 117 ms without a look at the context).
func compileBracket(text string, p int, read *readCounter, progress func(int) bool) (byteSet, int, bool) {
	b := bracketCompiler{text: text, failedClassAt: -1, read: read}
	pch := byteAt(text, p)
	negated := pch == '!' || pch == '^'
	if negated {
		p++
	}
	for {
		var ok bool
		if p, ok = b.element(p); !ok || !progress(p) {
			return byteSet{}, len(text), false
		}
		p++
		if byteAt(text, p) == ']' {
			break
		}
	}
	if negated {
		b.set = b.set.complement()
	}
	return b.set, p + 1, true
}

// bracketCompiler is one bracket expression being compiled. failedClassAt is the "]" where the last "[:" that named
// no class stopped: every later "[:" before it stops at that same "]" and fails the same way, so it is read as a
// literal "[" without scanning again, which keeps a bracket of many "[:" linear (review round 3, R3-H1).
type bracketCompiler struct {
	text          string
	set           byteSet
	prev          byte
	failedClassAt int
	// read counts the bytes a class scans as steps of the run, so a scan that came back over bytes it had read would
	// show in the run's work.
	read *readCounter
}

// element adds the element at text[p] and returns where it ends, and false when the pattern ends inside the bracket or
// names a class git does not know.
func (b *bracketCompiler) element(p int) (int, bool) {
	pch := byteAt(b.text, p)
	switch {
	case pch == 0:
		return p, false
	case pch == '\\':
		p++
		pch = byteAt(b.text, p)
		b.add(pch)
		return p, pch != 0
	case pch == '-' && b.prev != 0 && byteAt(b.text, p+1) != 0 && byteAt(b.text, p+1) != ']':
		return b.rangeTo(p + 1)
	case pch == '[' && byteAt(b.text, p+1) == ':' && p+2 > b.failedClassAt:
		return b.class(p)
	}
	b.add(pch)
	return p, true
}

func (b *bracketCompiler) add(c byte) {
	b.set.add(c)
	b.prev = c
}

// rangeTo adds the range from the previous byte to the bound at text[p], which a "\" may escape.
func (b *bracketCompiler) rangeTo(p int) (int, bool) {
	bound := b.text[p]
	if bound == '\\' {
		p++
		bound = byteAt(b.text, p)
		if bound == 0 {
			return p, false
		}
	}
	b.set.addRange(b.prev, bound)
	b.prev = 0
	return p, true
}

// class adds "[:name:]" at text[p]. Where no ":]" closes it before the next "]", the "[" is an ordinary byte of the
// bracket, as in git.
func (b *bracketCompiler) class(p int) (int, bool) {
	start := p + 2
	end := strings.IndexByte(b.text[start:], ']')
	if end < 0 {
		return len(b.text), false
	}
	end += start
	if !b.read.add(end - start) {
		return len(b.text), false
	}
	if end == start || b.text[end-1] != ':' {
		b.failedClassAt = end
		b.add('[')
		return p, true
	}
	set, known := wildClassSets[b.text[start:end-1]]
	b.set = b.set.union(set)
	b.prev = 0
	return end, known
}
