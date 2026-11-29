package semantics

import (
	"path"
	"sort"
	"strings"

	"github.com/lousy-agents/coach/pkg/semantics/internal/engine"
)

const tightConstructorEvidence = "the constructor calls I/O or environment APIs instead of receiving its dependencies"

const tightConstructorRecommendation = "Receive the database, file, connection or settings this constructor reads through its parameters, and do the reading in the caller, so a test can pass a fake and a caller can choose another."

// realWorkCall is one call into goRealWorkCalls: the package function it names, and where it is.
type realWorkCall struct {
	api      string
	location Location
}

// checkTightConstructor emits one "tight_coupling" Finding for a package-level function named like a constructor
// (the name constructorFuncNameRe matches), whose first result is a type of its own package, when its body calls a
// function of goRealWorkCalls through an import. The finding is for the constructor, not for each call: it is
// anchored at the first call and lists every call, so adding a call to a flagged constructor leaves its identity as
// it was. A call inside a function literal does not count, since the literal runs later, and neither does a call
// through a helper, which this single-file analysis does not follow.
func (c *featureCollector) checkTightConstructor(decl engine.Node, source []byte) {
	nameNode, body := decl.ChildByFieldName("name"), decl.ChildByFieldName("body")
	if nameNode == nil || body == nil || len(c.realWorkImports) == 0 {
		return
	}
	name := nameNode.Utf8Text(source)
	if !constructorFuncNameRe.MatchString(name) || !returnsOwnType(decl.ChildByFieldName("result"), source) {
		return
	}
	finder := realWorkFinder{imports: c.realWorkImports, bound: namesBoundIn(decl, source), source: source}
	finder.find(body)
	if len(finder.calls) == 0 {
		return
	}
	c.findings = append(c.findings, newTightConstructorFinding(name, finder.calls))
}

type realWorkFinder struct {
	imports map[string]string
	bound   map[string]bool
	source  []byte
	calls   []realWorkCall
}

func (f *realWorkFinder) find(n engine.Node) {
	if n.Kind() == "func_literal" {
		return
	}
	if n.Kind() == "call_expression" {
		f.record(n)
	}
	count := n.ChildCount()
	for i := 0; i < count; i++ {
		f.find(n.Child(i))
	}
}

func (f *realWorkFinder) record(call engine.Node) {
	callee := call.ChildByFieldName("function")
	if callee == nil || callee.Kind() != "selector_expression" {
		return
	}
	operand, field := callee.ChildByFieldName("operand"), callee.ChildByFieldName("field")
	if operand == nil || field == nil || operand.Kind() != "identifier" {
		return
	}
	qualifier := operand.Utf8Text(f.source)
	importPath := f.imports[qualifier]
	if importPath == "" || f.bound[qualifier] || !goRealWorkCalls[importPath][field.Utf8Text(f.source)] {
		return
	}
	f.calls = append(f.calls, realWorkCall{api: path.Base(importPath) + "." + field.Utf8Text(f.source), location: locationFromNode(call)})
}

// newTightConstructorFinding builds the finding for a constructor and its calls, which the walk finds in source order. The APIs it calls
// are machine evidence, not Evidence, which the fingerprint hashes: a call added to a flagged constructor must leave
// the signal what it was.
func newTightConstructorFinding(constructor string, calls []realWorkCall) Finding {
	sites := make([]Location, 0, len(calls))
	apis := map[string]bool{}
	for _, call := range calls {
		sites = append(sites, call.location)
		apis[call.api] = true
	}
	names := make([]string, 0, len(apis))
	for api := range apis {
		names = append(names, api)
	}
	sort.Strings(names)
	return Finding{
		Kind:             "tight_coupling",
		Name:             constructor,
		Location:         sites[0],
		RelatedLocations: sites,
		Evidence:         tightConstructorEvidence,
		Recommendation:   tightConstructorRecommendation,
		MachineEvidence:  map[string]string{"calls": strings.Join(names, ",")},
	}
}
