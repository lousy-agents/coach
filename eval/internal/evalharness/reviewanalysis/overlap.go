package reviewanalysis

// Overlap counts planted problems by which of two arms named their place. It describes the runs and has no label.
type Overlap struct {
	Both           int `json:"both"`
	OnlyTreatment  int `json:"only_treatment"`
	OnlyComparator int `json:"only_comparator"`
	Neither        int `json:"neither"`
}

func (o *Overlap) add(treatment, comparator bool) {
	switch {
	case treatment && comparator:
		o.Both++
	case treatment:
		o.OnlyTreatment++
	case comparator:
		o.OnlyComparator++
	default:
		o.Neither++
	}
}

func overlaps(blocks []Block, pair Pair) (Overlap, map[string]Overlap) {
	all, byNeed := Overlap{}, map[string]Overlap{}
	for _, block := range blocks {
		named := map[string]bool{}
		for _, problem := range block.Arms[pair.Comparator].Problems {
			named[problem.ID] = problem.NamedByPlace
		}
		for _, problem := range block.Arms[pair.Treatment].Problems {
			comparator, measured := named[problem.ID]
			if !measured {
				continue
			}
			all.add(problem.NamedByPlace, comparator)
			if problem.Needs != "" {
				group := byNeed[problem.Needs]
				group.add(problem.NamedByPlace, comparator)
				byNeed[problem.Needs] = group
			}
		}
	}
	return all, byNeed
}
