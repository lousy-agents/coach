package studyreport

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"html"
	"io"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewanalysis"
)

const (
	chartWidth  = 1200
	rowHeight   = 112
	firstRow    = 232
	panelStart  = 250
	panelWidth  = 270
	panelSpread = 315
)

// panel draws one claim. place turns a value into a share of the panel's width, and middle means no difference.
type panel struct {
	title  string
	pick   func(reviewanalysis.Comparison) reviewanalysis.Claim
	place  func(float64) float64
	values func(reviewanalysis.Claim) string
	extent func(reviewanalysis.Interval) string
}

var panels = []panel{
	{"Planted problems missed", func(c reviewanalysis.Comparison) reviewanalysis.Claim { return c.GapRate }, func(v float64) float64 { return (v + 1) / 2 },
		func(c reviewanalysis.Claim) string {
			return fmt.Sprintf("%.0f%% against %.0f%%", 100*c.Treatment, 100*c.Comparator)
		},
		func(i reviewanalysis.Interval) string {
			return fmt.Sprintf("%s to %s points", points(i.Low), points(i.High))
		}},
	{"Added time", func(c reviewanalysis.Comparison) reviewanalysis.Claim { return c.Speed }, onLogScale,
		func(c reviewanalysis.Claim) string {
			return duration(c.Treatment) + " against " + duration(c.Comparator)
		}, times},
	{"Added tokens, not cached", func(c reviewanalysis.Comparison) reviewanalysis.Claim { return c.Tokens }, onLogScale,
		func(c reviewanalysis.Claim) string {
			return thousands(c.Treatment) + " against " + thousands(c.Comparator)
		}, times},
}

var armNames = map[string]string{"coach_hook": "Coach as a hook", "coach_tool": "Coach as a tool"}

var labelNames = map[reviewanalysis.Label]string{
	reviewanalysis.Supported: "Coach better", reviewanalysis.Refuted: "Blind review better",
	reviewanalysis.TooClose: "Too close to call", reviewanalysis.ChecksDisagree: "No verdict: checks disagree",
}

var languageNames = map[string]string{"go": "Go", "typescript": "TypeScript"}

// RunChart prints one SVG image that can be shown without the report around it: the primary claims, or the scan alone.
func RunChart(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("review-chart", flag.ContinueOnError)
	flags.SetOutput(stderr)
	path := flags.String("analysis", "", "output of review-analysis")
	scan := flags.String("scan", "", "output of review-scan, when there is no analysis")
	if flags.Parse(args) != nil {
		return inputInvalid
	}
	if *scan != "" {
		return runScanChart(*scan, stdout, stderr)
	}
	raw, err := readAnalysis(*path)
	var analysis Analysis
	if err == nil && raw != nil {
		err = json.Unmarshal(*raw, &analysis)
	}
	if err == nil && !analysis.compares() {
		err = errors.New("no comparison to draw: --analysis needs a file with finished tasks")
	}
	if err != nil {
		fmt.Fprintf(stderr, "coach-eval review-chart: %v\n", err)
		return inputInvalid
	}
	fmt.Fprint(stdout, Chart(analysis))
	return 0
}

func (a Analysis) compares() bool {
	for _, language := range a.Languages {
		if len(language.Experiments) > 0 {
			return true
		}
	}
	return false
}

// Chart draws every experiment as a row with one interval per claim. The image carries its own sample size and limits,
// because it will be seen without the report.
func Chart(analysis Analysis) string {
	var body strings.Builder
	var samples []string
	row := 0
	for _, name := range slices.Sorted(maps.Keys(analysis.Languages)) {
		language := analysis.Languages[name]
		if len(language.Experiments) == 0 {
			continue
		}
		planted := language.Arms["all"][0]
		samples = append(samples, fmt.Sprintf("%s: %s, %d planted problems", languageNames[name], language.finished(), planted.Inside.Of+planted.Outside.Of))
		for _, id := range slices.Sorted(maps.Keys(language.Experiments)) {
			comparison := language.Experiments[id]
			y := firstRow + row*rowHeight
			write(&body, 40, y+4, "600 20px", languageNames[name])
			write(&body, 40, y+28, "17px", armNames[comparison.Pair.Treatment])
			for i, each := range panels {
				each.draw(&body, panelStart+i*panelSpread, y, comparison)
			}
			row++
		}
	}
	height := firstRow + row*rowHeight + 94
	var svg strings.Builder
	fmt.Fprintf(&svg, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="%d" height="%d" font-family="Geist, Helvetica, Arial, sans-serif" fill="#121315"><rect width="100%%" height="100%%" fill="#ffffff"/>`, chartWidth, height, chartWidth, height)
	write(&svg, 40, 58, "600 34px", "Coach against a blind AI review")
	write(&svg, 40, 86, "17px", "Preliminary results, one run of each review per task. "+strings.Join(samples, ". ")+".")
	if gone, planted := analysis.fixedBeforeReview(); gone > 0 {
		write(&svg, 40, 112, "600 17px", fmt.Sprintf("The coding agent had fixed %d of %d planted problems before any review.", gone, planted))
		write(&svg, 40, 134, "600 17px", "So this cannot show which review misses less, and less time or fewer tokens is no win by itself.")
	}
	for i, each := range panels {
		x := panelStart + i*panelSpread
		write(&svg, x, 172, "600 19px", each.title)
		write(&svg, x, 194, "14px", "← Coach lower")
		fmt.Fprintf(&svg, `<text x="%d" y="194" font-size="14" text-anchor="end">Coach higher →</text>`, x+panelWidth)
	}
	svg.WriteString(body.String())
	write(&svg, 40, height-28, "15px", "Lower is better. The grey mark means no difference, and a verdict needs the whole orange line on one side. The study was run by Coach’s maker.")
	write(&svg, 40, height-52, "15px", "Problems that Coach has rules for have half of the weight in “missed”, and all others the other half.")
	svg.WriteString("</svg>\n")
	return svg.String()
}

// fixedBeforeReview goes by the blind review, which starts from the author's work without any hook.
func (a Analysis) fixedBeforeReview() (gone, planted int) {
	for _, language := range a.Languages {
		for _, arm := range language.Arms["all"] {
			if arm.Arm == "blind" {
				of := arm.Inside.Of + arm.Outside.Of
				gone, planted = gone+of-arm.StillThere.Of, planted+of
			}
		}
	}
	return gone, planted
}

func (p panel) draw(svg *strings.Builder, x, y int, comparison reviewanalysis.Comparison) {
	claim := p.pick(comparison)
	at := func(value float64) float64 { return float64(x) + panelWidth*min(1, max(0, p.place(value))) }
	fmt.Fprintf(svg, `<path d="M%d %dv36" stroke="#9a9ea5" stroke-width="2"/>`, x+panelWidth/2, y-18)
	write(svg, x, y+72, "600 14px", verdict(claim))
	if claim.Tasks == 0 {
		write(svg, x, y+34, "15px", "not measured")
		return
	}
	write(svg, x, y+34, "15px", p.values(claim))
	if !claim.HasInterval {
		write(svg, x, y+53, "14px", "no range")
		return
	}
	fmt.Fprintf(svg, `<path d="M%.1f %dH%.1f" stroke="#d94300" stroke-width="4" stroke-linecap="round"/><circle cx="%.1f" cy="%d" r="8" fill="#d94300" stroke="#ffffff" stroke-width="2"/>`,
		at(claim.Corrected.Low), y, at(claim.Corrected.High), at(claim.Corrected.Estimate), y)
	write(svg, x, y+53, "14px", "range "+p.extent(claim.Corrected))
}

func verdict(claim reviewanalysis.Claim) string {
	switch {
	case slices.Contains(claim.DisagreeingChecks, "too_few_tasks"):
		return "No verdict: too few tasks"
	case claim.Label == reviewanalysis.ChecksDisagree && !claim.HasInterval:
		return "No verdict"
	}
	return labelNames[claim.Label]
}

func (l Language) finished() string {
	if l.FinishedTasks == l.PlannedTasks {
		return fmt.Sprintf("%d tasks", l.FinishedTasks)
	}
	return fmt.Sprintf("%d of %d tasks", l.FinishedTasks, l.PlannedTasks)
}

func write(svg *strings.Builder, x, y int, font, text string) {
	weight, size, bold := strings.Cut(font, " ")
	if !bold {
		weight, size = "400", font
	}
	fmt.Fprintf(svg, `<text x="%d" y="%d" font-weight="%s" font-size="%s">%s</text>`, x, y, weight, size, html.EscapeString(text))
}

// onLogScale puts 1/100 at the left edge, 1 in the middle and 100 at the right.
func onLogScale(ratio float64) float64 { return 0.5 + math.Log10(ratio)/4 }

func times(i reviewanalysis.Interval) string {
	return twoDigits(i.Low) + "× to " + twoDigits(i.High) + "×"
}

// twoDigits keeps two significant digits, and more when two would turn a value into exactly 1, which means no difference.
func twoDigits(ratio float64) string {
	for digits := 2; ; digits++ {
		exponent := int(math.Floor(math.Log10(ratio)))
		text := strconv.FormatFloat(ratio, 'f', max(0, digits-1-exponent), 64)
		if value, _ := strconv.ParseFloat(text, 64); value != 1 || ratio == 1 || digits == 6 {
			return text
		}
	}
}

// points prints a difference in rates, which cannot be more than 100 points.
func points(value float64) string {
	rounded := math.Round(100 * min(1, max(-1, value)))
	switch {
	case rounded < 0:
		return fmt.Sprintf("−%.0f", -rounded)
	case rounded > 0:
		return fmt.Sprintf("+%.0f", rounded)
	}
	return "0"
}

func duration(milliseconds float64) string {
	if milliseconds < 90_000 {
		return fmt.Sprintf("%.1f s", milliseconds/1000)
	}
	return fmt.Sprintf("%.1f min", milliseconds/60_000)
}

func thousands(tokens float64) string {
	if tokens < 1000 {
		return fmt.Sprintf("%.0f", tokens)
	}
	return fmt.Sprintf("%.1fk", tokens/1000)
}
