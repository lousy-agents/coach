package doctor

// folderView is a real folder as a copy sees it at a path whose agent context is ctx and whose own name is the skip
// pair's parent pair, or "" for any other name.
type folderView struct {
	real, ctx, pair string
}

// folderSummary is what the search learns of a folderView: whether one of its entries makes a copy worth making by
// itself, and every folder a copy would enter, in copy order. Working it out once per view keeps a search that
// reaches a folder at many paths from reading its entries at each (review round 3, R3-H1).
type folderSummary struct {
	decides  bool
	children []childView
}

// childView is a folder a copy enters from a folderView, and whether it enters it through a link.
type childView struct {
	folderView
	link bool
}
