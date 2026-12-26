package doctor_test

import (
	"slices"

	"github.com/lousy-agents/coach/pkg/doctor"
)

const (
	settingsAccepted  = "claude_settings_file_accepted"
	excludesPlace     = "claude_excludes_repository_folder"
	ruleOrder         = "claude_rule_order"
	sharedSettings    = ".claude/settings.json"
	unverifiedVersion = "2.1.358"
)

// unverified is the notice that the run goes by an assumption about Claude Code at path.
func unverified(assumption, path string, incomplete bool) doctor.Notice {
	return notice(doctor.NoticeHarnessBehaviorUnverified, path, incomplete, doctor.NoticeDetail{
		Assumption: assumption, Harness: "claude", HarnessVersion: unverifiedVersion,
	})
}

// unverifiedIn returns the notices of report that say so.
func unverifiedIn(report doctor.Report) []doctor.Notice {
	return slices.DeleteFunc(slices.Clone(report.Notices), func(given doctor.Notice) bool {
		return given.Code != doctor.NoticeHarnessBehaviorUnverified
	})
}

// undecidedMention is the notice of a command or skill at path that mentions a file which is not there.
func undecidedMention(path string, line, column int) doctor.Notice {
	return notice(doctor.NoticeCheckFailed, path, true, doctor.NoticeDetail{
		Reason: doctor.ReasonImportBaseUndocumented, Line: line, Column: column,
	})
}
