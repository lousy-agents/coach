package semantics

import (
	"github.com/lousy-agents/coach/pkg/semantics/internal/engine"
)

type goMissingPolarity int

const (
	goNotAMissingGate goMissingPolarity = iota
	// goMissingWhenTrue marks a gate whose true branch is purely the case
	// where the path is missing.
	goMissingWhenTrue
	// goMissingWhenFalse marks a negated gate, which guards its else branch.
	goMissingWhenFalse
)

var goNotExistSentinels = map[string]bool{
	"fs.ErrNotExist": true,
	"os.ErrNotExist": true,
}

// goMissingGatePolarity classifies cond as a not-exist test on errName. A
// negated test counts only on its own: `err != nil && !os.IsNotExist(err)`
// has an else that also holds err == nil, so it is not purely the missing
// case.
func goMissingGatePolarity(cond engine.Node, errName string, source []byte) goMissingPolarity {
	if cond == nil {
		return goNotAMissingGate
	}
	if cond.Kind() == "unary_expression" && goUnaryOp(cond, source) == "!" {
		if isGoNotExistTest(cond.ChildByFieldName("operand"), errName, source) {
			return goMissingWhenFalse
		}
		return goNotAMissingGate
	}
	if isGoNotExistTest(cond, errName, source) || isGoErrNotNilThenNotExist(cond, errName, source) {
		return goMissingWhenTrue
	}
	return goNotAMissingGate
}

func goUnaryOp(n engine.Node, source []byte) string {
	op := n.ChildByFieldName("operator")
	if op == nil {
		return ""
	}
	return op.Utf8Text(source)
}

func isGoErrNotNilThenNotExist(cond engine.Node, errName string, source []byte) bool {
	if cond.Kind() != "binary_expression" || goBinaryOp(cond, source) != "&&" {
		return false
	}
	return isGoErrNotNil(cond.ChildByFieldName("left"), errName, source) &&
		isGoNotExistTest(cond.ChildByFieldName("right"), errName, source)
}

func isGoErrNotNil(n engine.Node, errName string, source []byte) bool {
	if n == nil || n.Kind() != "binary_expression" || goBinaryOp(n, source) != "!=" {
		return false
	}
	left, right := n.ChildByFieldName("left"), n.ChildByFieldName("right")
	return left != nil && right != nil && right.Kind() == "nil" &&
		left.Kind() == "identifier" && left.Utf8Text(source) == errName
}

// isGoNotExistTest reports whether n is os.IsNotExist(errName) or
// errors.Is(errName, fs.ErrNotExist|os.ErrNotExist). Package names are
// matched by text, so an aliased import is a miss.
func isGoNotExistTest(n engine.Node, errName string, source []byte) bool {
	pkg, name, ok := goSelectorCallInfo(n, source)
	if !ok || !goCallArgumentIs(n, 0, errName, source) {
		return false
	}
	if pkg == "os" && name == "IsNotExist" {
		return goCallArgumentAt(n, 1) == nil
	}
	if pkg != "errors" || name != "Is" {
		return false
	}
	sentinel := goCallArgumentAt(n, 1)
	return sentinel != nil && goNotExistSentinels[sentinel.Utf8Text(source)]
}

func goCallArgumentIs(call engine.Node, index int, text string, source []byte) bool {
	arg := goCallArgumentAt(call, index)
	return arg != nil && arg.Kind() == "identifier" && arg.Utf8Text(source) == text
}
