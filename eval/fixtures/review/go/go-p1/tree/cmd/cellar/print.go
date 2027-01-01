package main

import (
	"fmt"
	"io"
	"text/tabwriter"

	"example.com/cellar/internal/domain"
)

func printWines(w io.Writer, wines []domain.Wine) error {
	table := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(table, "SKU\tNAME\tVINTAGE\tCOUNT")
	for _, wine := range wines {
		fmt.Fprintf(table, "%s\t%s\t%s\t%d\n", wine.SKU, wine.Name, wine.Vintage, wine.Count)
	}
	return table.Flush()
}
