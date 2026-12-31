package planted

import (
	"go/ast"
	"regexp"
	"slices"
	"strings"
)

// callable is an exported function that a file which knows only its package can call. Types are written as that file
// writes them, through lowerAlias.
type callable struct {
	Target, Params, Result, Args string
	// Samples are arguments for a test, one for each parameter.
	Samples string
}

// packageTypes lists the types of its own package that the call mentions.
func (c callable) packageTypes() []string {
	names := []string{}
	for _, match := range lowerType.FindAllStringSubmatch(c.Params+" "+c.Result, -1) {
		names = append(names, match[1])
	}
	return names
}

var lowerType = regexp.MustCompile(lowerAlias + `\.(\w+)`)

// sharesTypes is true when each type of the package that the call mentions is an alias, so that the caller of another
// package's function of the same shape gets the same type.
func (p *goPackage) sharesTypes(call callable) bool {
	return !slices.ContainsFunc(call.packageTypes(), func(name string) bool { return !p.aliases[name] })
}

// callables lists the package's functions that take at least one argument and return one value.
func (p *goPackage) callables() []callable {
	found := []callable{}
	for _, file := range p.files {
		for _, declaration := range file.Decls {
			if function, ok := declaration.(*ast.FuncDecl); ok && function.Recv == nil && function.Name.IsExported() {
				if call, ok := callableOf(function); ok {
					found = append(found, call)
				}
			}
		}
	}
	return found
}

func callableOf(function *ast.FuncDecl) (callable, bool) {
	kind := function.Type
	if kind.TypeParams != nil || kind.Params.NumFields() == 0 || kind.Results.NumFields() != 1 {
		return callable{}, false
	}
	result, ok := typeFromOutside(kind.Results.List[0].Type)
	if !ok {
		return callable{}, false
	}
	var params, args, samples []string
	for _, field := range kind.Params.List {
		written, ok := typeFromOutside(field.Type)
		if !ok {
			return callable{}, false
		}
		for _, name := range field.Names {
			if name.Name == "_" || name.Name == lowerAlias {
				return callable{}, false
			}
			params = append(params, name.Name+" "+written)
			args = append(args, name.Name)
			samples = append(samples, sampleOf(written))
		}
	}
	return callable{
		Target: function.Name.Name, Result: result,
		Params: strings.Join(params, ", "), Args: strings.Join(args, ", "), Samples: strings.Join(samples, ", "),
	}, len(args) == kind.Params.NumFields()
}

// typeFromOutside writes a string, an exported type of the package, or a slice of either as another package does.
func typeFromOutside(expression ast.Expr) (string, bool) {
	switch kind := expression.(type) {
	case *ast.Ident:
		if kind.Name == "string" {
			return kind.Name, true
		}
		return lowerAlias + "." + kind.Name, kind.IsExported()
	case *ast.ArrayType:
		element, ok := typeFromOutside(kind.Elt)
		return "[]" + element, ok && kind.Len == nil
	}
	return "", false
}

func sampleOf(written string) string {
	if written == "string" {
		return `"id-1"`
	}
	return "*new(" + written + ")"
}
