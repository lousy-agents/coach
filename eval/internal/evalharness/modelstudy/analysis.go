package modelstudy

import (
	"errors"
	"math"
	"slices"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewanalysis"
)

const (
	sameLevel  = "same_level"
	worse      = "worse"
	cannotTell = "cannot_tell"
)

// Analysis has the answers and, without a verdict, everything that the plan reports beside them.
type Analysis struct {
	PlanSHA256 string              `json:"plan_sha256"`
	Questions  map[string]Question `json:"questions"`
	// States are means over tasks by cell and state, and ByLanguage the same for one language.
	States     map[string]map[string]Means            `json:"states"`
	ByLanguage map[string]map[string]map[string]Means `json:"by_language"`
	// SessionsLeftOut names each planned session that is in none of the numbers, and says why.
	SessionsLeftOut []LeftOut `json:"sessions_left_out"`
	// PartlyMeasured names each session that lacks a measurement in one of its states.
	PartlyMeasured []LeftOut             `json:"partly_measured"`
	Hook           map[string]HookEffect `json:"hook"`
}

// Question compares the cheaper model at the end with the stronger one before its hook. For complexity the interval is a ratio.
type Question struct {
	Interval reviewanalysis.Interval `json:"interval"`
	Margin   float64                 `json:"margin"`
	Answer   string                  `json:"answer"`
	Tasks    int                     `json:"tasks"`
	LeftOut  []string                `json:"left_out"`
}

// Analyse judges the sessions of the main runs by the plan.
func Analyse(plan Plan, sessions []Session) (Analysis, error) {
	if err := plan.decided(); err != nil {
		return Analysis{}, err
	}
	cheaper, stronger := plan.Main.Cells[0], plan.Main.Cells[1]
	made := Analysis{PlanSHA256: plan.sha256, Questions: map[string]Question{}, States: map[string]map[string]Means{}, ByLanguage: map[string]map[string]map[string]Means{}, Hook: map[string]HookEffect{}, PartlyMeasured: partlyMeasured(sessions)}
	for _, name := range []string{problemsLeft, complexity} {
		if plan.Main.Questions[name] != asked {
			continue
		}
		question, err := plan.answer(name, of(sessions, cheaper), of(sessions, stronger))
		if err != nil {
			return made, err
		}
		made.Questions[name] = question
	}
	for _, cell := range plan.Main.Cells {
		made.Hook[cell] = plan.hookEffect(cell, of(sessions, cell))
		made.States[cell] = plan.means(cell, of(sessions, cell))
	}
	for _, language := range []string{"go", "typescript"} {
		made.ByLanguage[language] = map[string]map[string]Means{}
		for _, cell := range plan.Main.Cells {
			made.ByLanguage[language][cell] = plan.means(cell, slices.DeleteFunc(of(sessions, cell), func(s Session) bool { return s.Language != language }))
		}
	}
	return made, nil
}

func partlyMeasured(sessions []Session) []LeftOut {
	found := []LeftOut{}
	for _, session := range sessions {
		name := blockName(session.Task, session.Cell, session.Repeat)
		for _, reason := range session.Before.Unmeasured {
			found = append(found, LeftOut{Session: name, Reason: "before: " + reason})
		}
		for _, reason := range session.End.Unmeasured {
			found = append(found, LeftOut{Session: name, Reason: "end: " + reason})
		}
	}
	return found
}

func of(sessions []Session, cell string) []Session {
	return slices.DeleteFunc(slices.Clone(sessions), func(s Session) bool { return s.Cell != cell })
}

// scale says how a question is measured in one state, and how two models' means for a task are compared.
type scale struct {
	value   func(State) *float64
	differ  func(cheaper, stronger float64) float64
	back    func(float64) float64
	margin  float64
	least   float64
	defined func(float64) bool
}

func (p Plan) scale(question string) scale {
	if question == complexity {
		return scale{
			value: State.cognitive, differ: func(a, b float64) float64 { return math.Log(a / b) }, back: math.Exp,
			margin: p.Judging.ComplexityMargin, defined: func(mean float64) bool { return mean > 0 },
		}
	}
	counts := p.counts(p.Main.Cells[0])
	return scale{
		value: func(s State) *float64 { return s.left(counts) }, differ: func(a, b float64) float64 { return a - b }, back: func(x float64) float64 { return x },
		margin: p.Judging.ProblemsMargin, defined: func(float64) bool { return true },
		// The spread is at least that of one task in which one of four problems was left in one repeat.
		least: 0.25 / float64(p.Main.Repeats),
	}
}

func (p Plan) answer(name string, cheaper, stronger []Session) (Question, error) {
	by := p.scale(name)
	with := taskMeans(cheaper, func(s Session) *float64 { return by.value(s.End) }, p.Judging.FewestRepeats)
	alone := taskMeans(stronger, func(s Session) *float64 { return by.value(s.Before) }, p.Judging.FewestRepeats)
	question := Question{Margin: by.margin, LeftOut: []string{}}
	var differences []float64
	for _, task := range tasksOf(cheaper, stronger) {
		a, known := with[task]
		b, alsoKnown := alone[task]
		if !known || !alsoKnown || !by.defined(a) || !by.defined(b) {
			question.LeftOut = append(question.LeftOut, task)
			continue
		}
		differences = append(differences, by.differ(a, b))
	}
	if len(differences) < 2 {
		return question, errors.New(name + ": fewer than two tasks can be compared")
	}
	interval := reviewanalysis.MeanInterval(differences, p.Judging.Level, by.least)
	question.Tasks = len(differences)
	question.Interval = reviewanalysis.Interval{Estimate: by.back(interval.Estimate), Low: by.back(interval.Low), High: by.back(interval.High)}
	switch {
	case question.Interval.High < by.margin:
		question.Answer = sameLevel
	case question.Interval.Low > by.margin:
		question.Answer = worse
	default:
		question.Answer = cannotTell
	}
	return question, nil
}
