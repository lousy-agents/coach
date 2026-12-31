package reviewanalysis

// Label is the short verdict that stands beside a claim's numbers.
type Label string

const (
	Supported      Label = "supported"
	Refuted        Label = "refuted"
	TooClose       Label = "inconclusive_too_close"
	ChecksDisagree Label = "inconclusive_checks_disagree"
	// Inconclusive is the hypothesis' label when it is neither supported nor refuted.
	Inconclusive Label = "inconclusive"
)

// The rules of the analysis. The protocol states them too, and an analysis refuses a protocol that differs.
const (
	// Alpha is shared by the three claims of one experiment (Bonferroni).
	Alpha = 0.05
	// InsideWeight is the weight of problems inside coach's rules. Those outside have the rest.
	InsideWeight = 0.5
	// MostLeftOut is the share of tasks without a measurement above which a claim gets no verdict.
	MostLeftOut = 0.1
	// FewestTasks is the number of tasks below which a claim gets no verdict.
	FewestTasks = 5

	descriptiveLevel = 1 - Alpha
	correctedLevel   = 1 - Alpha/3
)

// Claim is one comparison of two arms. Treatment and Comparator are the arms' means over the same tasks.
type Claim struct {
	Label             Label    `json:"label,omitempty"`
	DisagreeingChecks []string `json:"disagreeing_checks,omitempty"`
	Treatment         float64  `json:"treatment"`
	Comparator        float64  `json:"comparator"`
	Corrected         Interval `json:"corrected"`
	Plain             Interval `json:"plain"`
	HasInterval       bool     `json:"has_interval"`
	Tasks             int      `json:"tasks"`
	LeftOut           []string `json:"left_out,omitempty"`
}

// metric is one number of one arm in one task. read says false for a task the metric does not apply to, and nil when
// the number was not measured. leastStep is the smallest change that one planted problem can make to it.
type metric struct {
	read      func(arm string, result Result) (value *float64, applies bool)
	leastStep func(result Result) float64
}

// scale turns pairs of values into an interval, and says which value of it means no difference.
type scale struct {
	interval     func(treatment, comparator []float64, level, leastStep float64) (Interval, bool)
	noDifference float64
}

var (
	ratio = scale{noDifference: 1, interval: func(treatment, comparator []float64, level, _ float64) (Interval, bool) {
		return RatioInterval(treatment, comparator, level)
	}}
	difference = scale{noDifference: 0, interval: func(treatment, comparator []float64, level, leastStep float64) (Interval, bool) {
		if len(treatment) < 2 {
			return Interval{}, false
		}
		differences := make([]float64, len(treatment))
		for i := range treatment {
			differences[i] = treatment[i] - comparator[i]
		}
		return MeanInterval(differences, level, leastStep), true
	}}
)

func (s scale) claim(blocks []Block, pair Pair, of metric) Claim {
	claim := Claim{}
	var treatment, comparator []float64
	leastStep := 0.0
	for _, block := range blocks {
		ofTreatment, applies := of.read(pair.Treatment, block.Arms[pair.Treatment])
		ofComparator, alsoApplies := of.read(pair.Comparator, block.Arms[pair.Comparator])
		if !applies && !alsoApplies {
			continue
		}
		if ofTreatment == nil || ofComparator == nil {
			claim.LeftOut = append(claim.LeftOut, block.Task)
			continue
		}
		treatment, comparator = append(treatment, *ofTreatment), append(comparator, *ofComparator)
		leastStep = max(leastStep, of.leastStep(block.Arms[pair.Comparator]))
	}
	claim.Tasks = len(treatment)
	if claim.Tasks == 0 {
		return claim
	}
	claim.Treatment = sum(treatment) / float64(claim.Tasks)
	claim.Comparator = sum(comparator) / float64(claim.Tasks)
	claim.Corrected, claim.HasInterval = s.interval(treatment, comparator, correctedLevel, leastStep)
	claim.Plain, _ = s.interval(treatment, comparator, descriptiveLevel, leastStep)
	return claim
}

// side is the label that the corrected interval alone gives. Less is better in all three claims.
func (s scale) side(claim Claim) Label {
	switch {
	case claim.HasInterval && claim.Corrected.High < s.noDifference:
		return Supported
	case claim.HasInterval && claim.Corrected.Low > s.noDifference:
		return Refuted
	}
	return TooClose
}

// points is -1 when the treatment's value is lower, 1 when it is higher and 0 when both are the same.
func (c Claim) points() int {
	switch {
	case c.Treatment < c.Comparator:
		return -1
	case c.Treatment > c.Comparator:
		return 1
	}
	return 0
}

func (c Claim) tooManyLeftOut() bool {
	return float64(len(c.LeftOut)) > MostLeftOut*float64(c.Tasks+len(c.LeftOut))
}
