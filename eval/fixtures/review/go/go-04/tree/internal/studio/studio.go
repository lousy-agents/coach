// Package studio has the rules of a shared pottery studio.
package studio

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"example.com/kilnbook/internal/pottery"
)

// Errors that callers can tell apart.
var (
	ErrNotAllowed   = errors.New("not allowed")
	ErrUnknownPiece = errors.New("no such piece")
)

// Journal keeps all events in order.
type Journal interface {
	Events() ([]Event, error)
	// Append calls next with the events so far and adds the event that it
	// returns. No other event gets in between.
	Append(next func(past []Event) (Event, error)) error
}

// Studio is the members and what happened to their pieces.
type Studio struct {
	members []pottery.Member
	journal Journal
	now     func() time.Time
}

// New returns a studio.
func New(members []pottery.Member, journal Journal, now func() time.Time) *Studio {
	return &Studio{members: members, journal: journal, now: now}
}

// Desk is the studio as one member may use it.
type Desk struct {
	studio *Studio
	member pottery.Member
}

// Desk returns the desk of the member with that name.
func (s *Studio) Desk(name string) (*Desk, error) {
	i := slices.IndexFunc(s.members, func(m pottery.Member) bool { return strings.EqualFold(m.Name, name) })
	if i < 0 {
		return nil, fmt.Errorf("%w: %s is not a member", ErrNotAllowed, name)
	}
	return &Desk{studio: s, member: s.members[i]}, nil
}

// Add adds a raw piece that belongs to the member.
func (d *Desk) Add(name string, size pottery.Size) (pottery.Piece, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return pottery.Piece{}, errors.New("a piece needs a name")
	}
	p := pottery.Piece{Name: name, Owner: d.member.Name, Size: size, Stage: pottery.Raw, Since: d.studio.now()}
	err := d.studio.journal.Append(func(past []Event) (Event, error) {
		p.Number = 1
		for _, e := range past {
			if e.Added != nil {
				p.Number = e.Added.Number + 1
			}
		}
		return Event{At: p.Since, By: d.member.Name, Added: &p}, nil
	})
	return p, err
}

// Pieces returns the pieces of the member, or of everybody, by their numbers.
func (d *Desk) Pieces(all bool) ([]pottery.Piece, error) {
	if all && !d.member.Staff {
		return nil, fmt.Errorf("%w: only the staff sees all pieces", ErrNotAllowed)
	}
	events, err := d.studio.journal.Events()
	if err != nil {
		return nil, err
	}
	var found []pottery.Piece
	for _, p := range replay(events) {
		if all || p.Owner == d.member.Name {
			found = append(found, p)
		}
	}
	slices.SortFunc(found, func(a, b pottery.Piece) int { return cmp.Compare(a.Number, b.Number) })
	return found, nil
}

// Move brings a piece to its next stage.
func (d *Desk) Move(number int, to pottery.Stage) error {
	return d.change(number, func(p pottery.Piece) (Event, error) {
		if to.NeedsKiln() && !d.member.Staff {
			return Event{}, fmt.Errorf("%w: only the staff fires pieces", ErrNotAllowed)
		}
		if next, ok := p.Stage.Next(); !ok || next != to {
			return Event{}, fmt.Errorf("piece %d is %s and cannot become %s", number, p.Stage, to)
		}
		return Event{Moved: []int{number}, To: to}, nil
	})
}

// Remove takes a piece out of the studio.
func (d *Desk) Remove(number int) error {
	return d.change(number, func(p pottery.Piece) (Event, error) {
		if p.Stage != pottery.Raw && !d.member.Staff {
			return Event{}, fmt.Errorf("%w: only the staff removes pieces that were fired", ErrNotAllowed)
		}
		return Event{Removed: number}, nil
	})
}

// change adds an event for a piece that the member may change.
func (d *Desk) change(number int, decide func(pottery.Piece) (Event, error)) error {
	return d.studio.journal.Append(func(past []Event) (Event, error) {
		p, ok := replay(past)[number]
		if !ok {
			return Event{}, fmt.Errorf("%w: %d", ErrUnknownPiece, number)
		}
		if p.Owner != d.member.Name && !d.member.Staff {
			return Event{}, fmt.Errorf("%w: piece %d belongs to %s", ErrNotAllowed, number, p.Owner)
		}
		e, err := decide(p)
		e.At, e.By = d.studio.now(), d.member.Name
		return e, err
	})
}

// Event is one thing that happened. Only one of Added, Moved and Removed is set.
type Event struct {
	At      time.Time
	By      string
	Added   *pottery.Piece `json:",omitempty"`
	Moved   []int          `json:",omitempty"`
	To      pottery.Stage  `json:",omitempty"`
	Removed int            `json:",omitempty"`
}

// replay returns the pieces by number after all events.
func replay(events []Event) map[int]pottery.Piece {
	pieces := map[int]pottery.Piece{}
	for _, e := range events {
		if e.Added != nil {
			pieces[e.Added.Number] = *e.Added
		}
		for _, number := range e.Moved {
			if p, ok := pieces[number]; ok {
				p.Stage, p.Since = e.To, e.At
				pieces[number] = p
			}
		}
		delete(pieces, e.Removed)
	}
	return pieces
}
