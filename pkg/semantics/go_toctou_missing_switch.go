package semantics

import (
	"github.com/lousy-agents/coach/pkg/semantics/internal/engine"
)

// checkGoTOCTOUMissingSwitch is checkGoTOCTOUMissingThenCreate for a tagless
// switch preceded by the Stat: a case whose single expression is a positive
// not-exist test guards only that case's body.
func (c *featureCollector) checkGoTOCTOUMissingSwitch(n engine.Node, source []byte) {
	if n.ChildByFieldName("value") != nil || n.ChildByFieldName("initializer") != nil {
		return
	}
	statCall, errName := goStatBinding(goPrecedingStatement(n), source)
	if statCall == nil {
		return
	}
	for i := 0; i < n.ChildCount(); i++ {
		clause := n.Child(i)
		gate := goSingleCaseExpression(clause)
		if gate != nil && goMissingGatePolarity(gate, errName, source) == goMissingWhenTrue {
			c.recordGoToctouCreate(statCall, goChildOfKind(clause, "statement_list"), source)
		}
	}
}

// goSingleCaseExpression returns clause's only expression, or nil when clause
// is not an expression case or lists several expressions.
func goSingleCaseExpression(clause engine.Node) engine.Node {
	if clause.Kind() != "expression_case" {
		return nil
	}
	list := goChildOfKind(clause, "expression_list")
	if list == nil {
		return nil
	}
	exprs := goExpressionListValues(list)
	if len(exprs) != 1 {
		return nil
	}
	return exprs[0]
}

func goChildOfKind(n engine.Node, kind string) engine.Node {
	for i := 0; i < n.ChildCount(); i++ {
		if n.Child(i).Kind() == kind {
			return n.Child(i)
		}
	}
	return nil
}
