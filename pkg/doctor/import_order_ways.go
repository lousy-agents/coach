package doctor

import "slices"

// importWay is a file that another leads to, and how many hops off it is by the shortest way.
type importWay struct {
	file, hop int
}

// waySearch finds the files that one leads to, each by its shortest way when the nearest are added first. It goes around
// those the session has read.
type waySearch struct {
	ways  []importWay
	found map[int]bool
	read  []bool
}

func (s *waySearch) add(way importWay) {
	if !s.found[way.file] && !s.read[way.file] {
		s.found[way.file] = true
		s.ways = append(s.ways, way)
	}
}

// shortestWays returns every file that file leads to within max_import_hops, itself first, without those the session has
// read. ok is false when the run must stop.
func (o *importOrder) shortestWays(file int) (ways []importWay, ok bool) {
	search := waySearch{found: map[int]bool{}, read: o.met.has}
	search.add(importWay{file: file})
	for i := 0; i < len(search.ways) && search.ways[i].hop < o.maxHops; i++ {
		way := search.ways[i]
		if !o.tickEach(o.targets[way.file]) {
			return nil, false
		}
		for _, target := range o.targets[way.file] {
			search.add(importWay{file: target, hop: way.hop + 1})
		}
	}
	return search.ways, true
}

func (o *importOrder) tickEach(targets []int) bool {
	return !slices.ContainsFunc(targets, func(int) bool { return !o.tick() })
}

// sharing reports which of the ways hold a file with imports that another holds too, or that is doubtful already.
func (o *importOrder) sharing(ways [][]importWay) []bool {
	holders := map[int]int{}
	for _, each := range ways {
		for _, way := range each {
			holders[way.file]++
		}
	}
	shares := make([]bool, len(ways))
	for i, each := range ways {
		shares[i] = slices.ContainsFunc(each, func(way importWay) bool {
			return o.imports[way.file] && (holders[way.file] > 1 || o.doubtful.has[way.file])
		})
	}
	return shares
}
