// Package pottery describes pieces, their owners and the way through the kiln.
package pottery

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Stage is how far a piece has come.
type Stage string

// The stages in their order.
const (
	Raw       Stage = "raw"
	Bisqued   Stage = "bisqued"
	Glazed    Stage = "glazed"
	Finished  Stage = "finished"
	Collected Stage = "collected"
)

var stages = []Stage{Raw, Bisqued, Glazed, Finished, Collected}

// ParseStage reads the name of a stage.
func ParseStage(s string) (Stage, error) {
	stage := Stage(strings.ToLower(s))
	if !slices.Contains(stages, stage) {
		return "", fmt.Errorf("%q is not a stage", s)
	}
	return stage, nil
}

// Next returns the stage after s. The last stage has none.
func (s Stage) Next() (next Stage, ok bool) {
	i := slices.Index(stages, s)
	if i < 0 || i == len(stages)-1 {
		return "", false
	}
	return stages[i+1], true
}

// NeedsKiln tells whether a piece gets to this stage by being fired.
func (s Stage) NeedsKiln() bool {
	return s == Bisqued || s == Finished
}

// MaxSide is the longest side of a piece in cm.
const MaxSide = 100

// Size is the space that a piece needs, in cm.
type Size struct {
	Width, Depth, Height int
}

// ParseSize reads a size such as 12x12x8.
func ParseSize(s string) (Size, error) {
	parts := strings.Split(strings.ToLower(s), "x")
	if len(parts) != 3 {
		return Size{}, fmt.Errorf("%q is not a size like 12x12x8", s)
	}
	var sides [3]int
	for i, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil || n < 1 || n > MaxSide {
			return Size{}, fmt.Errorf("%q: each side must be between 1 and %d cm", s, MaxSide)
		}
		sides[i] = n
	}
	return Size{Width: sides[0], Depth: sides[1], Height: sides[2]}, nil
}

func (s Size) String() string {
	return fmt.Sprintf("%dx%dx%d", s.Width, s.Depth, s.Height)
}

// Piece is something that a member made.
type Piece struct {
	Number int
	Name   string
	Owner  string
	Size   Size
	Stage  Stage
	Since  time.Time // when it came to its stage
}

// Member is a person who works in the studio.
type Member struct {
	Name  string
	Staff bool
}

// ParseMembers reads a member from each line, such as "sam staff" or "ada".
func ParseMembers(text string) ([]Member, error) {
	var members []Member
	for line := range strings.Lines(text) {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		staff := len(fields) == 2 && fields[1] == "staff"
		if len(fields) > 1 && !staff {
			return nil, fmt.Errorf("members: %q is not a name, or a name and the word staff", strings.TrimSpace(line))
		}
		members = append(members, Member{Name: fields[0], Staff: staff})
	}
	return members, nil
}
