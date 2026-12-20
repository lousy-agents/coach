package doctor_test

import (
	"cmp"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/pkg/doctor"
)

func (r *referenceRun) result() referenceResult {
	result := referenceResult{files: []string{}, agent: []string{}}
	for p := range r.files {
		result.files = append(result.files, p)
		if doctor.IsAgentFile(p) {
			result.agent = append(result.agent, p)
		}
	}
	slices.Sort(result.files)
	slices.Sort(result.agent)
	result.notices = noticeLines(r.notices)
	return result
}

// noticeLines writes notices as sorted lines, leaving out check-failed, which every agent file gets.
func noticeLines(notices []doctor.Notice) []string {
	lines := []string{}
	for _, n := range notices {
		if n.Code != doctor.NoticeCheckFailed {
			lines = append(lines, strings.Join([]string{string(n.Code), n.Path, string(n.Detail.Reason), n.Detail.Limit}, " "))
		}
	}
	slices.SortFunc(lines, cmp.Compare)
	return lines
}
