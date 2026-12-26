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
