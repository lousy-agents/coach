package yamlblock_test

import (
	"slices"
	"testing"

	"github.com/lousy-agents/coach/pkg/doctor/internal/yamlblock"
)

func TestStringsPlacesEachStringWithItsQuotes(t *testing.T) {
	for _, row := range []struct {
		block string
		want  []string
	}{
		{"x: a b # c\n", []string{"a b"}},
		{"x: &n !!str a\n", []string{"a"}},
		{"x: !!str &n\n  a\n", []string{"a"}},
		{"x: \"a\\\"b\" # \"\n", []string{`"a\"b"`}},
		{"x: 'a''b' # '\n", []string{"'a''b'"}},
		{"x: 'a\\' # 'c\n", []string{`'a\'`}},
		{"x: a\tb\ny: c\n", []string{"a\tb"}},
		{"x: &n \ta\n", []string{"a"}},
		{"x: !\r\n  a\r\n", []string{"a"}},
		{"x: ''\n", []string{"''"}},
		{"x: \"é\"\ny: 1\n", []string{`"é"`}},
		{"x: [é, 'ü', 1, [ß]]\n", []string{"é", "'ü'", "ß"}},
		{"y: &n a\nx: [*n, b]\n", []string{"*n", "b"}},
		{"x: |\n  a\n  b\ny: c\n", []string{"|\n  a\n  b"}},
		{"x: >-\n  a\n\n  b\n", []string{">-\n  a\n\n  b"}},
		{"x: |\n\ny: c\n", []string{"|"}},
		{"x: a\n  b\n", []string{"a\n  b"}},
		{"x: | # c\n\ny: c\n", []string{"|"}},
		{"x: |", []string{"|"}},
		{"x: 'a'", []string{"'a'"}},
		{"x: \"a\"", []string{`"a"`}},
		{"x: &n", nil},
		{"x: !!str", nil},
		{"x: '' ", []string{"''"}},
		{"x: a", []string{"a"}},
		{"x: [[a], 1, b]\n", []string{"a", "b"}},
		{"\ufeffx: a\n", []string{"a"}},
		{"x:\n  - a\n  -\n  - c\n", []string{"a", "c"}},
	} {
		value, _ := parse(t, row.block).Value("x")
		var got []string
		value.Strings(func(_ string, at yamlblock.Span) bool {
			got = append(got, row.block[at.Start:at.End])
			return true
		})
		if !slices.Equal(got, row.want) {
			t.Errorf("%q: got %q, want %q", row.block, got, row.want)
		}
	}
}

func TestStringsStopsWhenAskedTo(t *testing.T) {
	value, _ := parse(t, "x: [[a, b], c]\n").Value("x")
	count := 0
	value.Strings(func(string, yamlblock.Span) bool { count++; return false })
	if count != 1 {
		t.Errorf("got %d strings after the first said stop", count)
	}

	going := true
	mapping, err := yamlblock.Parse([]byte("x: [a, b, c]\n"), func() bool { return going })
	if err != nil {
		t.Fatal(err)
	}
	value, _ = mapping.Value("x")
	count = 0
	value.Strings(func(string, yamlblock.Span) bool { count++; going = false; return true })
	if count != 1 {
		t.Errorf("got %d strings after tick said stop", count)
	}
}
