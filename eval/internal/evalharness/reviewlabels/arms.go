package reviewlabels

// arms names the arm whose review each step holds. The hook ran in the author's session. Steps with two reviews are
// not drawn from, because their findings are not those of one arm.
var arms = map[string]string{"author_with_hook": "coach_hook", "blind": "blind", "coach_tool": "coach_tool"}
