package doctor

import (
	"context"
	"errors"
)

// ErrInvalidInput is returned, with no report, for an Input that cannot be run.
var ErrInvalidInput = errors.New(invalidInputText)

// Run checks the tree in in.FS.
//
// It returns an error only for an Input it cannot run (wrapping ErrInvalidInput, with a zero Report; an FS that
// panics during the walk is one) and for cancellation: when ctx ends during the run, Run returns the report built so
// far, with Complete false and a cancelled notice, together with ctx.Err(). An ErrInvalidInput error's text is one
// of a fixed set of reasons, such as "FS panicked", which name a custom rule only by its index in Input.Rules, and
// never holds a panic value or an FS error, nor any path but one that the caller gave, in Input.Paths or to Overlay.
// Always give ctx a deadline: Run uses no clock of its own, and without one a run ends only when it is done or at one of
// Input.Limits, which count work and not time.
// Everything about the tree itself, including what could not be read, is in the report. Run notices cancellation between
// calls to the FS, so an FS call that blocks keeps Run waiting until it returns. Input is validated before the context is checked, and the context before the root is listed, so a
// cancelled run over an FS that cannot list its root returns a cancelled report, not an invalid-input error.
//
// Run walks the tree as docs/doctor/spec.md ("Walk" and "Git-ignore") describes, leaving out what the ignore rules
// in in.Ignore ignore, follows the Claude @imports of the files Claude Code loads by itself ("Imports"), reads each agent
// file it admits, and each ignored one that an agent loads by name, under the text and frontmatter rules ("Text" and
// "Frontmatter"), checks the links in each instruction file ("References"), and reports what the built-in rules find
// ("Findings"), then runs the custom rules in in.Rules ("Custom rules"). Run refuses, with ErrInvalidInput, custom rules
// it cannot run (see Rule), Paths it cannot honor (see Input), an Overlay with an edit that cannot be made, and ignore
// settings that contradict each other.
//
// Run panics only if the library's own embedded spec data is invalid, a defect its tests prevent; never because of
// Input or the tree. A custom rule that panics in ID ends the run with ErrInvalidInput, naming the rule by its index
// in Input.Rules; one that panics in Check gets a check-failed notice instead (see Rule).
func Run(ctx context.Context, in Input) (Report, error) {
	var a analyzer
	return a.run(ctx, in)
}
