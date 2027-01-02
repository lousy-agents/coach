// Package music knows the songs that the station may play.
package music

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Song is a recording.
type Song struct {
	ID     string
	Title  string
	Artist string
	Length time.Duration
}

const maxLength = 30 * time.Minute

var validID = regexp.MustCompile(`^[A-Za-z0-9-]+$`)

// Read reads the columns id, title, artist and length after a header.
func Read(r io.Reader) ([]Song, error) {
	in := csv.NewReader(r)
	in.FieldsPerRecord = 4
	header, err := in.Read()
	if err != nil {
		return nil, fmt.Errorf("header: %w", err)
	}
	if !strings.EqualFold(strings.TrimSpace(header[0]), "id") {
		return nil, errors.New("the first line must name the columns id, title, artist and length")
	}
	var songs []Song
	seen := map[string]bool{}
	for {
		row, err := in.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		line, _ := in.FieldPos(0)
		song, err := parseSong(row)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		if seen[song.ID] {
			return nil, fmt.Errorf("line %d: there is another song %s", line, song.ID)
		}
		seen[song.ID] = true
		songs = append(songs, song)
	}
	if len(songs) == 0 {
		return nil, errors.New("there are no songs")
	}
	return songs, nil
}

func parseSong(row []string) (Song, error) {
	s := Song{ID: strings.TrimSpace(row[0]), Title: strings.TrimSpace(row[1]), Artist: strings.TrimSpace(row[2])}
	if !validID.MatchString(s.ID) {
		return Song{}, fmt.Errorf("%q is not an id of letters, digits and dashes", s.ID)
	}
	if s.Title == "" || s.Artist == "" {
		return Song{}, fmt.Errorf("%s needs a title and an artist", s.ID)
	}
	var err error
	s.Length, err = ParseLength(strings.TrimSpace(row[3]))
	return s, err
}

// ParseLength reads minutes and seconds, such as 3:45.
func ParseLength(s string) (time.Duration, error) {
	minutes, seconds, ok := strings.Cut(s, ":")
	m, errM := strconv.ParseUint(minutes, 10, 8)
	sec, errS := strconv.ParseUint(seconds, 10, 8)
	if !ok || errM != nil || errS != nil || len(seconds) != 2 || sec > 59 {
		return 0, fmt.Errorf("%q is not a length like 3:45", s)
	}
	length := time.Duration(m)*time.Minute + time.Duration(sec)*time.Second
	if length == 0 || length > maxLength {
		return 0, fmt.Errorf("a length of %s is not possible", s)
	}
	return length, nil
}

// Search returns the songs whose id, title or artist contain all words.
func Search(songs []Song, words []string) []Song {
	var found []Song
next:
	for _, s := range songs {
		text := strings.ToLower(s.ID + " " + s.Title + " " + s.Artist)
		for _, w := range words {
			if !strings.Contains(text, strings.ToLower(w)) {
				continue next
			}
		}
		found = append(found, s)
	}
	return found
}
