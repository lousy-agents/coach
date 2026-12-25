package doctor

// frontmatterParser reads frontmatter one line at a time, keeping the key whose value the lines below it belong to.
type frontmatterParser struct {
	text    []byte
	tick    func() bool
	stopped bool
	seen    map[string]bool
	problem frontmatterProblem
	kept    frontmatter
	// current is the last top-level key; reading is true when the library reads it.
	current string
	reading bool
	// open is true when a key the library reads gave no value on its own line, so a block list may follow, and
	// itemIndent is that list's indent, -1 before its first item.
	open       bool
	itemIndent int
}

func newFrontmatterParser(text []byte, tick func() bool) *frontmatterParser {
	return &frontmatterParser{text: text, tick: tick, seen: map[string]bool{}, itemIndent: -1}
}

// going reports whether the parser should read on: no problem yet, and the run has not ended.
func (p *frontmatterParser) going() bool {
	if !p.stopped && !p.tick() {
		p.stopped = true
	}
	return !p.stopped && !p.problem.found()
}

func (p *frontmatterParser) fail(offset int, reason NoticeReason) {
	if !p.problem.found() {
		p.problem = frontmatterProblem{offset: offset, reason: reason}
	}
}

func (p *frontmatterParser) result() frontmatter {
	p.closeKey()
	if p.problem.found() || p.stopped {
		return frontmatter{problem: p.problem}
	}
	return p.kept
}

// emit records one string the current key gives, and reports whether the parser should read on.
func (p *frontmatterParser) emit(s frontmatterString) bool {
	if p.current == "applyTo" {
		p.kept.hasApplyTo = true
		p.kept.applyTo.add(s)
	} else {
		p.kept.references = append(p.kept.references, s)
	}
	return p.going()
}

// declare records that the current key gave a list, which may be empty.
func (p *frontmatterParser) declare() {
	if p.current == "applyTo" {
		p.kept.hasApplyTo = true
	}
}

// closeKey ends the current key's value.
func (p *frontmatterParser) closeKey() {
	p.current, p.reading, p.open, p.itemIndent = "", false, false, -1
}

// line reads the frontmatter line text[start:end]. Blank lines and comments are skipped wherever they are.
func (p *frontmatterParser) line(start, end int) {
	line := p.text[start:end]
	if isBlankOrComment(line) {
		return
	}
	indent := leadingSpaces(line)
	switch {
	case indent == 0 && line[0] == '\t':
		p.tabLine(start)
	case indent == 0:
		p.marginLine(start, end)
	default:
		p.indentedLine(start, end, indent)
	}
}

// tabLine handles a line a tab starts. YAML never indents with tabs, so only a value the library skips may hold one.
func (p *frontmatterParser) tabLine(start int) {
	if p.current == "" || p.reading {
		p.fail(start, ReasonIndentation)
	}
}
