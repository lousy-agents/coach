package doctor

// LongestLinkRead is the most bytes that the scan of text, a paragraph's, for links reads before it counts them as work.
func LongestLinkRead(text string) int {
	longest := 0
	findMarkdownLinks([]byte(text), func(n int) bool {
		longest = max(longest, n)
		return true
	})
	return longest
}

// LongestTargetDecoding is the most bytes of target, a link's, that working out what it may name reads before it counts
// them as work, and how many it counts in all.
func LongestTargetDecoding(target string) (longest, counted int) {
	reference{target: target}.targets(func(n int) bool {
		longest, counted = max(longest, n), counted+n
		return true
	})
	return longest, counted
}
