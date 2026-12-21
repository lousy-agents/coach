package doctor

import (
	"io/fs"
	"math"
	"testing"
	"testing/fstest"
)

// statedFile is a file whose Stat reports size, whatever it holds.
type statedFile struct {
	fs.File
	size int64
}

func (f statedFile) Stat() (fs.FileInfo, error) { return statedInfo{size: f.size}, nil }

type statedInfo struct {
	fs.FileInfo
	size int64
}

func (i statedInfo) Size() int64 { return i.size }

// TestStatedReadBytesClampsBeforeAddingOne pins the clamp's overflow role: a size at or past most reads as most, since
// adding one to MaxInt64 would wrap (review round 6, R6-L5).
func TestStatedReadBytesClampsBeforeAddingOne(t *testing.T) {
	file, err := fstest.MapFS{"f": {Data: []byte("x")}}.Open("f")
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		size, most, want int64
	}{
		{math.MaxInt64, 1 << 20, 1 << 20},
		{math.MaxInt64, math.MaxInt64, math.MaxInt64},
		{1 << 20, 1 << 20, 1 << 20},
		{100, 1 << 20, 101},
	}
	for _, test := range tests {
		if got := statedReadBytes(statedFile{File: file, size: test.size}, test.most); got != test.want {
			t.Errorf("statedReadBytes(size %d, most %d) = %d, want %d", test.size, test.most, got, test.want)
		}
	}
}

// TestGrowthTakesTheLastByteAndStopsAtMax pins the growth rule's edges: a step that would stop one byte short of the
// stated size takes that byte too, so a file of exactly that size is not copied again to read its end, and doubling
// past the stated size never passes max (review round 6, R6-L1 and R6-L2).
func TestGrowthTakesTheLastByteAndStopsAtMax(t *testing.T) {
	tests := []struct {
		name                    string
		held, stated, max, want int64
	}{
		{"eight times over, one byte short of the stated size", 1000, 8001, 1 << 20, 7001},
		{"eight times over, well short of the stated size", 1000, 9000, 1 << 20, 7000},
		{"up to the stated size", 1000, 5000, 1 << 20, 4000},
		{"doubling with no stated size", 1000, 0, 1 << 20, 1000},
		{"doubling stopped at max", 1000, 0, 1500, 500},
		{"doubling past a stated size that was too small, stopped at max", 1000, 800, 1200, 200},
	}
	for _, test := range tests {
		r := boundedRead{content: make([]byte, test.held), stated: test.stated, max: test.max}
		if got := r.growth(); got != test.want {
			t.Errorf("%s: growth() = %d, want %d", test.name, got, test.want)
		}
	}
}
