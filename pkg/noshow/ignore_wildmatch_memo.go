package noshow

import "math"

// wildMemo keeps the result of each call of one match, by the token and the text place it starts at. All the matches of a
// run share the same cells, each marking the ones it wrote with its own number, so that none has to clear them first. A
// match too large for them keeps its results in a map. The zero value keeps nothing.
type wildMemo struct {
	// cells holds one cell for each token and each place: the number of the match that wrote it, times 4, and its result.
	cells  []uint32
	match  uint32
	places int
	large  map[[2]int]int
}

// mostMemoCells bounds the cells the run holds, at 1 MiB. A path of 2,500 bytes fits with 100 tokens.
const mostMemoCells = 256 << 10

func (m *ignoreMatching) newMemo(tokens, textBytes int) wildMemo {
	places := textBytes + 1
	if places > mostMemoCells/max(tokens, 1) {
		return wildMemo{large: map[[2]int]int{}}
	}
	if cells := tokens * places; cells > len(m.cells) {
		m.cells, m.match = make([]uint32, max(cells, 1<<10, min(2*len(m.cells), mostMemoCells))), 0
	}
	if m.match == math.MaxUint32/4 {
		clear(m.cells)
		m.match = 0
	}
	m.match++
	return wildMemo{cells: m.cells[:tokens*places], match: m.match, places: places}
}

func (m *wildMemo) used() bool { return m.places > 0 || m.large != nil }

// at returns the result kept for token p and text place t. None is kept for the place past the last token, which takes no
// work.
func (m *wildMemo) at(p, t int) (int, bool) {
	if m.large != nil {
		result, ok := m.large[[2]int{p, t}]
		return result, ok
	}
	cell := p*m.places + t
	if cell >= len(m.cells) || m.cells[cell]/4 != m.match {
		return 0, false
	}
	return int(m.cells[cell] % 4), true
}

func (m *wildMemo) keep(p, t, result int) {
	if m.large != nil {
		m.large[[2]int{p, t}] = result
		return
	}
	if cell := p*m.places + t; cell < len(m.cells) {
		m.cells[cell] = m.match*4 + uint32(result)
	}
}
