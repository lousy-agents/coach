package planted

import "strings"

// forwarding is a function in an outer package that hands a call on. The clean version calls the allowed package and
// the planted one calls the same function where the policy forbids the import.
type forwarding struct {
	callable
	Name, Package, Import string
	Allowed, Forbidden    string
}

func forbiddenImports(in survey) []draft {
	drafts := []draft{}
	packages := in.importable()
	for _, from := range packages {
		for _, target := range packages {
			if !in.policy.forbids(in.policy.layerOf(from.dir), in.policy.layerOf(target.dir)) {
				continue
			}
			for _, allowed := range packages {
				if in.isAllowedWay(from, allowed, target) {
					drafts = append(drafts, in.forwardings(from, allowed, target)...)
				}
			}
		}
	}
	return drafts
}

// isAllowedWay is true for a package that from may import and that leads to the target. An import of either cannot close
// a cycle, because what the target reaches the allowed package reaches too.
func (in survey) isAllowedWay(from, allowed, target *goPackage) bool {
	outer, way := in.policy.layerOf(from.dir), in.policy.layerOf(allowed.dir)
	return in.reaches(allowed.dir, target.dir) && !in.reaches(allowed.dir, from.dir) &&
		!in.policy.forbids(outer, way) && !in.policy.goesAround(outer, way)
}

func (in survey) forwardings(from, allowed, target *goPackage) []draft {
	offered := map[callable]bool{}
	for _, call := range allowed.callables() {
		offered[call] = allowed.sharesTypes(call) && in.handsOn(allowed, target, call.Target)
	}
	drafts := []draft{}
	for _, call := range target.callables() {
		if !offered[call] {
			continue
		}
		for _, suffix := range []string{"Record", "Entry"} {
			data := forwarding{
				callable: call, Name: call.Target + suffix, Package: from.name, Import: in.importPath(from),
				Allowed: in.importPath(allowed), Forbidden: in.importPath(target),
			}
			file := strings.ToLower(call.Target + "_" + suffix)
			code := addition{dir: from.dir, file: file + ".go", declares: []string{data.Name}, source: forwardingCode}
			drafts = append(drafts, draft{
				additions: []addition{code, {dir: from.dir, file: file + "_test.go", declares: []string{"Test" + data.Name}, source: forwardingTest}},
				data:      data, path: code.path(), symbol: data.Name, wrongImport: data.Forbidden,
			})
		}
	}
	return drafts
}

var forwardingCode = source(`package {{.Package}}

import lower "{{if problem}}{{.Forbidden}}{{else}}{{.Allowed}}{{end}}"

// {{.Name}} is {{.Target}} for callers in this program that do not use the entry point.
func {{.Name}}({{.Params}}) {{.Result}} {
	return lower.{{.Target}}({{.Args}})
}
`)

var forwardingTest = source(`package {{.Package}}_test

import (
	"reflect"
	"testing"

	entry "{{.Import}}"
	lower "{{.Allowed}}"
)

func Test{{.Name}}(t *testing.T) {
	got, want := entry.{{.Name}}({{.Samples}}), lower.{{.Target}}({{.Samples}})
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("{{.Name}}() = %+v, want %+v", got, want)
	}
}
`)
