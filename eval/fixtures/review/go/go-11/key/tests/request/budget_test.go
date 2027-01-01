package request_test

import (
	"fmt"
	"runtime"
	"strings"
	"testing"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/internal/testify/require"
	"github.com/expr-lang/expr/vm"
)

func totalAlloc(fn func()) uint64 {
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	fn()
	runtime.ReadMemStats(&after)
	return after.TotalAlloc - before.TotalAlloc
}
func sharedArrays(fn, leaf string, n int) string {
	return fmt.Sprintf("%s %s(a%d)", sharedArrayLets(leaf, n), fn, n)
}
func sharedArrayLets(leaf string, n int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "let a0 = [%s, %s];", leaf, leaf)
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&b, " let a%d = [a%d, a%d];", i, i-1, i-1)
	}
	return b.String()
}

func TestMemoryBudget_shared_arrays(t *testing.T) {
	for _, fn := range []string{"toJSON", "string", "flatten"} {
		for _, leaf := range []string{"1", "[]"} {
			code := sharedArrays(fn, leaf, 20)
			t.Run(fn+"/"+leaf, func(t *testing.T) {
				program, err := expr.Compile(code)
				require.NoError(t, err)

				alloc := totalAlloc(func() {
					_, err = expr.Run(program, nil)
				})
				require.Error(t, err)
				require.Contains(t, err.Error(), "memory budget exceeded")
				require.Less(t, alloc, uint64(3<<20), "allocated %d bytes before failing", alloc)
			})
		}
	}
}
func TestMemoryBudget_shared_strings(t *testing.T) {
	for _, fn := range []string{"toJSON", "string"} {
		code := `let s = repeat("a", 100000); ` + sharedArrays(fn, "s", 6)
		t.Run(fn, func(t *testing.T) {
			program, err := expr.Compile(code)
			require.NoError(t, err)

			alloc := totalAlloc(func() {
				_, err = expr.Run(program, nil)
			})
			require.Error(t, err)
			require.Contains(t, err.Error(), "memory budget exceeded")
			require.Less(t, alloc, uint64(3<<20), "allocated %d bytes before failing", alloc)
		})
	}
}
func TestMemoryBudget_toJSON_indentation(t *testing.T) {
	var b strings.Builder
	b.WriteString(sharedArrayLets("1", 12))
	b.WriteString(" let c0 = a12;")
	for i := 1; i <= 1000; i++ {
		fmt.Fprintf(&b, " let c%d = [c%d];", i, i-1)
	}
	b.WriteString(" toJSON(c1000)")
	program, err := expr.Compile(b.String())
	require.NoError(t, err)

	alloc := totalAlloc(func() {
		_, err = expr.Run(program, nil)
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "memory budget exceeded")
	require.Less(t, alloc, uint64(3<<20), "allocated %d bytes before failing", alloc)
}

func TestMemoryBudget_shared_arrays_within_budget(t *testing.T) {
	for _, tt := range []struct {
		fn   string
		want any
	}{
		{"toJSON", "[\n  [\n    1,\n    1\n  ],\n  [\n    1,\n    1\n  ]\n]"},
		{"string", "[[1 1] [1 1]]"},
		{"flatten", []any{1, 1, 1, 1}},
	} {
		t.Run(tt.fn, func(t *testing.T) {
			out, err := expr.Eval(sharedArrays(tt.fn, "1", 1), nil)
			require.NoError(t, err)
			require.Equal(t, tt.want, out)
		})
	}
}

type opaqueValue struct {
	big []int
}

func (opaqueValue) String() string               { return "opaque" }
func (opaqueValue) MarshalJSON() ([]byte, error) { return []byte(`"opaque"`), nil }

type hiddenFields struct {
	Name  string
	big   []int
	Skip  []int `json:"-"`
	Value opaqueValue
}

func TestMemoryBudget_skips_unencoded_values(t *testing.T) {
	big := make([]int, 1000)
	env := map[string]any{
		"v": hiddenFields{Name: "a", big: big, Skip: big, Value: opaqueValue{big: big}},
		"o": opaqueValue{big: big},
	}
	for _, tt := range []struct {
		code string
		want string
	}{
		{`toJSON(v)`, "{\n  \"Name\": \"a\",\n  \"Value\": \"opaque\"\n}"},
		{`string(o)`, "opaque"},
	} {
		t.Run(tt.code, func(t *testing.T) {
			program, err := expr.Compile(tt.code)
			require.NoError(t, err)
			out, err := (&vm.VM{MemoryBudget: 100}).Run(program, env)
			require.NoError(t, err)
			require.Equal(t, tt.want, out)
		})
	}
}

func TestFlattenIsAsBefore(t *testing.T) {
	out, err := expr.Eval(`flatten([1, [2, [3, [], ["a", nil]]], [[]]])`, nil)
	require.NoError(t, err)
	require.Equal(t, []any{1, 2, 3, "a", nil}, out)
	_, err = expr.Eval(`flatten(x)`, map[string]any{"x": 1})
	require.Error(t, err)
}
