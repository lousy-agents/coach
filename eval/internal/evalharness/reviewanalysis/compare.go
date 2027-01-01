package reviewanalysis

import (
	"maps"
	"slices"
)

// Comparison holds the three primary claims of one experiment and the numbers that explain them. Only the three claims
// carry a label.
type Comparison struct {
	Pair                 Pair     `json:"pair"`
	Hypothesis           Label    `json:"hypothesis,omitempty"`
	Speed                Claim    `json:"speed"`
	Tokens               Claim    `json:"tokens"`
	GapRate              Claim    `json:"gap_rate"`
	TotalTokens          Claim    `json:"total_tokens"`
	CategoryGapRate      Claim    `json:"category_gap_rate"`
	CorrectedGapRate     Claim    `json:"corrected_gap_rate"`
	InsideGapRate        Claim    `json:"inside_gap_rate"`
	OutsideGapRate       Claim    `json:"outside_gap_rate"`
	BugWeightedGapRate   Claim    `json:"bug_weighted_gap_rate"`
	ProblemsLeft         Claim    `json:"problems_left"`
	BreakEvenInsideShare *float64 `json:"break_even_inside_share"`
	Found                Overlap  `json:"found"`
	// FoundByNeed splits Found by what it takes to find a problem. Problems without a label are not in it.
	FoundByNeed map[string]Overlap `json:"found_by_need,omitempty"`
}

// Checks names the must_agree checks of each claim, in the protocol's words.
var Checks = map[string][]string{
	"speed":    {checkTaskSource, checkMissing},
	"tokens":   {checkTotalTokens, checkTaskSource, checkMissing},
	"gap_rate": {checkCategory, checkMatcherError, checkBugWeights, checkProblemsLeft, checkTaskSource, checkMissing},
}

const (
	checkTotalTokens  = "added_total_tokens"
	checkCategory     = "place_and_category"
	checkMatcherError = "matcher_error"
	checkBugWeights   = "bug_weighted_gap_rate"
	checkProblemsLeft = "problems_left"
	checkTaskSource   = "task_source"
	checkMissing      = "missing_measurements"
	// These two say why there is nothing to check.
	tooFewTasks = "too_few_tasks"
	noInterval  = "no_interval"
)

// Describe works out the numbers of one pair of arms over the blocks of one language, without a verdict.
func Describe(blocks []Block, pair Pair, errors map[string]MatcherError) Comparison {
	comparison := Comparison{
		Pair:               pair,
		Speed:              ratio.claim(blocks, pair, milliseconds),
		Tokens:             ratio.claim(blocks, pair, uncachedTokens),
		TotalTokens:        ratio.claim(blocks, pair, totalTokens),
		GapRate:            difference.claim(blocks, pair, gapRate(byPlace)),
		CategoryGapRate:    difference.claim(blocks, pair, gapRate(byCategory)),
		InsideGapRate:      difference.claim(blocks, pair, group(true, missed(byPlace))),
		OutsideGapRate:     difference.claim(blocks, pair, group(false, missed(byPlace))),
		ProblemsLeft:       difference.claim(blocks, pair, equalWeights(atEnd)),
		BugWeightedGapRate: difference.claim(blocks, pair, bugWeightedGapRate(blocks, pair.Comparator)),
		CorrectedGapRate:   Claim{},
	}
	if measuredFor(errors, pair) {
		comparison.CorrectedGapRate = difference.claim(blocks, pair, gapRate(correctedFor(errors)))
	}
	comparison.Found, comparison.FoundByNeed = overlaps(blocks, pair)
	comparison.BreakEvenInsideShare = breakEven(comparison.InsideGapRate, comparison.OutsideGapRate)
	return comparison
}

// Compare is Describe with a label on each of the three claims. errors holds the matcher's measured error per arm.
// A check that could not be made counts as one that does not agree.
func Compare(blocks []Block, pair Pair, errors map[string]MatcherError) Comparison {
	comparison := Describe(blocks, pair, errors)
	speed, tokens, gaps := comparison.Speed, comparison.Tokens, comparison.GapRate
	left, weighted := comparison.ProblemsLeft, comparison.BugWeightedGapRate
	comparison.Speed = ratio.judge(speed, map[string]bool{
		checkTaskSource: ratio.sourcesAgree(blocks, pair, milliseconds),
	})
	comparison.Tokens = ratio.judge(tokens, map[string]bool{
		checkTotalTokens: ratio.side(comparison.TotalTokens) == ratio.side(tokens),
		checkTaskSource:  ratio.sourcesAgree(blocks, pair, uncachedTokens),
	})
	comparison.GapRate = difference.judge(gaps, map[string]bool{
		checkCategory:     difference.side(comparison.CategoryGapRate) == difference.side(gaps),
		checkMatcherError: difference.side(comparison.CorrectedGapRate) == difference.side(gaps),
		checkBugWeights:   weighted.Tasks > 0 && weighted.points() != -gaps.points(),
		checkProblemsLeft: left.Tasks > 0 && !left.tooManyLeftOut() && left.points() != -gaps.points(),
		checkTaskSource:   difference.sourcesAgree(blocks, pair, gapRate(byPlace)),
	})
	comparison.Hypothesis = hypothesis(comparison.Speed.Label, comparison.Tokens.Label, comparison.GapRate.Label)
	return comparison
}

func measuredFor(errors map[string]MatcherError, pair Pair) bool {
	_, treatment := errors[pair.Treatment]
	_, comparator := errors[pair.Comparator]
	return treatment && comparator
}

// judge gives the claim its label. A difference that was measured and is too close needs no check, because no check
// can make it a verdict.
func (s scale) judge(claim Claim, agrees map[string]bool) Claim {
	var disagreeing []string
	if claim.tooManyLeftOut() {
		disagreeing = append(disagreeing, checkMissing)
	}
	if claim.Tasks < FewestTasks {
		disagreeing = append(disagreeing, tooFewTasks)
	}
	if !claim.HasInterval {
		disagreeing = append(disagreeing, noInterval)
	}
	claim.Label = s.side(claim)
	if len(disagreeing) == 0 && claim.Label == TooClose {
		return claim
	}
	if claim.Label != TooClose {
		for _, name := range slices.Sorted(maps.Keys(agrees)) {
			if !agrees[name] {
				disagreeing = append(disagreeing, name)
			}
		}
	}
	if len(disagreeing) > 0 {
		claim.Label, claim.DisagreeingChecks = ChecksDisagree, disagreeing
	}
	return claim
}

func (s scale) sourcesAgree(blocks []Block, pair Pair, of metric) bool {
	var directions []int
	for _, origin := range []string{"synthetic", "real_commit"} {
		if claim := s.claim(ofOrigin(blocks, origin), pair, of); claim.Tasks > 0 {
			directions = append(directions, claim.points())
		}
	}
	return !slices.Contains(directions, -1) || !slices.Contains(directions, 1)
}

func ofOrigin(blocks []Block, origin string) []Block {
	return slices.DeleteFunc(slices.Clone(blocks), func(block Block) bool { return block.Origin != origin })
}

func hypothesis(claims ...Label) Label {
	switch {
	case slices.Contains(claims, Refuted):
		return Refuted
	case slices.Contains(claims, TooClose), slices.Contains(claims, ChecksDisagree):
		return Inconclusive
	}
	return Supported
}

// breakEven is the share of inside problems at which the two arms would miss equally many, or nil when one arm misses
// more of both kinds or one kind was not measured.
func breakEven(inside, outside Claim) *float64 {
	insideGap, outsideGap := inside.Treatment-inside.Comparator, outside.Treatment-outside.Comparator
	if insideGap*outsideGap >= 0 {
		return nil
	}
	share := outsideGap / (outsideGap - insideGap)
	return &share
}
