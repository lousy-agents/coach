package doctor

import "sort"

func withNotice(report Report, notice Notice) Report {
	report.Notices = append(report.Notices, notice)
	return withCompleteness(report)
}

// withCompleteness derives Complete and IncompleteCauses from the notices, so the two can never disagree. Causes
// are sorted by code, so their order never depends on the order notices were found in (DR-3).
func withCompleteness(report Report) Report {
	counts := map[NoticeCode]int{}
	for _, notice := range report.Notices {
		if notice.Incomplete {
			counts[notice.Code]++
		}
	}
	causes := make([]IncompleteCause, 0, len(counts))
	for code, count := range counts {
		causes = append(causes, IncompleteCause{Code: code, Count: count})
	}
	sort.Slice(causes, func(i, j int) bool { return causes[i].Code < causes[j].Code })
	report.IncompleteCauses = causes
	report.Complete = len(causes) == 0
	return report
}
