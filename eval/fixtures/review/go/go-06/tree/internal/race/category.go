package race

import "slices"

// podium is the last place that gets a prize.
const podium = 3

// Winners is the best of one category. Several can share a place.
type Winners struct {
	Category string
	Placed   []Placed
}

// Winners returns the first three places of every category that has finishers,
// in the order of the categories.
func (r *Race) Winners() []Winners {
	var categories []string
	for _, result := range r.Results {
		if c := result.Runner.Category; !slices.Contains(categories, c) {
			categories = append(categories, c)
		}
	}
	slices.Sort(categories)
	var all []Winners
	for _, category := range categories {
		placed := r.Finishers(func(runner Runner) bool { return runner.Category == category })
		after := slices.IndexFunc(placed, func(p Placed) bool { return p.Place > podium })
		if after >= 0 {
			placed = placed[:after]
		}
		if len(placed) > 0 {
			all = append(all, Winners{Category: category, Placed: placed})
		}
	}
	return all
}
