package semantics

import (
	"github.com/lousy-agents/coach/pkg/semantics/internal/engine"
)

// checkGoTOCTOUMissingThenCreate emits a "toctou_check_then_act" Finding
// (CWE-367, issue #922) if the os.Stat/os.Lstat result bound by n's own
// initializer, or by the statement immediately before n, is tested for not
// existing by n's condition and the missing branch contains a create act on
// the identical path text.
func (c *featureCollector) checkGoTOCTOUMissingThenCreate(n engine.Node, source []byte) {
	statStmt := n.ChildByFieldName("initializer")
	if statStmt == nil {
		statStmt = goPrecedingStatement(n)
	}
	statCall, errName := goStatBinding(statStmt, source)
	if statCall == nil {
		return
	}

	var missing engine.Node
	switch goMissingGatePolarity(n.ChildByFieldName("condition"), errName, source) {
	case goMissingWhenTrue:
		missing = n.ChildByFieldName("consequence")
	case goMissingWhenFalse:
		missing = n.ChildByFieldName("alternative")
	}
	c.recordGoToctouCreate(statCall, missing, source)
}

func (c *featureCollector) recordGoToctouCreate(statCall, missing engine.Node, source []byte) {
	checkArg := goCallFirstArgument(statCall)
	if missing == nil || checkArg == nil {
		return
	}
	pathText := checkArg.Utf8Text(source)
	act := findGoCallInSubtree(missing, func(call engine.Node) bool {
		return goToctouCreateActMatch(call, source, pathText)
	})
	if act == nil {
		return
	}
	_, actName, _ := goSelectorCallInfo(act, source)
	c.recordGoToctouFinding(statCall, act, pathText, goToctouCreateRecommendation(actName), false, source)
}

// goPrecedingStatement returns the statement immediately before n in its
// enclosing statement list, skipping comments, or nil if n is first.
func goPrecedingStatement(n engine.Node) engine.Node {
	parent := n.Parent()
	if parent == nil {
		return nil
	}
	var previous engine.Node
	for i := 0; i < parent.ChildCount(); i++ {
		child := parent.Child(i)
		if child.StartByte() == n.StartByte() && child.EndByte() == n.EndByte() && child.Kind() == n.Kind() {
			return previous
		}
		if child.Kind() != "comment" && child.Kind() != ";" {
			previous = child
		}
	}
	return nil
}
