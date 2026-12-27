package doctor

// copyItems copies a plan's items in copy order. Once every link of the plan is answered, a later copy
// goes through only the items it keeps, so a folder that many links reach costs its links once (consensus panel Q15).
func (w *walker) copyItems(dir walkDir, cut string, chain []string, plan *dirPlan) {
	answers := &plan.follows
	indexes := answers.kept
	if indexes == nil {
		indexes = allIndexes(len(plan.items))
	}
	notices := w.unnoticed(plan)
	for _, i := range indexes {
		if w.stopped {
			return
		}
		notices = w.noticesBefore(dir, plan, notices, plan.items[i].key)
		w.copyEntry(dir, cut, chain, planItem{plan: plan, index: i, entry: plan.items[i]})
	}
	if w.stopped {
		return
	}
	w.reportNotices(dir, plan, notices)
	w.copies.plansNoticed[plan] = !w.copies.ignoredNotices[plan] && (!plan.hasDead || w.deadIsFull())
	if answers.kept == nil {
		answers.settle(plan.items)
	}
}

func allIndexes(n int) []int {
	indexes := make([]int, n)
	for i := range indexes {
		indexes[i] = i
	}
	return indexes
}
