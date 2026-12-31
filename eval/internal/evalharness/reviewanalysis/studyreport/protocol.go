package studyreport

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewanalysis"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewanalysis/recordedblocks"
)

type protocol struct {
	Status      string                `json:"status"`
	ID          string                `json:"protocol_id"`
	Alpha       float64               `json:"alpha_two_sided"`
	Arms        []string              `json:"arms"`
	Experiments map[string]experiment `json:"experiments"`
	Claims      map[string]struct {
		Weights struct {
			Inside  float64 `json:"inside"`
			Outside float64 `json:"outside"`
		} `json:"weights"`
		MustAgree []string `json:"must_agree"`
	} `json:"claims"`
	Labels struct {
		FewestTasks int     `json:"fewest_tasks"`
		MostLeftOut float64 `json:"most_left_out"`
	} `json:"labels"`
	Sample struct {
		TasksPerLanguage int `json:"tasks_per_language"`
	} `json:"sample"`
	Pilot struct {
		TasksPerLanguage int `json:"tasks_per_language"`
	} `json:"pilot"`
	Seeds struct {
		TasksSHA256 map[string]map[string]string `json:"tasks_sha256"`
	} `json:"seeds"`
	Pins json.RawMessage `json:"pins"`
}

type experiment struct {
	Language   string `json:"language"`
	Treatment  string `json:"treatment"`
	Comparator string `json:"comparator"`
}

func (e experiment) pair() reviewanalysis.Pair {
	return reviewanalysis.Pair{Treatment: e.Treatment, Comparator: e.Comparator}
}

// frozen checks that the protocol is final, and that it states the rules this code follows. Without that, a reader of
// the protocol would be told one method and get the numbers of another.
func (p protocol) frozen() error {
	if p.Status != "frozen" {
		return errors.New("the protocol is not frozen")
	}
	if p.Alpha != reviewanalysis.Alpha {
		return fmt.Errorf("alpha_two_sided is %v, and this analysis uses %v", p.Alpha, reviewanalysis.Alpha)
	}
	if weights := p.Claims["gap_rate"].Weights; weights.Inside != reviewanalysis.InsideWeight || weights.Outside != 1-reviewanalysis.InsideWeight {
		return fmt.Errorf("the gap rate's weights are %v, and this analysis uses %v for inside", weights, reviewanalysis.InsideWeight)
	}
	if p.Labels.MostLeftOut != reviewanalysis.MostLeftOut {
		return fmt.Errorf("most_left_out is %v, and this analysis uses %v", p.Labels.MostLeftOut, reviewanalysis.MostLeftOut)
	}
	if p.Labels.FewestTasks != reviewanalysis.FewestTasks {
		return fmt.Errorf("fewest_tasks is %d, and this analysis uses %d", p.Labels.FewestTasks, reviewanalysis.FewestTasks)
	}
	for name, checks := range reviewanalysis.Checks {
		if !slices.Equal(slices.Sorted(slices.Values(p.Claims[name].MustAgree)), slices.Sorted(slices.Values(checks))) {
			return fmt.Errorf("must_agree of %s is %v, and this analysis checks %v", name, p.Claims[name].MustAgree, checks)
		}
	}
	for _, language := range p.languages() {
		if tasks := len(p.Seeds.TasksSHA256[language]); tasks != p.Sample.TasksPerLanguage {
			return fmt.Errorf("tasks_per_language is %d, and tasks_sha256 has %d for %s", p.Sample.TasksPerLanguage, tasks, language)
		}
	}
	return nil
}

func (p protocol) checkExperiments() error {
	for id, each := range p.Experiments {
		for _, arm := range []string{each.Treatment, each.Comparator} {
			if !slices.Contains(p.Arms, arm) {
				return fmt.Errorf("experiment %s needs the arm %s, which is not in arms", id, arm)
			}
		}
	}
	return nil
}

func (p protocol) languages() []string {
	languages := map[string]bool{}
	for _, each := range p.Experiments {
		languages[each.Language] = true
	}
	return slices.Sorted(maps.Keys(languages))
}

// pins reads what the protocol fixes, and refuses one with a value that was never filled in.
func (p protocol) pins() (recordedblocks.Pins, error) {
	var pins recordedblocks.Pins
	if err := json.Unmarshal(p.Pins, &pins); err != nil {
		return pins, fmt.Errorf("pins: %w", err)
	}
	values := []string{
		pins.Coach.Version, pins.Coach.Commit, pins.Coach.BinarySHA256, pins.HookScriptSHA256, pins.TypeScript,
		pins.CLIVersion, pins.Model, pins.Effort, pins.GeneratorVersion,
	}
	for _, language := range p.languages() {
		values = append(values, pins.Images[language])
	}
	if slices.Contains(values, "") || len(pins.Prompts) == 0 {
		return pins, errors.New("pins: the protocol leaves a version or hash open")
	}
	return pins, nil
}
