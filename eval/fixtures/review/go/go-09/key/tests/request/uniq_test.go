package request_test

import (
	"math"
	"math/rand"
	"testing"
	"time"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/internal/testify/require"
	"github.com/expr-lang/expr/vm/runtime"
)

func TestBuiltin_UniqNumbers(t *testing.T) {
	type namedInt int
	big := int64(1) << 53
	base := []any{
		1, int8(1), uint64(1), 1.0, 1.5,
		-1, uint64(math.MaxUint64), uint(math.MaxUint), int64(-1), math.Exp2(64),
		big, float64(big), uint64(big),
		0, math.Copysign(0, -1), math.NaN(), math.NaN(), math.Inf(1), math.Inf(-1),
		namedInt(1), time.Duration(1), true, nil, "1", []any{1},
	}
	for i := 0; i < 40; i++ {
		base = append(base, i, float64(i)/2)
	}

	// The indexed path must agree with a plain runtime.Equal scan in any order.
	rnd := rand.New(rand.NewSource(1))
	for n := 0; n < 50; n++ {
		values := append(append([]any{}, base...), base...)
		rnd.Shuffle(len(values), func(i, j int) { values[i], values[j] = values[j], values[i] })

		want := scanned(values)

		env := map[string]any{"values": values}
		got, err := expr.Eval(`uniq(values)`, env)
		require.NoError(t, err)
		require.Equal(t, len(want), len(got.([]any)))
		for i := range want {
			w, g := want[i], got.([]any)[i]
			if f, ok := w.(float64); ok && math.IsNaN(f) {
				require.True(t, math.IsNaN(g.(float64)))
				continue
			}
			require.Equal(t, w, g, "index %d", i)
		}
	}
}

// scanned is what uniq returns, found by comparing every value with every other.
func scanned(values []any) []any {
	kept := []any{}
next:
	for _, v := range values {
		for _, k := range kept {
			if runtime.Equal(v, k) {
				continue next
			}
		}
		kept = append(kept, v)
	}
	return kept
}

// The time is compared with a scan of the same values, so that it does not depend on the computer.
func TestUniqOfManyNumbersIsQuick(t *testing.T) {
	const size = 30000
	for name, number := range map[string]func(i int) any{
		"integers": func(i int) any { return i },
		"floats":   func(i int) any { return float64(i) + 0.5 },
	} {
		values := make([]any, size)
		for i := range values {
			values[i] = number(i)
		}
		start := time.Now()
		require.Equal(t, size, len(scanned(values)))
		scan := time.Since(start)

		start = time.Now()
		out, err := expr.Eval("len(uniq(values))", map[string]any{"values": values})
		took := time.Since(start)
		require.NoError(t, err)
		require.Equal(t, size, out)
		if took > scan/4 {
			t.Errorf("uniq of %d %s took %s, and a scan %s", size, name, took, scan)
		}
	}
}

func TestUniqKeepsTheFirstOfEqualValues(t *testing.T) {
	out, err := expr.Eval(`uniq(concat(map(1..30, string(#)), [1, 1.0, 2], 1..30, ["7", 3.0]))`, nil)
	require.NoError(t, err)
	got := out.([]any)
	require.Equal(t, 60, len(got))
	require.Equal(t, "30", got[29])
	require.Equal(t, 1, got[30])
	require.Equal(t, 30, got[59])
}
