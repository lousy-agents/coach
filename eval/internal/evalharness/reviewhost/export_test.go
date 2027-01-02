package reviewhost

import (
	"context"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewsandbox"
)

// RealContainers gives a runner the blocks and labelling calls of the real command, on the images for its tasks, with a
// scripted stand-in for the model.
func (r *Runner) RealContainers(ctx context.Context, recipe reviewsandbox.Recipe, prompts reviewrun.Prompts, standIn reviewsandbox.StandIn) error {
	s := &study{home: r.Home, prompts: prompts, recipe: recipe, log: r.Say, standIn: &standIn}
	s.recipe.Tasks = r.Tasks
	if err := s.findOrBuild(ctx); err != nil {
		return err
	}
	r.Prompts, r.RunBlock, r.Label, r.Draw = prompts, s.runBlock, s.label, drawFindings
	r.Versions = versions(r.Draft, r.Permission, s.images, prompts)
	return nil
}

// Answers is the check for an outage.
var Answers = answers
