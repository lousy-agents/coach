package doctor_test

import (
	"go/ast"
	"strconv"
)

// hostValueSelectors are methods that can return host data whatever FS they are called on: a FileInfo's Sys holds the
// owner's user and group ids, its ModTime is in the machine's time zone, and an error's text, or the error it wraps,
// can hold the host path os.DirFS puts in a *fs.PathError (DR-3).
var hostValueSelectors = map[string]bool{"Sys": true, "ModTime": true, "Error": true, "Unwrap": true}

// hostPackageSelectors reach the Path of an error an FS returned, which some FSes fill with an absolute host path, or
// write a FileInfo or an error whole: FormatFileInfo writes the local-time ModTime, and encoding/json encodes every
// exported field it finds.
var hostPackageSelectors = map[string]map[string]bool{
	"errors":        {"As": true, "AsType": true},
	"io/fs":         {"PathError": true, "FormatFileInfo": true, "FormatDirEntry": true},
	"encoding/json": {"Marshal": true, "MarshalIndent": true, "NewEncoder": true},
}

// fsInterfaces are the io/fs interface types a library file may type-assert to. Anything else, such as an interface
// with a Name method, could reach an *os.File's host path through os.DirFS.
var fsInterfaces = map[string]bool{
	"FS": true, "File": true, "DirEntry": true, "FileInfo": true, "ReadDirFile": true, "ReadDirFS": true,
	"ReadFileFS": true, "ReadLinkFS": true, "StatFS": true, "SubFS": true, "GlobFS": true,
}

// predeclaredTypes are the predeclared types a type assertion may name; none of them has a method that reaches the
// host.
var predeclaredTypes = map[string]bool{
	"any": true, "bool": true, "byte": true, "complex64": true, "complex128": true, "error": true, "float32": true,
	"float64": true, "int": true, "int8": true, "int16": true, "int32": true, "int64": true, "rune": true,
	"string": true, "uint": true, "uint8": true, "uint16": true, "uint32": true, "uint64": true, "uintptr": true,
}

const hostDataSuffix = ", which could reach host data"

// hostDataViolations reports, in a library file outside osfs, each use that could carry a host path, owner or local
// time from the caller's FS into a report (DR-3, DR-4).
func hostDataViolations(source goSource, localNames map[string]string) []string {
	violations := hostDotImports(source)
	ast.Inspect(source.file, func(n ast.Node) bool {
		for _, use := range hostDataUses(n, localNames) {
			violations = append(violations, source.rel+" "+use+hostDataSuffix)
		}
		return true
	})
	for _, use := range formatterUses(source, localNames) {
		violations = append(violations, source.rel+" "+use+hostDataSuffix)
	}
	return violations
}

func hostDataUses(n ast.Node, localNames map[string]string) []string {
	switch node := n.(type) {
	case *ast.SelectorExpr:
		return hostSelectorUse(node, localNames)
	case *ast.TypeAssertExpr:
		if node.Type != nil && !assertableType(node.Type, localNames) {
			return []string{assertionUse}
		}
	case *ast.TypeSwitchStmt:
		return typeSwitchUses(node, localNames)
	}
	return nil
}

const assertionUse = "type-asserts to a type outside io and io/fs's interfaces"

func hostSelectorUse(selector *ast.SelectorExpr, localNames map[string]string) []string {
	pkg, name := selectorPackage(selector, localNames), selector.Sel.Name
	switch {
	case pkg == "" && hostValueSelectors[name]:
		return []string{"uses ." + name}
	case hostPackageSelectors[pkg][name]:
		return []string{"uses " + pkg + "." + name}
	}
	return nil
}

// typeSwitchUses checks the types each case of a type switch names.
func typeSwitchUses(typeSwitch *ast.TypeSwitchStmt, localNames map[string]string) []string {
	var uses []string
	for _, stmt := range typeSwitch.Body.List {
		clause, _ := stmt.(*ast.CaseClause)
		uses = append(uses, caseTypeUses(clause, localNames)...)
	}
	return uses
}

// caseTypeUses checks one case's types; "case nil" names none.
func caseTypeUses(clause *ast.CaseClause, localNames map[string]string) []string {
	var uses []string
	for _, expr := range clause.List {
		if !isNilIdent(expr) && !assertableType(expr, localNames) {
			uses = append(uses, assertionUse)
		}
	}
	return uses
}

func isNilIdent(expr ast.Expr) bool {
	ident, ok := expr.(*ast.Ident)
	return ok && ident.Name == "nil"
}

func assertableType(expr ast.Expr, localNames map[string]string) bool {
	switch typ := expr.(type) {
	case *ast.Ident:
		return predeclaredTypes[typ.Name]
	case *ast.SelectorExpr:
		pkg := selectorPackage(typ, localNames)
		return pkg == "io" || (pkg == "io/fs" && fsInterfaces[typ.Sel.Name])
	}
	return false
}

// hostDotImports reports a dot import of a package with a selector above: a bare As or FormatFileInfo would hide from
// the check that looks for its package's name.
func hostDotImports(source goSource) []string {
	var violations []string
	for _, spec := range source.file.Imports {
		p := importPath(spec)
		if spec.Name != nil && spec.Name.Name == "." && hostPackageSelectors[p] != nil {
			violations = append(violations, source.rel+" dot-imports "+strconv.Quote(p)+hostDataSuffix)
		}
	}
	return violations
}
