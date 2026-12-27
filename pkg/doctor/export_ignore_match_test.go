package doctor

import (
	"math"
	"strings"
)

// IgnoreLineMatch is how one line of a .gitignore, as its file's only one, matches path below its folder. MayMatch is the
// cheap look that comes before a wildcard match, and Matches what the match says without it.
type IgnoreLineMatch struct{ IsWild, MayMatch, Matches bool }

// MatchIgnoreLine matches line against path both ways, so that a spec can check that the look never refuses what matches.
func MatchIgnoreLine(line, path string) IgnoreLineMatch {
	rules := parseIgnoreFile(".gitignore", []byte(line), nil)
	if len(rules.patterns) == 0 {
		return IgnoreLineMatch{}
	}
	p := &rules.patterns[0]
	text := path
	if p.noDir {
		text = path[strings.LastIndexByte(path, '/')+1:]
	}
	pattern := strings.TrimPrefix(rules.text(p), "/")
	run := &wildRun{
		tokens: rules.tokens[p.first : p.first+p.count], sets: rules.sets, pattern: pattern,
		text: text, pathname: !p.noDir, matching: &ignoreMatching{},
	}
	if p.remember {
		run.memo = run.matching.newMemo(len(run.tokens), len(text))
	}
	return IgnoreLineMatch{IsWild: p.prefix != p.size && !p.endsWith, MayMatch: rules.mayMatch(p, pattern, text, &ignoreMatching{}), Matches: run.match(0, 0) == wildMatched}
}

// MatchesAfterMemoWraps matches line against first and then, once the matches of the run have used up the numbers that mark
// their results, against second.
func MatchesAfterMemoWraps(line, first, second string) (firstMatches, secondMatches bool) {
	rules, matching := parseIgnoreFile(".gitignore", []byte(line), nil), &ignoreMatching{}
	matches := func(path string) bool { return rules.wildMatches(&rules.patterns[0], path, true, matching) }
	firstMatches = matches(first)
	matching.match = math.MaxUint32 / 4
	return firstMatches, matches(second)
}

// MatchCountingSteps matches line against path, keeping the results of the match in the cells that all matches share, or in
// a map, as a match too large for them does, and returns how many steps it took. FitsCells is whether it fits the cells.
func MatchCountingSteps(line, path string, inMap bool) (matches, fitsCells bool, steps int) {
	rules := parseIgnoreFile(".gitignore", []byte(line), nil)
	matching := &ignoreMatching{spend: func(_ *ignoreSource, n int) bool { steps += n; return true }}
	p := &rules.patterns[0]
	run := &wildRun{
		tokens: rules.tokens[p.first : p.first+p.count], sets: rules.sets, pattern: strings.TrimPrefix(rules.text(p), "/"),
		text: path, pathname: true, matching: matching, memo: matching.newMemo(int(p.count), len(path)),
	}
	fitsCells = run.memo.large == nil
	if inMap {
		run.memo = wildMemo{large: map[[2]int]int{}}
	}
	matches = run.match(0, 0) == wildMatched
	matching.settle()
	return matches, fitsCells, steps
}
