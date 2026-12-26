package doctor

import (
	"errors"

	"github.com/lousy-agents/coach/pkg/doctor/internal/claudefront"
	"github.com/lousy-agents/coach/pkg/doctor/internal/yamlblock"
)

// claudeProblem says what keeps Claude Code from reading any key of a block, and is empty for an error that does not say so
// for sure.
func claudeProblem(err error) (keyStatus, NoticeReason) {
	switch {
	case errors.Is(err, yamlblock.ErrSyntax):
		return keyUnparsed, ReasonInvalidYAML
	case errors.Is(err, claudefront.ErrTooLong):
		return keyTooLong, ReasonTooLong
	case errors.Is(err, yamlblock.ErrNotMapping):
		return keyNotInMapping, ReasonNotAMapping
	}
	return "", ""
}

// unreadKeys says what follows from a block that gives none of the keys names. For a rule that writes paths it is a problem
// of the rule. A key that only doctor reads leaves the run incomplete, and so does anything doctor cannot decide.
func unreadKeys(keys keyFinder, names []string, isRule bool, err error) keyReading {
	references := names
	if isRule {
		references = names[1:]
	}
	read := keyReading{referencesAt: keys.positionOfFirst(references)}
	status, reason := claudeProblem(err)
	if status == "" {
		read.undecided, read.at = undecidedReason(err), keys.positionOfFirst(names)
		return read
	}
	read.undecided, read.at = reason, read.referencesAt
	if isRule {
		read.problem = keys.writtenProblem(rulePathsKey, status)
	}
	return read
}

func undecidedReason(err error) NoticeReason {
	switch {
	case errors.Is(err, claudefront.ErrTooManyAliases):
		return ReasonTooManyAliases
	case errors.Is(err, yamlblock.ErrTooDeep):
		return ReasonTooDeep
	case errors.Is(err, yamlblock.ErrLeadingComma):
		return ReasonLeadingComma
	case errors.Is(err, yamlblock.ErrUnsupported):
		return ReasonUnsupportedYAML
	}
	return ""
}
