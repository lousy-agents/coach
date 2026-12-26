package doctor_test

import (
	"strings"

	"github.com/lousy-agents/coach/pkg/doctor"
)

func (r *referenceRun) walkLink(dir, p string, depth int) {
	target := r.tree.target(p)
	switch {
	case target.real == "":
		r.unreachable(p, target)
	case !target.isDir:
		r.files[p] = true
	case target.real == "." || target.real == dir || strings.HasPrefix(dir+"/", target.real+"/"):
		r.cycle(p, p)
	case r.tooDeep(depth, p):
	default:
		r.dirLinks = append(r.dirLinks, referenceLink{path: p, depth: depth + 1, target: target.real})
	}
}

// unreachable reports a link that leads outside the tree or nowhere, as the walk met at its own path would.
func (r *referenceRun) unreachable(at string, target referenceTarget) {
	switch {
	case target.outside != "":
		loads := doctor.MayHoldAgentFiles(at, false)
		r.notice(doctor.NoticeSymlinkOutsideRoot, at, doctor.NoticeDetail{
			Reason: target.outside, HarnessLoads: loads, NeedsApproval: loads && strings.Contains(at+"/", ".claude/rules/"),
		})
	case target.dangling() && !doctor.MayHoldAgentFiles(at, false):
		r.notice(doctor.NoticeSymlinkDangling, at, doctor.NoticeDetail{Reason: target.unresolved})
	default:
		r.notice(doctor.NoticeSymlinkUnresolved, at, doctor.NoticeDetail{Reason: target.unresolved})
	}
}

func (r *referenceRun) tooDeep(depth int, at string) bool {
	if depth < r.limits.MaxDepth {
		return false
	}
	r.notice(doctor.NoticeLimitReached, at, doctor.NoticeDetail{Limit: "max_depth"})
	return true
}

// cycle keeps, for the link at real, the first of its paths in byte order.
func (r *referenceRun) cycle(real, at string) {
	if first, found := r.cycles[real]; !found || at < first {
		r.cycles[real] = at
	}
}
