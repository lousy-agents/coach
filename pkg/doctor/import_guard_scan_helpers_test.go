package doctor_test

import (
	"go/ast"
	"path"
	"strconv"
)

// scanLibraryCode returns one line per rule the package files under root break: a non-Go source file, an import
// off its package's allowlist or outside the standard library, an import of osfs, a dot import that would hide a
// banned use, a banned selector, or a call to print or println (AC-1.2, AC-1.6, AC-9.5).
func scanLibraryCode(root string) []string {
	walk := walkSources(root, false)
	violations := walk.foreign
	sentinels := packageSentinels(walk.sources)
	for _, source := range walk.sources {
		source.sentinels = sentinels[path.Dir(source.rel)]
		violations = append(violations, sourceViolations(source)...)
	}
	return violations
}

func sourceViolations(source goSource) []string {
	inOSFS := inOSFSPackage(source.rel)
	localNames := map[string]string{}
	var violations []string
	for _, spec := range source.file.Imports {
		p := importPath(spec)
		localNames[importLocalName(spec, p)] = p
		violations = append(violations, importViolations(source.rel, spec, inOSFS)...)
	}
	violations = append(violations, useViolations(source, localNames, inOSFS)...)
	if inOSFS {
		violations = append(violations, openRootViolations(source, localNames)...)
	} else {
		violations = append(violations, hostDataViolations(source, localNames)...)
	}
	return violations
}

func importViolations(rel string, spec *ast.ImportSpec, inOSFS bool) []string {
	p := importPath(spec)
	switch {
	case isOSFSPackage(p) && !inOSFS:
		return []string{rel + " imports " + strconv.Quote(p) + ", which only callers may import"}
	case isUnscannedLibraryPackage(p):
		return []string{rel + " imports " + strconv.Quote(p) + ", whose directory the guard does not scan"}
	case isLibraryPackage(p):
		return nil
	case mayImportModule(rel, p), mayNameTime(rel, p):
		return hiddenUses(rel, spec, p)
	case !isStandardLibrary(p):
		return []string{rel + " imports " + strconv.Quote(p) + ", which is not in the standard library"}
	case !allowlistFor(inOSFS)[p]:
		return []string{rel + " imports " + strconv.Quote(p) + ", which is not on its package's standard-library allowlist"}
	case bannedSelectors[p] != nil:
		return hiddenUses(rel, spec, p)
	}
	return nil
}

func hiddenUses(rel string, spec *ast.ImportSpec, importPath string) []string {
	if spec.Name == nil || spec.Name.Name != "." {
		return nil
	}
	return []string{rel + " dot-imports " + strconv.Quote(importPath) + ", which would hide a banned use"}
}

func useViolations(source goSource, localNames map[string]string, inOSFS bool) []string {
	var violations []string
	ast.Inspect(source.file, func(n ast.Node) bool {
		if use, banned := bannedUse(n, localNames, inOSFS); banned {
			violations = append(violations, source.rel+" uses "+use)
		}
		return true
	})
	return violations
}

func bannedUse(n ast.Node, localNames map[string]string, inOSFS bool) (string, bool) {
	switch node := n.(type) {
	case *ast.CallExpr:
		builtin, ok := ast.Unparen(node.Fun).(*ast.Ident)
		return builtinName(builtin), ok && outputBuiltins[builtin.Name]
	case *ast.SelectorExpr:
		return bannedSelector(node, localNames, inOSFS)
	}
	return "", false
}

func builtinName(ident *ast.Ident) string {
	if ident == nil {
		return ""
	}
	return ident.Name
}

func bannedSelector(selector *ast.SelectorExpr, localNames map[string]string, inOSFS bool) (string, bool) {
	pkg, name := selectorPackage(selector, localNames), selector.Sel.Name
	if bannedSelectors[pkg][name] {
		return pkg + "." + name, true
	}
	if allowed := onlySelectors[pkg]; !inOSFS && allowed != nil && !allowed[name] {
		return pkg + "." + name + ", which the library may not use", true
	}
	if inOSFS && !osfsMaySelect(pkg, name) {
		return pkg + "." + name + ", which osfs may not use", true
	}
	return "", false
}

// selectorPackage is the import path a selector's receiver names, or "" when the receiver is a value.
func selectorPackage(selector *ast.SelectorExpr, localNames map[string]string) string {
	if receiver, ok := selector.X.(*ast.Ident); ok {
		return localNames[receiver.Name]
	}
	return ""
}
