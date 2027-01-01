package main

import (
	"fmt"
	"strings"

	"example.com/kilnbook/internal/pottery"
)

func formatPieces(pieces []pottery.Piece) string {
	var b strings.Builder
	for _, p := range pieces {
		fmt.Fprintf(&b, "%4d  %-9s  since %s  %s, %s, %s\n",
			p.Number, p.Stage, p.Since.Format("2006-01-02"), p.Owner, p.Name, p.Size)
	}
	return b.String()
}
