package codesignalcli

import (
	"fmt"

	"github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"
	"github.com/lousy-agents/coach/pkg/codesignal"
)

// computeChangedRanges reads the changed line ranges of one file. Its error is a git that did not answer in
// time (see readFailure); a diff that cannot be read or parsed is a diagnostic.
func computeChangedRanges(run gitrepo.Runner, dir, mergeBaseSHA, path string) ([]codesignal.LineRange, *codesignal.Diagnostic, error) {
	// A patch is where git runs the programs a repository or the environment names for one: an external
	// diff program (--no-ext-diff) and a textconv driver that .gitattributes selects (--no-textconv). The
	// hunk headers this reads do not need either, and a read-only scan must not execute them. --no-color
	// is on the command because a configured color.diff=always would put escape codes in front of the hunk
	// headers and the parse would find no ranges; it is not a leading -c option, which would hide the
	// subcommand from the budget that holds the read. --text is there because git calls a file with a NUL
	// binary and prints no hunks, and only a file the analyzer has accepted as source reaches this diff.
	output, err := run(dir, "diff", "--no-color", "--unified=0", "--text", "--no-ext-diff", "--no-textconv", mergeBaseSHA, "HEAD", "--", path)
	if stalled := gitrepo.TimedOut(err); stalled != nil {
		return nil, nil, stalled
	}
	if err != nil {
		return nil, &codesignal.Diagnostic{
			Path:    path,
			Kind:    "diff_analysis_failed",
			Message: fmt.Sprintf("computing changed ranges for %q: %s", path, err),
		}, nil
	}

	ranges, err := parseChangedRanges(output)
	if err != nil {
		return nil, &codesignal.Diagnostic{
			Path:    path,
			Kind:    "diff_analysis_failed",
			Message: fmt.Sprintf("parsing diff for %q: %s", path, err),
		}, nil
	}
	return ranges, nil, nil
}
