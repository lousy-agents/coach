package request_test

import (
	"testing"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/internal/testify/require"
	"github.com/expr-lang/expr/vm/runtime"
)

type named struct {
	Count int `expr:"count"`
}

type shaped interface{}

type holder struct {
	shaped
	Shaped
}

type Shaped interface{}

type pointerInside struct{ *Emb }

func TestInAsksOnlyWhetherTheFieldExists(t *testing.T) {
	require.True(t, runtime.In("Deep", pointerInside{}))
	require.True(t, runtime.In("Own", &pointerInside{}))
	require.False(t, runtime.In("Shallow", pointerInside{}))
}

func TestFieldsBehindAnEmbeddedInterfaceHaveTheSameNames(t *testing.T) {
	env := map[string]any{"s": holder{Shaped: named{Count: 4}}}
	out, err := expr.Eval("s.count", env)
	require.NoError(t, err)
	require.Equal(t, 4, out)
	_, err = expr.Eval("s.Count", env)
	require.Error(t, err)
	for code, want := range map[string]bool{`"count" in s`: true, `"Count" in s`: false} {
		out, err := expr.Eval(code, env)
		require.NoError(t, err)
		require.Equal(t, want, out, code)
	}
}
