package reviewanalysis

import "slices"

// Comparison holds the three primary claims of one experiment and the numbers that explain them. The inside and
// outside gap rates carry no label.
type Comparison struct {
	Pair                 Pair     `json:"pair"`
	Hypothesis           Label    `json:"hypothesis"`
	Speed                Claim    `json:"speed"`
	Tokens               Claim    `json:"tokens"`
	GapRate              Claim    `json:"gap_rate"`
	InsideGapRate        Claim    `json:"inside_gap_rate"`
	OutsideGapRate       Claim    `json:"outside_gap_rate"`
	ProblemsLeft         Claim    `json:"problems_left"`
	BreakEvenInsideShare *float64 `json:"break_even_inside_share"`
}

// Compare works out the claims of one pair of arms over the blocks of one language. errors holds the matcher's
// measured error per arm; without one the gap rates are not corrected for it.
func Compare(blocks []Block, pair Pair, errors map[string]MatcherError) Comparison {
	gapRate := func(named naming) metric { return equalWeights(missed(named)) }
	speed := ratio.claim(blocks, pair, milliseconds)
	tokens := ratio.claim(blocks, pair, uncachedTokens)
	gaps := difference.claim(blocks, pair, gapRate(byPlace))
	left := difference.claim(blocks, pair, equalWeights(atEnd))

	comparison := Comparison{
		Pair:           pair,
		InsideGapRate:  difference.claim(blocks, pair, group(true, missed(byPlace))),
		OutsideGapRate: difference.claim(blocks, pair, group(false, missed(byPlace))),
		ProblemsLeft:   left,
	}
	comparison.Speed = ratio.judge(speed, blocks, pair, milliseconds)
	comparison.Tokens = ratio.judge(tokens, blocks, pair, uncachedTokens,
		ratio.sameLabel("added_total_tokens", blocks, pair, totalTokens))
	comparison.GapRate = difference.judge(gaps, blocks, pair, gapRate(byPlace),
		difference.sameLabel("place_and_category", blocks, pair, gapRate(byCategory)),
		difference.sameLabel("matcher_error", blocks, pair, gapRate(correctedFor(errors))),
		check{name: "problems_left", agrees: func(claim Claim, _ Label) bool { return claim.points() != -left.points() }})
	comparison.BreakEvenInsideShare = breakEven(comparison.InsideGapRate, comparison.OutsideGapRate)
	comparison.Hypothesis = hypothesis(comparison.Speed.Label, comparison.Tokens.Label, comparison.GapRate.Label)
	return comparison
}

// check is one of the protocol's must_agree checks.
type check struct {
	name   string
	agrees func(claim Claim, label Label) bool
}

func (s scale) sameLabel(name string, blocks []Block, pair Pair, read metric) check {
	return check{name: name, agrees: func(_ Claim, label Label) bool {
		return s.side(s.claim(blocks, pair, read)) == label
	}}
}

// judge gives the claim its label. A difference that is too close needs no check: no check can make it a verdict.
func (s scale) judge(claim Claim, blocks []Block, pair Pair, read metric, checks ...check) Claim {
	claim.Label = s.side(claim)
	if claim.Label == TooClose {
		return claim
	}
	checks = append(checks,
		check{name: "task_source", agrees: func(Claim, Label) bool { return s.sourcesAgree(blocks, pair, read) }},
		check{name: "missing_measurements", agrees: func(claim Claim, _ Label) bool { return !claim.tooManyLeftOut() }})
	for _, each := range checks {
		if !each.agrees(claim, claim.Label) {
			claim.DisagreeingChecks = append(claim.DisagreeingChecks, each.name)
		}
	}
	if len(claim.DisagreeingChecks) > 0 {
		claim.Label = ChecksDisagree
	}
	return claim
}

func (s scale) sourcesAgree(blocks []Block, pair Pair, read metric) bool {
	var directions []int
	for _, origin := range []string{"synthetic", "real_commit"} {
		if claim := s.claim(ofOrigin(blocks, origin), pair, read); claim.Tasks > 0 {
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
// more of both kinds.
func breakEven(inside, outside Claim) *float64 {
	insideGap, outsideGap := inside.Corrected.Estimate, outside.Corrected.Estimate
	if insideGap*outsideGap >= 0 {
		return nil
	}
	share := outsideGap / (outsideGap - insideGap)
	return &share
}
