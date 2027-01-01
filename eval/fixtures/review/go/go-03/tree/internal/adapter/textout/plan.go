// Package textout prints plans as aligned text.
package textout

import (
	"fmt"
	"io"
	"text/tabwriter"

	"example.com/greenhouse/internal/domain"
)

// Runs prints one line for each run and a line with the total.
func Runs(w io.Writer, site string, runs []domain.Run) error {
	if _, err := fmt.Fprintf(w, "Watering for %s\n", site); err != nil {
		return err
	}
	table := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	for _, run := range runs {
		if _, err := fmt.Fprintf(table, "%s\t%s\t%d min\t%d L\n", run.Start, run.Zone, run.Minutes, run.Litres()); err != nil {
			return err
		}
	}
	if err := table.Flush(); err != nil {
		return err
	}
	_, err := fmt.Fprintf(w, "Total: %d L in %d runs\n", domain.TotalLitres(runs), len(runs))
	return err
}

// PumpWarning says when the valves draw more than the pump can hold.
func PumpWarning(w io.Writer, peak domain.Peak, limit int) error {
	_, err := fmt.Fprintf(w, "Warning: %d L/min at %s, but the pump holds %d L/min\n", peak.LitresPerMinute, peak.At, limit)
	return err
}
