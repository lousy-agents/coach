package noshow_test

import (
	"slices"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/noshow"
)

const (
	settingsAccepted  = "claude_settings_file_accepted"
	excludesPlace     = "claude_excludes_repository_folder"
	ruleOrder         = "claude_rule_order"
	sharedSettings    = ".claude/settings.json"
	unverifiedVersion = "2.1.358"
)

// unverified is the notice that the run goes by an assumption about Claude Code at path.
func unverified(assumption, path string, incomplete bool) noshow.Notice {
	return notice(noshow.NoticeHarnessBehaviorUnverified, path, incomplete, noshow.NoticeDetail{
		Assumption: assumption, Harness: "claude", HarnessVersion: unverifiedVersion,
	})
}

// unverifiedIn returns the notices of report that say so.
func unverifiedIn(report noshow.Report) []noshow.Notice {
	return slices.DeleteFunc(slices.Clone(report.Notices), func(given noshow.Notice) bool {
		return given.Code != noshow.NoticeHarnessBehaviorUnverified
	})
}

// settingsWithMore are settings with claudeMdExcludes and another key, for which Claude Code may refuse the file.
func settingsWithMore(patterns ...string) *fstest.MapFile {
	more := excludingSettings(patterns...)
	return file(`{"cleanupPeriodDays":30,` + string(more.Data[1:]))
}

// outsideMention is the notice of a command or skill at path that mentions a file in the home folder.
func outsideMention(path string, line, column int) noshow.Notice {
	return notice(noshow.NoticeImportOutsideRoot, path, true, noshow.NoticeDetail{Reason: noshow.ReasonHome, Line: line, Column: column})
}
