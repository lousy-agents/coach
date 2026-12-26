package vscodefront

import (
	"errors"
	"slices"
)

// ErrTooDeep: the header nests lists or mappings deeper than this package reads.
var ErrTooDeep = errors.New("vscodefront: nested too deep")

// Kind says what a key gives.
type Kind int

const (
	// Text: the key gives text.
	Text Kind = iota
	// List: the key gives a list, which VS Code takes for no applyTo.
	List
	// Mapping: the key gives keys of its own, which it does not take either.
	Mapping
)

// Entry is a key at the top of a header.
type Entry struct {
	Key Scalar
	// Kind says which of the next two holds what the key gives; for a Mapping neither does.
	Kind Kind
	Text Scalar
	// Items holds the items of a List that are text themselves, for one of Keys.WithItems.
	Items []Scalar
}

// Keys names the keys to read. The items of a list are kept only for those in WithItems.
type Keys struct{ WithItems, WithoutItems []string }

// Read returns the first entry of each of keys, in the order header, the text between the lines of dashes, gives
// them. It calls tick as it reads, and returns what it has when tick returns false.
func Read(header []byte, keys Keys, tick func() bool) ([]Entry, error) {
	r := reading{keys: keys}
	p := parser{scanner: &scanner{text: header, tick: tick}}
	p.skipSpace()
	if p.current().kind == documentStart {
		p.advance()
		p.skipSpace()
	}
	switch {
	case p.afterIndentation(0).kind == mapStart:
		p.skipIndentation()
		p.flowMapping(r.entry)
	case p.startsMapping():
		p.blockMapping(p.current().indent(), r.entry)
	}
	switch {
	case p.tooDeep:
		return nil, ErrTooDeep
	case p.scanner.failed:
		return nil, nil
	}
	return r.entries, nil
}

// reading gathers the entries that Read returns.
type reading struct {
	keys    Keys
	entries []Entry
}

func (r *reading) entry(key token) (onItem func(Scalar), onValue func(value)) {
	if !r.wants(string(key.text)) {
		return nil, func(value) {}
	}
	entry := Entry{Key: scalarOf(key)}
	if slices.Contains(r.keys.WithItems, string(key.text)) {
		onItem = func(item Scalar) { entry.Items = append(entry.Items, item) }
	}
	return onItem, func(read value) {
		entry.Text = read.scalar
		switch read.kind {
		case isList:
			entry.Kind = List
		case isMapping:
			entry.Kind = Mapping
		}
		r.entries = append(r.entries, entry)
	}
}

func (r *reading) wants(key string) bool {
	for _, entry := range r.entries {
		if string(entry.Key.Text) == key {
			return false
		}
	}
	return slices.Contains(r.keys.WithItems, key) || slices.Contains(r.keys.WithoutItems, key)
}
