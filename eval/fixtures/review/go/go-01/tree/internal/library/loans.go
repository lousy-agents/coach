package library

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Lent returns how many copies of a piece are at the singers' homes.
func (l *Library) Lent(id string) int {
	n := 0
	for _, loan := range l.Loans {
		if strings.EqualFold(loan.PieceID, id) {
			n += loan.Copies
		}
	}
	return n
}

// Lend gives n copies of a piece to a singer. A singer who has copies of the
// piece already gets the new date for all of them.
func (l *Library) Lend(id, singer string, n int, due Day) error {
	p, err := l.Piece(id)
	if err != nil {
		return err
	}
	singer = strings.TrimSpace(singer)
	if singer == "" {
		return errors.New("a loan needs the name of a singer")
	}
	if n < 1 {
		return fmt.Errorf("cannot lend %d copies", n)
	}
	if free := p.Copies - l.Lent(p.ID); n > free {
		return fmt.Errorf("not enough copies: %s has %d on the shelf", p.ID, max(free, 0))
	}
	if i := l.loanIndex(p.ID, singer); i >= 0 {
		l.Loans[i].Copies += n
		l.Loans[i].Due = due
		return nil
	}
	l.Loans = append(l.Loans, Loan{PieceID: p.ID, Singer: singer, Copies: n, Due: due})
	return nil
}

// Return takes back all copies of a piece from a singer and returns how many
// came back.
func (l *Library) Return(id, singer string) (int, error) {
	p, err := l.Piece(id)
	if err != nil {
		return 0, err
	}
	i := l.loanIndex(p.ID, strings.TrimSpace(singer))
	if i < 0 {
		return 0, fmt.Errorf("%s has no copies of %s", singer, p.ID)
	}
	n := l.Loans[i].Copies
	l.Loans = slices.Delete(l.Loans, i, i+1)
	return n, nil
}

func (l *Library) loanIndex(id, singer string) int {
	return slices.IndexFunc(l.Loans, func(loan Loan) bool {
		return loan.PieceID == id && strings.EqualFold(loan.Singer, singer)
	})
}

// LoansOf returns the loans of one singer, or of everybody if singer is empty,
// with the earliest date first. If before is not empty, only loans that are due
// before that day count.
func (l *Library) LoansOf(singer string, before Day) []Loan {
	var found []Loan
	for _, loan := range l.Loans {
		if singer != "" && !strings.EqualFold(loan.Singer, singer) || before != "" && loan.Due >= before {
			continue
		}
		found = append(found, loan)
	}
	slices.SortFunc(found, func(a, b Loan) int {
		return cmp.Or(
			cmp.Compare(a.Due, b.Due),
			cmp.Compare(strings.ToLower(a.Singer), strings.ToLower(b.Singer)),
			cmp.Compare(a.PieceID, b.PieceID),
		)
	})
	return found
}
