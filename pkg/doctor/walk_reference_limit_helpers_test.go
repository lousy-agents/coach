package doctor_test

import "github.com/lousy-agents/coach/pkg/doctor"

// entryLimit counts one more entry against max_entries, or stops the run with a notice at cut when they are used up.
func (r *referenceRun) entryLimit(cut string) bool {
	if r.entries >= r.limits.MaxEntries {
		r.notice(doctor.NoticeLimitReached, cut, doctor.NoticeDetail{Limit: "max_entries"})
		r.stopped = true
		return true
	}
	r.entries++
	return false
}

// copyLimit counts one more folder, followed link or file a copy reaches, against max_link_copies and max_entries.
func (r *referenceRun) copyLimit(cut string) bool {
	if r.copies >= r.limits.MaxLinkCopies {
		r.notice(doctor.NoticeLimitReached, cut, doctor.NoticeDetail{Limit: "max_link_copies"})
		r.stopped = true
		return true
	}
	if r.entryLimit(cut) {
		return true
	}
	r.copies++
	return false
}

// countListing counts, once and all together, the entries of a folder the walk did not list, when a copy or a search
// first examines it, or stops the run with a notice at cut when they do not fit.
func (r *referenceRun) countListing(real, cut string) bool {
	if r.walked[real] || r.counted[real] {
		return true
	}
	r.counted[real] = true
	if n := len(r.tree.names(real)); r.entries+n <= r.limits.MaxEntries {
		r.entries += n
		return true
	}
	r.entries = r.limits.MaxEntries
	return !r.entryLimit(cut)
}

// firstNotice reports whether key has no notice yet among the copies, and marks it.
func (r *referenceRun) firstNotice(key string) bool {
	if r.noticed[key] {
		return false
	}
	r.noticed[key] = true
	return true
}
