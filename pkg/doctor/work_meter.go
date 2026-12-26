package doctor

// workMeter counts the bytes a scan reads as steps of the run's work.
type workMeter struct {
	tick    func() bool
	charged int
	stopped bool
}

// markWork is how many bytes a mark of Markdown counts as on top of its own, since each is kept and matched, which takes
// many times as long as reading past a letter.
const markWork = 16

// charge counts n bytes of scanning, one step for each readBytesPerCharge, and reports whether the scan may go on.
func (m *workMeter) charge(n int) bool {
	m.charged += n
	for m.charged >= readBytesPerCharge {
		m.charged -= readBytesPerCharge
		if !m.tick() {
			m.stopped = true
			return false
		}
	}
	return !m.stopped
}

// longRead counts a read of one long text as work while it goes on, a piece at a time, so that a run looks at its context
// in the middle of it too.
type longRead struct {
	charge  func(int) bool
	counted int
}

// upTo says that the read has come to at. It reports false when it must stop.
func (r *longRead) upTo(at int) bool {
	return at-r.counted < bytesPerPiece || r.end(at)
}

// end is upTo for the end of the text, where what is left counts however little it is.
func (r *longRead) end(at int) bool {
	read := at - r.counted
	r.counted = at
	return r.charge(read)
}

// bytesPerPiece is how much of a long text is read before it is counted.
const bytesPerPiece = 4 << 10
