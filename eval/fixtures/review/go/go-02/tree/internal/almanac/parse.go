package almanac

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"example.com/tidebook/internal/tide"
)

// maxHeight is above every tide and storm surge on earth.
const maxHeight = 30

// parseHarbour reads the text of a table: header lines like "name: Brest" and
// lines like "2026-03-01 04:12 H 5.10".
func parseHarbour(text string) (Harbour, error) {
	var h Harbour
	var extremes []tide.Extreme
	number := 0
	for line := range strings.Lines(text) {
		number++
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if line[0] >= '0' && line[0] <= '9' {
			e, err := parseExtreme(line)
			if err != nil {
				return Harbour{}, fmt.Errorf("line %d: %w", number, err)
			}
			extremes = append(extremes, e)
			continue
		}
		if err := parseHeader(&h, line); err != nil {
			return Harbour{}, fmt.Errorf("line %d: %w", number, err)
		}
	}
	series, err := tide.NewSeries(extremes)
	h.Tide = series
	return h, err
}

func parseHeader(h *Harbour, line string) error {
	key, value, ok := strings.Cut(line, ":")
	if !ok || strings.ToLower(strings.TrimSpace(key)) != "name" {
		return fmt.Errorf("unknown line %q", line)
	}
	h.Name = strings.TrimSpace(value)
	return nil
}

func parseExtreme(line string) (tide.Extreme, error) {
	fields := strings.Fields(line)
	if len(fields) != 4 {
		return tide.Extreme{}, fmt.Errorf("want date, time, H or L and height, not %q", line)
	}
	at, err := time.Parse("2006-01-02 15:04", fields[0]+" "+fields[1])
	if err != nil {
		return tide.Extreme{}, fmt.Errorf("%q is not a date and time", fields[0]+" "+fields[1])
	}
	kind, ok := map[string]tide.Kind{"H": tide.High, "L": tide.Low}[strings.ToUpper(fields[2])]
	if !ok {
		return tide.Extreme{}, fmt.Errorf("%q is neither H nor L", fields[2])
	}
	height, err := strconv.ParseFloat(fields[3], 64)
	if err != nil || math.IsNaN(height) || math.Abs(height) > maxHeight {
		return tide.Extreme{}, fmt.Errorf("%q is not a height in metres", fields[3])
	}
	return tide.Extreme{Time: at, Kind: kind, Height: height}, nil
}
