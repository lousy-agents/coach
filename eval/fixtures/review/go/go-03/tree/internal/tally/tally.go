// Package tally sums up lists by species and by site.
package tally

import (
	"maps"
	"slices"
	"sync"
	"time"

	"example.com/birdcount/internal/checklist"
)

// Tally collects lists. Several goroutines can add lists at the same time.
type Tally struct {
	mu    sync.Mutex
	sites map[string]*site
}

type site struct {
	visits      int
	first, last time.Time
	best        map[string]best // by species
}

type best struct {
	birds int
	day   time.Time
}

// New returns an empty tally.
func New() *Tally {
	return &Tally{sites: map[string]*site{}}
}

// Add counts a list as one visit to its site.
func (t *Tally) Add(l checklist.List) {
	t.mu.Lock()
	defer t.mu.Unlock()
	s, ok := t.sites[l.Site]
	if !ok {
		s = &site{first: l.Date, last: l.Date, best: map[string]best{}}
		t.sites[l.Site] = s
	}
	s.visits++
	if l.Date.Before(s.first) {
		s.first = l.Date
	}
	if l.Date.After(s.last) {
		s.last = l.Date
	}
	for name, birds := range l.Counts {
		b, ok := s.best[name]
		if !ok || birds > b.birds || birds == b.birds && l.Date.Before(b.day) {
			s.best[name] = best{birds: birds, day: l.Date}
		}
	}
}

// Species is the sum of the best counts of a species at all sites.
type Species struct {
	Name         string
	Sites, Birds int
	BestSite     string
	BestDay      time.Time
}

// Species returns all species that were seen, in the order of their names.
func (t *Tally) Species() []Species {
	t.mu.Lock()
	defer t.mu.Unlock()
	sums := map[string]Species{}
	for _, siteName := range slices.Sorted(maps.Keys(t.sites)) {
		for name, b := range t.sites[siteName].best {
			if b.birds == 0 {
				continue
			}
			s := sums[name]
			if top, ok := t.sites[s.BestSite]; !ok || b.birds > top.best[name].birds {
				s.BestSite, s.BestDay = siteName, b.day
			}
			s.Name = name
			s.Sites++
			s.Birds += b.birds
			sums[name] = s
		}
	}
	var all []Species
	for _, name := range slices.Sorted(maps.Keys(sums)) {
		all = append(all, sums[name])
	}
	return all
}

// Site is a summary of the visits to one place.
type Site struct {
	Name            string
	Visits, Species int
	First, Last     time.Time
}

// Sites returns all sites in the order of their names.
func (t *Tally) Sites() []Site {
	t.mu.Lock()
	defer t.mu.Unlock()
	var all []Site
	for _, name := range slices.Sorted(maps.Keys(t.sites)) {
		s := t.sites[name]
		seen := 0
		for _, b := range s.best {
			if b.birds > 0 {
				seen++
			}
		}
		all = append(all, Site{Name: name, Visits: s.visits, Species: seen, First: s.first, Last: s.last})
	}
	return all
}
