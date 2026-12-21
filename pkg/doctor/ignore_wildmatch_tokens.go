package doctor

// wildKind is what one element of a compiled pattern matches.
type wildKind int8

const (
	wildLiteral wildKind = iota
	wildAny
	wildSet
	wildStars
	// wildNever is a "\" that ends the pattern, or a pattern longer than any path, which no path matches.
	wildNever
	// wildBroken is a bracket that never closes or names a class git does not know; reaching it ends the match.
	wildBroken
)

// wildToken is one element of a compiled pattern, 12 bytes and pointer-free, so a file's compiled patterns take memory
// in proportion to its bytes (review round 4, R4-H1). A literal is n bytes of the pattern's text from off: a run of
// plain bytes, a "/" next to a run of stars, kept alone so the run can see it, or one byte a "\" escaped, which escaped
// marks and which a star does not skip ahead to. A run of "?" is n of them. A bracket's bytes are the file's set at
// off, its negation applied. A run of two or more stars that starts the pattern or follows "/", and ends it or is
// followed by "/", is alone: only such a run matches across folders, and any other acts as one "*".
type wildToken struct {
	kind    wildKind
	escaped bool
	alone   bool
	stars   int8
	off     int32
	n       int32
}

// patternCompiler compiles patterns into one file's rules, counting what it reads as steps of the run.
type patternCompiler struct {
	rules *ignoreRules
	sets  map[byteSet]int32
	read  *readCounter
	text  string
	start int
	// counted is how far into text the bytes compiled have been counted as work.
	counted int
	// stopped is set once counting reports that the run must stop.
	stopped bool
}

// chargeTo counts the bytes compiled up to text[i] and reports whether compiling may go on.
func (c *patternCompiler) chargeTo(i int) bool {
	if !c.stopped && !c.read.add(i-c.counted) {
		c.stopped = true
	}
	c.counted = max(c.counted, i)
	return !c.stopped
}

// compile appends text's tokens to the file's rules and returns where they start, how many there are, whether the
// pattern has two or more runs of stars, whose match keeps each call's result, and the fewest bytes of a path it can
// match. It reads text in one pass. A run of
// three or more stars acts as "**", and a "**/" that starts the pattern or follows "/" and is followed straight away by
// another such "**/" matches what that one does, any number of folders, so it is dropped (review round 2, R2-H1b).
func (c *patternCompiler) compile(text string) (first, count int32, remember bool, minBytes int32) {
	c.text, c.start, c.counted = text, len(c.rules.tokens), 0
	for i := 0; i < len(text) && !c.stopped; {
		var token wildToken
		token, i = c.nextToken(i)
		c.rules.tokens = append(c.rules.tokens, token)
		c.dropChainedStarStars()
		if !c.chargeTo(i) || token.kind == wildBroken {
			break
		}
	}
	runs := c.markAlone()
	tokens := c.rules.tokens[c.start:]
	return int32(c.start), int32(len(tokens)), runs > 1, c.minPathBytes(tokens)
}

// minPathBytes is the fewest bytes of a path tokens can match: a match fails at once on a shorter path, so a pattern
// far longer than any path costs one step to reject, whatever its length (review round 4, R4-H1). A run of stars takes
// none, and neither does the "/" after a run that is alone, since "**/" matches zero folders.
func (c *patternCompiler) minPathBytes(tokens []wildToken) int32 {
	var n int32
	for i, t := range tokens {
		switch {
		case t.kind == wildLiteral && i > 0 && tokens[i-1].kind == wildStars && tokens[i-1].alone && c.slash(t):
			n += t.n - 1
		case t.kind == wildLiteral || t.kind == wildAny:
			n += t.n
		case t.kind == wildSet:
			n++
		}
	}
	return n
}

// markAlone sets the alone mark of each run of stars in the pattern being compiled and returns how many runs there are.
func (c *patternCompiler) markAlone() int {
	tokens := c.rules.tokens[c.start:]
	runs := 0
	for i := range tokens {
		if tokens[i].kind == wildStars {
			c.rules.tokens[c.start+i].alone = tokens[i].stars > 1 && (i == 0 || c.slash(tokens[i-1])) &&
				(i == len(tokens)-1 || c.slash(tokens[i+1]))
			runs++
		}
	}
	return runs
}

func (c *patternCompiler) slash(t wildToken) bool {
	return t.kind == wildLiteral && t.n == 1 && c.text[t.off] == '/'
}

// dropChainedStarStars drops the "**/" before the one just compiled when it starts the pattern or follows "/", as it
// matches nothing the later one does not. It runs as each token is added, so a long chain never fills the arena or
// costs a pass after compiling that the run's deadline cannot interrupt (review round 5, R5-L3).
func (c *patternCompiler) dropChainedStarStars() {
	tokens := c.rules.tokens[c.start:]
	if i := len(tokens) - 4; i >= 0 && c.starStarSlashAt(tokens, i) && c.starStarSlashAt(tokens, i+2) {
		copy(tokens[i:], tokens[i+2:])
		c.rules.tokens = c.rules.tokens[:len(c.rules.tokens)-2]
	}
}

// starStarSlashAt reports a run of two or more stars at tokens[i], first or after "/", with a "/" after it.
func (c *patternCompiler) starStarSlashAt(tokens []wildToken, i int) bool {
	return i+1 < len(tokens) && tokens[i].kind == wildStars && tokens[i].stars > 1 &&
		(i == 0 || c.slash(tokens[i-1])) && c.slash(tokens[i+1]) && !tokens[i+1].escaped
}
