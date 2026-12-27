package doctor

import (
	"io/fs"

	"github.com/lousy-agents/coach/pkg/doctor/internal/overlay"
)

// validateInput refuses an Input the run cannot honor, because a report that took no paths for some would read as a
// clean result for work that never ran, and ignore settings that contradict each other leave no way to tell which the
// caller meant. It returns the custom rules with the ids it validated.
func validateInput(in Input) ([]customRule, error) {
	if in.FS == nil {
		return nil, errNilFS
	}
	rules, err := validateRules(in.Rules)
	switch {
	case err != nil:
		return nil, err
	case in.Paths != nil && len(in.Paths) == 0:
		return nil, errNoPaths
	case ignoreSettingsConflict(in.Ignore):
		return nil, errIgnoreSettings
	}
	for index, path := range in.Paths {
		if !fs.ValidPath(path) {
			return nil, errPath(index, path)
		}
	}
	if err := validateLimits(in.Limits); err != nil {
		return nil, err
	}
	return rules, nil
}

// makeOverlay makes the edits of an Overlay, which reads what is below it, and refuses one with an edit that has no place.
func (w *walker) makeOverlay() error {
	conflict := ""
	if w.fsCall(func() { conflict = overlay.Prepare(w.fsys, w.ctx.Done(), w.contextLive) }) && conflict != "" {
		return errOverlayConflict(conflict)
	}
	return nil
}
