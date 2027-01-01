package noshow

// maxShorterPaths bounds the shorter paths that a run looks for at one import or mention.
const maxShorterPaths = 8

// pathEnds returns the places from longest down to 1 where endsAt says that a path may end within a text, the longest first.
// Of more than maxShorterPaths it leaves out all but the longest and the shortest.
func pathEnds(longest int, endsAt func(at int) bool) []int {
	ends := []int{}
	for at := longest; at > 0; at-- {
		if !endsAt(at) {
			continue
		}
		if len(ends) == maxShorterPaths {
			ends = ends[:maxShorterPaths-1]
		}
		ends = append(ends, at)
	}
	return ends
}
