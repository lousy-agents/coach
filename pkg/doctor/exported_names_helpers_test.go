package doctor_test

import (
	"go/ast"
	"strings"
)

// unlistedExports returns "<package> <name>" for every exported top-level identifier or method in the package files
// under root that its own package's section of policy does not name. No other module can import what an internal folder
// holds, so nothing there is public. A section starts at a "### `<import path>`"
// heading (DR-19).
func unlistedExports(root, policy string) []string {
	var unlisted []string
	for _, source := range goSources(root, false) {
		if !strings.HasPrefix(source.rel, "internal/") {
			unlisted = append(unlisted, unlistedIn(source, policy)...)
		}
	}
	return unlisted
}

func unlistedIn(source goSource, policy string) []string {
	pkg := policyPackageName(packageDir(source))
	listed := policyListedNames(policy, pkg)
	var unlisted []string
	for _, name := range exportedNamesIn(source.file) {
		if !listed[name] {
			unlisted = append(unlisted, pkg+" "+name)
		}
	}
	return unlisted
}

func exportedNamesIn(file *ast.File) []string {
	var names []string
	for _, decl := range file.Decls {
		names = append(names, declNames(decl)...)
	}
	var exported []string
	for _, name := range names {
		if ast.IsExported(name) {
			exported = append(exported, name)
		}
	}
	return exported
}

func declNames(decl ast.Decl) []string {
	if fn, ok := decl.(*ast.FuncDecl); ok {
		return []string{fn.Name.Name}
	}
	var names []string
	for _, spec := range decl.(*ast.GenDecl).Specs {
		names = append(names, specNames(spec)...)
	}
	return names
}

func specNames(spec ast.Spec) []string {
	switch s := spec.(type) {
	case *ast.TypeSpec:
		return []string{s.Name.Name}
	case *ast.ValueSpec:
		var names []string
		for _, name := range s.Names {
			names = append(names, name.Name)
		}
		return names
	}
	return nil
}
