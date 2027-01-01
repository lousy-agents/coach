// Package rota chooses the songs for an hour.
package rota

import (
	"cmp"
	"slices"
	"time"

	"example.com/airlog/internal/music"
)

const (
	songPause   = 4 * time.Hour
	artistPause = time.Hour
)

// Entry is something on the air.
type Entry struct {
	Start  time.Time
	ID     string
	Title  string
	Length time.Duration
}

// End returns when the entry is over.
func (e Entry) End() time.Time {
	return e.Start.Add(e.Length)
}

// Play is a moment at which something began.
type Play struct {
	At time.Time
	ID string
}

// planner knows when each song and each artist was last on the air.
type planner struct {
	songs  []music.Song
	song   map[string]time.Time
	artist map[string]time.Time
}

func newPlanner(songs []music.Song, history []Play) *planner {
	p := &planner{songs: slices.Clone(songs), song: map[string]time.Time{}, artist: map[string]time.Time{}}
	artists := map[string]string{}
	for _, s := range songs {
		artists[s.ID] = s.Artist
	}
	for _, play := range history {
		if artist, ok := artists[play.ID]; ok {
			p.played(play.ID, artist, play.At)
		}
	}
	return p
}

func (p *planner) played(id, artist string, at time.Time) {
	if at.After(p.song[id]) {
		p.song[id] = at
	}
	if at.After(p.artist[artist]) {
		p.artist[artist] = at
	}
}

// next returns the song that waited longest among those that may play at a
// moment and are over at the end.
func (p *planner) next(at, end time.Time) (music.Song, bool) {
	var allowed []music.Song
	for _, s := range p.songs {
		if at.Sub(p.song[s.ID]) >= songPause && at.Sub(p.artist[s.Artist]) >= artistPause && !at.Add(s.Length).After(end) {
			allowed = append(allowed, s)
		}
	}
	if len(allowed) == 0 {
		return music.Song{}, false
	}
	return slices.MinFunc(allowed, func(a, b music.Song) int {
		return cmp.Or(p.song[a.ID].Compare(p.song[b.ID]), cmp.Compare(a.ID, b.ID))
	}), true
}

// Plan fills a stretch of time with songs. The history is what was played
// before it.
func Plan(songs []music.Song, history []Play, start time.Time, length time.Duration) []Entry {
	p := newPlanner(songs, history)
	end := start.Add(length)
	var plan []Entry
	for at := start; ; {
		s, ok := p.next(at, end)
		if !ok {
			return plan
		}
		e := Entry{Start: at, ID: s.ID, Title: s.Title + ", " + s.Artist, Length: s.Length}
		plan = append(plan, e)
		p.played(s.ID, s.Artist, at)
		at = e.End()
	}
}
