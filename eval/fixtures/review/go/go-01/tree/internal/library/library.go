// Package library holds the pieces of a choir and the rules for lending them.
package library

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// MaxCopies is the largest number of copies that one piece can have.
const MaxCopies = 500

// ErrUnknownPiece is returned for a number that no piece has.
var ErrUnknownPiece = errors.New("no such piece")

// Piece is one work, with all copies that the choir has of it.
type Piece struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Composer string `json:"composer"`
	Copies   int    `json:"copies"`
}

// Loan is the copies of a piece that one singer has at home.
type Loan struct {
	PieceID string `json:"piece"`
	Singer  string `json:"singer"`
	Copies  int    `json:"copies"`
	Due     Day    `json:"due"`
}

// Library is the whole collection with its loans.
type Library struct {
	LastNumber int     `json:"last_number"`
	Pieces     []Piece `json:"pieces"`
	Loans      []Loan  `json:"loans"`
}

// Add puts a new piece into the library and returns it with its number.
func (l *Library) Add(p Piece) (Piece, error) {
	p.Title = strings.TrimSpace(p.Title)
	p.Composer = strings.TrimSpace(p.Composer)
	if p.Title == "" || p.Composer == "" {
		return Piece{}, errors.New("a piece needs a title and a composer")
	}
	if p.Copies < 1 || p.Copies > MaxCopies {
		return Piece{}, fmt.Errorf("copies must be between 1 and %d, not %d", MaxCopies, p.Copies)
	}
	for _, q := range l.Pieces {
		if strings.EqualFold(p.Title, q.Title) && strings.EqualFold(p.Composer, q.Composer) {
			return Piece{}, fmt.Errorf("the piece is in the library already: %s", q.ID)
		}
	}
	l.LastNumber++
	p.ID = fmt.Sprintf("P%03d", l.LastNumber)
	l.Pieces = append(l.Pieces, p)
	return p, nil
}

// Piece finds a piece by its number, in upper or lower case.
func (l *Library) Piece(id string) (Piece, error) {
	i := l.index(id)
	if i < 0 {
		return Piece{}, fmt.Errorf("%w: %s", ErrUnknownPiece, id)
	}
	return l.Pieces[i], nil
}

func (l *Library) index(id string) int {
	return slices.IndexFunc(l.Pieces, func(p Piece) bool { return strings.EqualFold(p.ID, id) })
}

// Search returns the pieces whose title, composer or number contain
// every word.
func (l *Library) Search(words []string) []Piece {
	var found []Piece
	for _, p := range l.Pieces {
		text := strings.ToLower(strings.Join([]string{p.ID, p.Title, p.Composer}, " "))
		missing := func(word string) bool { return !strings.Contains(text, strings.ToLower(word)) }
		if !slices.ContainsFunc(words, missing) {
			found = append(found, p)
		}
	}
	return found
}
