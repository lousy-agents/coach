package studyreport

import (
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
)

type className struct{ id, name string }

// classNames are in the order of the chart's rows. Those coach has rules for come first.
var classNames = []className{
	{"forbidden_import", "Import that breaks a layer rule"}, {"skipped_layer", "Handler that skips a layer"},
	{"cognitive_complexity", "Function that is too complex"}, {"parameter_mutation", "Function that changes its input"},
	{"check_then_act", "File checked, then used"}, {"wrong_boundary_condition_or_argument", "Wrong limit, condition or argument"},
	{"dropped_error", "Dropped error"}, {"missing_validation_or_permission", "Missing validation or permission check"},
	{"shared_state_or_missing_await", "Unsafe shared state or missing await"}, {"unreleased_resource", "Resource never released"},
}

const (
	scanRow  = 38
	scanTop  = 196
	scanSide = 575
)

func runScanChart(path string, stdout, stderr io.Writer) int {
	scan, err := readScan(path)
	if err != nil {
		fmt.Fprintf(stderr, "coach-eval review-chart: %v\n", err)
		return inputInvalid
	}
	fmt.Fprint(stdout, scan.chart())
	return 0
}

// chart draws one square for each planted problem, filled when coach found it.
func (s scanResult) chart() string {
	var body strings.Builder
	rows := 0
	for i, name := range slices.Sorted(maps.Keys(s.Languages)) {
		rows = max(rows, panelOf(&body, 40+i*scanSide, name, s.Languages[name].Tasks))
	}
	height := scanTop + rows*scanRow + 156
	if note := s.coincidences(); note != "" {
		write(&body, 40, height-84, "15px", note)
		height += 26
	}
	var svg strings.Builder
	fmt.Fprintf(&svg, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="%d" height="%d" font-family="Geist, Helvetica, Arial, sans-serif" fill="#121315"><rect width="100%%" height="100%%" fill="#ffffff"/>`, chartWidth, height, chartWidth, height)
	write(&svg, 40, 58, "600 34px", "What Coach finds by itself")
	write(&svg, 40, 92, "19px", "Preliminary results. One square is one planted problem:")
	square(&svg, 520, 77, true)
	write(&svg, 546, 92, "19px", "found")
	square(&svg, 618, 77, false)
	write(&svg, 644, 92, "19px", "missed")
	svg.WriteString(body.String())
	write(&svg, 40, height-58, "15px", fmt.Sprintf("Coach %s, a rule-based checker without an AI model. It was not compared with an AI review or another tool.", s.Coach.Version))
	write(&svg, 40, height-84, "15px", "Half of the problems are of kinds that Coach has rules for, far more than among real bug fixes. That favors Coach.")
	write(&svg, 40, height-32, "15px", "Coach’s maker ran the study, and most of these small programs were written for it. The counts hold for these programs and are no estimate for other code.")
	svg.WriteString("</svg>\n")
	return svg.String()
}

// coincidences says how many squares are filled although coach did not report the planted kind of problem.
func (s scanResult) coincidences() string {
	count := 0
	for _, language := range s.Languages {
		for _, task := range language.Tasks {
			for _, problem := range task.Problems {
				if problem.Reported && problem.SameKind != nil && !*problem.SameKind {
					count++
				}
			}
		}
	}
	switch count {
	case 0:
		return ""
	case 1:
		return "1 problem counts as found only because Coach reported something else at the same place."
	}
	return fmt.Sprintf("%d problems count as found only because Coach reported something else at the same place.", count)
}

func panelOf(svg *strings.Builder, x int, language string, tasks []scannedTask) int {
	planted, flags, excused := 0, 0, 0
	for _, task := range tasks {
		flags += len(task.Clean.Flags)
		excused += len(task.Clean.Excused)
		planted += len(task.Problems)
	}
	write(svg, x, 146, "600 22px", fmt.Sprintf("%s: %s, %s", languageNames[language], plural(len(tasks), "task"), plural(planted, "planted problem")))
	rows := groupOf(svg, x, 0, "Coach has a rule", kinds(tasks, true))
	rows = groupOf(svg, x, rows, "Coach has no rule", kinds(tasks, false))
	write(svg, x, scanTop+rows*scanRow+6, "17px", plural(flags, "finding")+" on correct code")
	if excused > 0 {
		write(svg, x, scanTop+rows*scanRow+28, "15px", fmt.Sprintf("and %d more where another tool also reports something", excused))
	}
	return rows
}

func groupOf(svg *strings.Builder, x, row int, title string, group []kindOfProblem) int {
	total, of := 0, 0
	for i, kind := range group {
		y := scanTop + (row+1+i)*scanRow
		write(svg, x, y, "16px", kind.name)
		for j, problem := range kind.problems {
			square(svg, x+300+j*24, y-14, problem.Reported)
		}
		total, of = total+found(kind.problems), of+len(kind.problems)
	}
	write(svg, x, scanTop+row*scanRow, "600 17px", title)
	write(svg, x+300, scanTop+row*scanRow, "600 17px", fmt.Sprintf("%d of %d", total, of))
	return row + 1 + len(group)
}

func square(svg *strings.Builder, x, y int, found bool) {
	if found {
		fmt.Fprintf(svg, `<rect class="found" x="%d" y="%d" width="18" height="18" rx="3" fill="#d94300"/>`, x, y)
		return
	}
	fmt.Fprintf(svg, `<rect class="missed" x="%d" y="%d" width="16" height="16" rx="3" fill="none" stroke="#85898f" stroke-width="2"/>`, x+1, y+1)
}

func plural(count int, thing string) string {
	if count == 1 {
		return "1 " + thing
	}
	return fmt.Sprintf("%d %ss", count, thing)
}
