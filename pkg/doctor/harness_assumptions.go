package doctor

import "slices"

// The assumptions that a harness-behavior-unverified notice can name, by their ids in assumptions.json.
const (
	// assumeSettingsAccepted: Claude Code drops a settings file whole for some mistakes in another key.
	assumeSettingsAccepted = "claude_settings_file_accepted"
	// assumeExcludesFolder: claudeMdExcludes is matched with the path from the root of the disk, which the run does not know.
	assumeExcludesFolder = "claude_excludes_repository_folder"
	// assumeRuleOrder: the file system lists the rules of a folder in an order the run does not know.
	assumeRuleOrder = "claude_rule_order"
)

// noticeUnverified says, among the import checks' notices, that at path the run goes by the assumption with id. The run is
// incomplete when changes: a wrong assumption would change a blocking finding, or the run cannot tell that it would not. fix
// says what to do about the latter, where something can be done.
func (w *walker) noticeUnverified(id, path string, changes bool, fix string) {
	at := slices.IndexFunc(w.spec.Assumptions, func(each HarnessAssumption) bool { return each.ID == id })
	assumption := w.spec.Assumptions[at]
	given := newNotice(NoticeHarnessBehaviorUnverified, path, NoticeDetail{
		Assumption: id, Harness: assumption.Harness, HarnessVersion: assumption.Version, Fix: fix,
	})
	given.Incomplete = changes
	w.imports.notices = append(w.imports.notices, given)
}
