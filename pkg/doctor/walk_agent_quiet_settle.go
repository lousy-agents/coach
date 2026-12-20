package doctor

// settleLoud settles every view still on the stack as loud, the search's path and the groups waiting below it, since
// each reaches the view that was found loud; settling them now keeps the search linear.
func (q *quietSearch) settleLoud() {
	for _, view := range q.stack {
		q.w.copies.quietness[view] = loud
		q.open[view] = false
	}
	q.stack = q.stack[:0]
}

// settleQuiet settles every view of the group whose first view is view as quiet.
func (q *quietSearch) settleQuiet(view folderView) {
	for {
		top := q.stack[len(q.stack)-1]
		q.stack = q.stack[:len(q.stack)-1]
		q.open[top] = false
		q.w.copies.quietness[top] = quiet
		if top == view {
			return
		}
	}
}
