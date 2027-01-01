package studyreport

import (
	"slices"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewanalysis"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewanalysis/recordedblocks"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
)

// Analysis is every number of the report. MatcherErrors is nil when they were not measured, and the gap rates are then
// not checked against them.
type Analysis struct {
	SchemaVersion string                                 `json:"schema_version"`
	Phase         string                                 `json:"phase"`
	Protocol      reviewrecords.Protocol                 `json:"protocol"`
	Posted        *recordedblocks.Posted                 `json:"posted"`
	RawPosted     *recordedblocks.Posted                 `json:"raw_posted"`
	Versions      reviewrecords.Versions                 `json:"versions"`
	Records       Records                                `json:"records"`
	LeftOut       []recordedblocks.LeftOut               `json:"left_out"`
	Unfinished    []string                               `json:"unfinished_tasks"`
	Flagged       []recordedblocks.Flagged               `json:"flagged"`
	Regraded      []string                               `json:"regraded"`
	MatcherErrors map[string]reviewanalysis.MatcherError `json:"matcher_errors"`
	Labels        *Labels                                `json:"labels"`
	// PilotBudget is nil when the runner's status was not given.
	PilotBudget *PilotBudget        `json:"pilot_budget,omitempty"`
	Languages   map[string]Language `json:"languages"`
}

// PilotBudget is how the pilot's agent processes, all arms together, used the budget, and whether that made it larger.
type PilotBudget struct {
	Processes int  `json:"processes"`
	AtStated  int  `json:"at_stated"`
	NearStop  int  `json:"near_stop"`
	Larger    bool `json:"larger"`
}

// Labels says how many findings two agents sorted by hand to measure the matcher's errors, and on how many they differ.
type Labels struct {
	Labelled  int `json:"labelled"`
	Disagreed int `json:"disagreed"`
}

type Records struct {
	Count       int      `json:"count"`
	SHA256      string   `json:"sha256"`
	RawSHA256   string   `json:"raw_sha256"`
	TriesSHA256 string   `json:"tries_sha256"`
	HeldBack    []string `json:"held_back"`
}

// Language holds one language's results. AddedToBlind compares the arms that end with a blind review with the blind
// review alone. Those comparisons are descriptive and carry no label.
type Language struct {
	PlannedTasks  int                                  `json:"planned_tasks"`
	FinishedTasks int                                  `json:"finished_tasks"`
	Experiments   map[string]reviewanalysis.Comparison `json:"experiments"`
	AddedToBlind  map[string]reviewanalysis.Comparison `json:"added_to_blind"`
	Arms          map[string][]reviewanalysis.Summary  `json:"arms"`
	Tasks         []Task                               `json:"tasks"`
}

// Task is one task's values, so that a reader can see how much they vary.
type Task struct {
	Task   string                   `json:"task"`
	Origin string                   `json:"origin"`
	Arms   []reviewanalysis.Summary `json:"arms"`
}

func analyse(blocks []reviewanalysis.Block, protocol protocol, phase string, errors map[string]reviewanalysis.MatcherError) map[string]Language {
	languages := map[string]Language{}
	for _, name := range protocol.languages() {
		language := analyseLanguage(ofLanguage(blocks, name), name, protocol, errors)
		language.PlannedTasks = protocol.planned(name, phase)
		languages[name] = language
	}
	return languages
}

func analyseLanguage(blocks []reviewanalysis.Block, name string, protocol protocol, errors map[string]reviewanalysis.MatcherError) Language {
	language := Language{
		FinishedTasks: len(blocks), Tasks: []Task{},
		Experiments: map[string]reviewanalysis.Comparison{}, AddedToBlind: map[string]reviewanalysis.Comparison{},
		Arms: map[string][]reviewanalysis.Summary{"all": summaries(blocks, protocol.Arms)},
	}
	if len(blocks) == 0 {
		return language
	}
	for _, origin := range []string{"synthetic", "real_commit"} {
		of := slices.DeleteFunc(slices.Clone(blocks), func(block reviewanalysis.Block) bool { return block.Origin != origin })
		language.Arms[origin] = summaries(of, protocol.Arms)
	}
	for id, experiment := range protocol.Experiments {
		if experiment.Language != name {
			continue
		}
		language.Experiments[id] = reviewanalysis.Compare(blocks, experiment.pair(), errors)
		both := experiment.Treatment + "_then_" + experiment.Comparator
		if slices.Contains(protocol.Arms, both) {
			language.AddedToBlind[both] = reviewanalysis.Describe(blocks, reviewanalysis.Pair{Treatment: both, Comparator: experiment.Comparator}, errors)
		}
	}
	for _, block := range blocks {
		language.Tasks = append(language.Tasks, Task{Task: block.Task, Origin: block.Origin, Arms: summaries([]reviewanalysis.Block{block}, protocol.Arms)})
	}
	return language
}

func summaries(blocks []reviewanalysis.Block, arms []string) []reviewanalysis.Summary {
	all := []reviewanalysis.Summary{}
	for _, arm := range arms {
		all = append(all, reviewanalysis.Summarize(blocks, arm))
	}
	return all
}

func ofLanguage(blocks []reviewanalysis.Block, language string) []reviewanalysis.Block {
	return slices.DeleteFunc(slices.Clone(blocks), func(block reviewanalysis.Block) bool { return block.Language != language })
}
