package claudefront_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/lousy-agents/coach/pkg/doctor/internal/claudefront"
)

func TestReadRefusesWhatClaudeCodeDoesNotReadOrMayNot(t *testing.T) {
	for _, row := range []struct {
		name, block string
		want        error
	}{
		{"as long as it may be", "x: " + strings.Repeat("a", claudefront.MaxLength-3), nil},
		{"longer", "x: " + strings.Repeat("a", claudefront.MaxLength-2), claudefront.ErrTooLong},
		{"as long, in letters of two bytes", "x: " + strings.Repeat("é", claudefront.MaxLength-3), nil},
		{"longer, in letters that count twice", "x: " + strings.Repeat("😀", claudefront.MaxLength/2-1), claudefront.ErrTooLong},
		{"ten aliases", "x: &a b\ny: [" + strings.Repeat("*a, ", 10) + "]\n", nil},
		{"eleven aliases", "x: &a b\ny: [" + strings.Repeat("*a, ", 11) + "]\n", claudefront.ErrTooManyAliases},
		{"an alias in a block of 512 bytes", "x: &a b\ny: *a\nz: " + strings.Repeat("c", 512-18) + "\n", nil},
		{"an alias in a longer block", "x: &a b\ny: *a\nz: " + strings.Repeat("c", 512-17) + "\n", claudefront.ErrTooManyAliases},
		{"a longer block with none", "x: &a b\nz: " + strings.Repeat("c", 600) + "\n", nil},
		{"an alias in quotes put in", "x: *a: b\n" + strings.Repeat("# c\n", 200), nil},
	} {
		if _, err := claudefront.Read([]byte(row.block), always); !errors.Is(err, row.want) {
			t.Errorf("%s: got %v, want %v", row.name, err, row.want)
		}
	}
}

func TestReadStopsAtTheFirstTickThatSaysSo(t *testing.T) {
	block := []byte(strings.Repeat("x: a: b\n", 500))
	total := 0
	if _, err := claudefront.Read(block, func() bool { total++; return true }); err != nil {
		t.Fatal(err)
	}
	if total < 500 {
		t.Errorf("got %d ticks for 500 lines", total)
	}
	for stopAt := 1; stopAt < total; stopAt += 53 {
		count := 0
		if _, err := claudefront.Read(block, func() bool { count++; return count < stopAt }); err == nil || count > stopAt+1 {
			t.Errorf("stopped at tick %d: got %v after %d ticks", stopAt, err, count)
		}
	}
}
