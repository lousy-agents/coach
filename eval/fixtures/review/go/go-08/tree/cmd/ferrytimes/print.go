package main

import (
	"bytes"
	"fmt"
	"io"
	"text/tabwriter"

	"example.com/ferrytimes/internal/domain"
)

func printChanges(w io.Writer, changes []domain.Change) error {
	if len(changes) == 0 {
		_, err := fmt.Fprintln(w, "no changes")
		return err
	}
	var page bytes.Buffer
	columns := tabwriter.NewWriter(&page, 0, 0, 2, ' ', 0)
	for _, change := range changes {
		if _, err := fmt.Fprintf(columns, "%s\t%s\n", change.Key, change.Text); err != nil {
			return err
		}
	}
	if err := columns.Flush(); err != nil {
		return err
	}
	_, err := page.WriteTo(w)
	return err
}
