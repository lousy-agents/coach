// Package report turns parts of a library into text for the terminal.
package report

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"example.com/choirlib/internal/library"
)

// Pieces lists pieces with the copies that are on the shelf.
func Pieces(lib *library.Library, pieces []library.Piece) string {
	rows := [][]string{{"No", "Composer", "Title", "Shelf", "Copies"}}
	for _, p := range pieces {
		rows = append(rows, []string{
			p.ID, p.Composer, p.Title,
			fmt.Sprint(max(p.Copies-lib.Lent(p.ID), 0)), fmt.Sprint(p.Copies),
		})
	}
	return columns(rows)
}

// Loans lists loans with the titles of their pieces.
func Loans(lib *library.Library, loans []library.Loan) string {
	rows := [][]string{{"Due", "Singer", "No", "Title", "Copies"}}
	for _, loan := range loans {
		title := "?"
		if p, err := lib.Piece(loan.PieceID); err == nil {
			title = p.Title
		}
		rows = append(rows, []string{string(loan.Due), loan.Singer, loan.PieceID, title, fmt.Sprint(loan.Copies)})
	}
	return columns(rows)
}

// columns pads the cells of each column to the same width.
func columns(rows [][]string) string {
	widths := make([]int, len(rows[0]))
	for _, row := range rows {
		for i, cell := range row {
			widths[i] = max(widths[i], utf8.RuneCountInString(cell))
		}
	}
	var b strings.Builder
	for _, row := range rows {
		var line strings.Builder
		for i, cell := range row {
			line.WriteString(cell)
			line.WriteString(strings.Repeat(" ", widths[i]-utf8.RuneCountInString(cell)+2))
		}
		b.WriteString(strings.TrimRight(line.String(), " "))
		b.WriteByte('\n')
	}
	return b.String()
}
