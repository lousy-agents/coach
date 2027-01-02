package reviewhost

import (
	"context"
	"fmt"
	"slices"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewsandbox"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

// Pins are the values that this runner really uses, in the protocol's own words. The protocol has to state the same.
type Pins struct {
	CoachVersion string                       `json:"coach.version"`
	CoachCommit  string                       `json:"coach.commit"`
	CoachBinary  map[string]string            `json:"coach.binary_sha256"`
	HookScript   string                       `json:"hook_script_sha256"`
	TypeScript   string                       `json:"typescript"`
	CLIVersion   string                       `json:"cli_version"`
	Images       map[string]string            `json:"images"`
	Prompts      map[string]string            `json:"prompts_sha256"`
	Tasks        map[string]map[string]string `json:"seeds.tasks_sha256"`
	// TasksWithoutRules matters only to a study that runs them.
	TasksWithoutRules map[string]map[string]string `json:"seeds.tasks_without_rules_sha256"`
	Keys              string                       `json:"seeds.keys_sha256"`
}

// CurrentPins hashes everything the runs depend on. It needs neither Docker nor a login.
func CurrentPins(ctx context.Context, recipe reviewsandbox.Recipe, prompts reviewrun.Prompts) (Pins, error) {
	made, err := recipe.Hash()
	if err != nil {
		return Pins{}, err
	}
	hashes, err := reviewtasks.HashSet(recipe.Tasks)
	if err != nil {
		return Pins{}, err
	}
	trees := map[string]map[string]string{"go": {}, "typescript": {}}
	bare := map[string]map[string]string{"go": {}, "typescript": {}}
	for _, task := range recipe.Tasks {
		if task.Phase != phaseConfirmatory {
			continue
		}
		with, err := reviewrun.StartTree(ctx, task)
		if err != nil {
			return Pins{}, fmt.Errorf("%s: %w", task.ID, err)
		}
		without, err := reviewrun.StartTree(ctx, task.WithoutRules())
		if err != nil {
			return Pins{}, fmt.Errorf("%s without its rules: %w", task.ID, err)
		}
		trees[task.Language][task.ID], bare[task.Language][task.ID] = with, without
	}
	return Pins{
		CoachVersion: reviewsandbox.CoachVersion, CoachCommit: reviewsandbox.CoachCommit, CoachBinary: reviewsandbox.CoachBinaries(),
		HookScript: made.HookSHA, TypeScript: reviewsandbox.TypeScriptVersion, CLIVersion: reviewsandbox.AgentVersion,
		Images: map[string]string{"go": made.Recipe, "typescript": made.Recipe}, Prompts: prompts.Hashes(), Tasks: trees, TasksWithoutRules: bare, Keys: hashes.Keys,
	}, nil
}

// mismatches lists the pins that the protocol states differently, or not at all.
func (p Pins) mismatches(protocol Protocol, permission Permission) []string {
	pins := protocol.Pins
	rows := []struct{ name, stated, used string }{
		{"pins.coach.version", pins.Coach.Version, p.CoachVersion},
		{"pins.coach.commit", pins.Coach.Commit, p.CoachCommit},
		{"pins.coach.binary_sha256", fmt.Sprint(pins.Coach.BinarySHA256), fmt.Sprint(p.CoachBinary)},
		{"pins.hook_script_sha256", pins.HookScriptSHA256, p.HookScript},
		{"pins.typescript", pins.TypeScript, p.TypeScript},
		{"pins.cli_version", pins.CLIVersion, p.CLIVersion},
		{"pins.images", fmt.Sprint(pins.Images), fmt.Sprint(p.Images)},
		{"pins.prompts_sha256", fmt.Sprint(pins.PromptsSHA256), fmt.Sprint(p.Prompts)},
		{"seeds.tasks_sha256", fmt.Sprint(protocol.Seeds.TasksSHA256), fmt.Sprint(p.Tasks)},
		{"seeds.keys_sha256", protocol.Seeds.KeysSHA256, p.Keys},
	}
	// Without a record the check of the permission has failed already, and there is nothing to compare.
	if permission.given() && !protocol.hasCells() {
		rows = append(rows, []struct{ name, stated, used string }{
			{"pins.model", pins.Model, permission.Model}, {"pins.effort", pins.Effort, permission.Effort},
		}...)
	}
	if protocol.hasCells() {
		rows = append(rows, struct{ name, stated, used string }{
			"seeds.tasks_without_rules_sha256", fmt.Sprint(protocol.Seeds.TasksWithoutRulesSHA256), fmt.Sprint(p.TasksWithoutRules),
		})
	}
	var wrong []string
	for _, row := range rows {
		if row.stated != row.used {
			wrong = append(wrong, row.name)
		}
	}
	for name, empty := range map[string]bool{
		"seeds.order": protocol.Seeds.Order == "", "pins.generator_version": pins.GeneratorVersion == "",
		"parallel_runs": protocol.ParallelRuns < 1, "clock": protocol.Clock.LastStart.IsZero() || protocol.Clock.StopOpenRuns.Before(protocol.Clock.LastStart), "publication.marker_string": protocol.Publication.MarkerString == "",
	} {
		if empty {
			wrong = append(wrong, name)
		}
	}
	// A frozen field that the draft lacks would be refused, so a missing one has to show now.
	fields := map[string]string{}
	flatten("", protocol.document, fields)
	for _, name := range []string{"pilot.records_sha256", "parallel_runs", "sample.tasks_per_language"} {
		if _, there := fields[name]; !there {
			wrong = append(wrong, name)
		}
	}
	slices.Sort(wrong)
	wrong = slices.Compact(wrong)
	return wrong
}

func versions(protocol Protocol, permission Permission, images reviewsandbox.Images, prompts reviewrun.Prompts) reviewrecords.Versions {
	return reviewrecords.Versions{
		Coach:            reviewrecords.CoachBuild{Version: reviewsandbox.CoachVersion, Commit: reviewsandbox.CoachCommit, BinarySHA256: images.CoachBinarySHA()},
		HookScriptSHA256: images.HookSHA, TypeScript: reviewsandbox.TypeScriptVersion, Isolation: "docker",
		Solver: reviewrecords.Solver{
			Name: reviewsandbox.AgentName, Version: reviewsandbox.AgentVersion, Model: permission.Model, Effort: permission.Effort,
		},
		ImageSHA256: images.Recipe, GeneratorVersion: protocol.Pins.GeneratorVersion, Prompts: prompts.Hashes(),
	}
}
