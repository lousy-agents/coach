package studyreport

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewanalysis"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewanalysis/recordedblocks"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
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
		BugKinds  map[string]map[string]int `json:"bug_kinds"`
		MustAgree []string                  `json:"must_agree"`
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
		Order       any                          `json:"order"`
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
	if kinds := p.Claims["gap_rate"].BugKinds; !maps.EqualFunc(kinds, reviewanalysis.BugKinds, maps.Equal) {
		return fmt.Errorf("bug_kinds are %v, and this analysis uses %v", kinds, reviewanalysis.BugKinds)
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
	return p.checkTasks()
}

func (p protocol) planned(language, phase string) int {
	if phase == "pilot" {
		return p.Pilot.TasksPerLanguage
	}
	return len(p.Seeds.TasksSHA256[language])
}

// checkTasks allows a language to have fewer tasks than the other, because the pilot can show that fewer fit.
func (p protocol) checkTasks() error {
	most := 0
	for _, language := range p.languages() {
		tasks := len(p.Seeds.TasksSHA256[language])
		if tasks == 0 {
			return fmt.Errorf("tasks_sha256 has no tasks for %s", language)
		}
		most = max(most, tasks)
	}
	if most != p.Sample.TasksPerLanguage {
		return fmt.Errorf("tasks_per_language is %d, and the most in tasks_sha256 is %d", p.Sample.TasksPerLanguage, most)
	}
	if p.Seeds.Order == nil {
		return errors.New("seeds: the protocol has no order")
	}
	return nil
}

func (p protocol) checkExperiments() error {
	for id, each := range p.Experiments {
		if !strings.HasPrefix(each.Treatment, "coach_") || each.Comparator != "blind" {
			return fmt.Errorf("experiment %s has to compare a coach arm with blind, in that order", id)
		}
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

// checkNeeds refuses labels other than those that the protocol names. They were made before the runs they sort.
func (p protocol) checkNeeds(path string) error {
	var pins struct {
		Needs string `json:"finding_needs_sha256"`
	}
	if path == "" || json.Unmarshal(p.Pins, &pins) != nil || pins.Needs == "" {
		return nil
	}
	data, err := os.ReadFile(path)
	if err == nil && reviewrecords.SHA256(data) != pins.Needs {
		err = fmt.Errorf("--needs: %s is not the file of the protocol's finding_needs_sha256", path)
	}
	return err
}

// pins reads what the protocol fixes, and refuses one with a value that was never filled in.
func (p protocol) pins() (recordedblocks.Pins, error) {
	var pins recordedblocks.Pins
	if err := json.Unmarshal(p.Pins, &pins); err != nil {
		return pins, fmt.Errorf("pins: %w", err)
	}
	values := []string{
		pins.Coach.Version, pins.Coach.Commit, pins.Coach.BinarySHA256["amd64"], pins.Coach.BinarySHA256["arm64"], pins.HookScriptSHA256, pins.TypeScript,
		pins.CLIVersion, pins.Model, pins.Effort, pins.GeneratorVersion,
	}
	for _, language := range p.languages() {
		values = append(values, pins.Images[language])
	}
	if slices.Contains(values, "") || len(pins.Prompts) == 0 || len(pins.Detectors) == 0 {
		return pins, errors.New("pins: the protocol leaves a version or hash open")
	}
	return pins, nil
}
