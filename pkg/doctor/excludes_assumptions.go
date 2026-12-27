package doctor

import "slices"

const (
	// maxExcludeReadings is how many different readings of claudeMdExcludes the run works out before it says that it cannot
	// tell, and maxQuestionRounds how often it starts again because one of them asked about a file that none had.
	maxExcludeReadings = 16
	maxQuestionRounds  = 4
)

// checkExcludesAssumptions works out what would change if what the run takes for granted about claudeMdExcludes were
// wrong, where the repository has a file that it decides about, and says so (consensus panel round 25, Q2; the
// maintainer, 2026-12-26). main is the reading the report is made from.
func (w *walker) checkExcludesAssumptions(main importReading) {
	if main.excludesAny() && !w.settingsSure {
		if other := w.readWith(claudeExcludes{}); w.err == nil {
			w.noticeUnverified(assumeSettingsAccepted, claudeSettingsPath, other.changes(main), other.fix())
		}
	}
	if len(w.excludes.patterns) > 0 && w.err == nil {
		w.checkFolderAssumption(main)
	}
}

// checkFolderAssumption works out the reading in each folder the repository may lie in, as far as they differ. It starts
// again when one of them asks about a file that it did not compare the folders by.
func (w *walker) checkFolderAssumption(main importReading) {
	asked := main.newQuestions(nil)
	for range maxQuestionRounds {
		readings, known := w.excludes.inEachFolder(asked, w.tick)
		if w.err != nil || known && len(readings) == 1 {
			return
		}
		questions, changes := w.compareReadings(readings[1:], asked, main)
		if w.err != nil {
			return
		}
		if !known || changes || len(questions) == 0 {
			w.noticeUnverified(assumeExcludesFolder, claudeSettingsPath, !known || changes, "")
			return
		}
		asked = append(asked, questions...)
	}
	w.noticeUnverified(assumeExcludesFolder, claudeSettingsPath, true, "")
}

// compareReadings returns the paths that readings ask about and asked does not hold, and whether one of them would change
// what main blocks on, at which it stops.
func (w *walker) compareReadings(readings []claudeExcludes, asked []string, main importReading) (questions []string, changes bool) {
	for _, excludes := range readings {
		reading := w.readWith(excludes)
		if w.err != nil || reading.changes(main) {
			return nil, true
		}
		questions = append(questions, reading.newQuestions(slices.Concat(asked, questions))...)
	}
	return questions, false
}
