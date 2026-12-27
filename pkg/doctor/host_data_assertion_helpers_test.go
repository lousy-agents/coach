package doctor_test

import "go/ast"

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

const assertionUse = "type-asserts to a type outside io and io/fs's interfaces"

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
	case *ast.InterfaceType:
		return onlyBoolMethods(typ) || onlyOwnMethods(typ)
	}
	return false
}

// onlyOwnMethods reports an inline interface whose methods all start with a small letter, which only a type of the same
// package has.
func onlyOwnMethods(typ *ast.InterfaceType) bool {
	for _, field := range typ.Methods.List {
		if len(field.Names) != 1 || field.Names[0].IsExported() {
			return false
		}
	}
	return len(typ.Methods.List) > 0
}

// onlyBoolMethods reports an inline interface whose methods take nothing and return one bool, as a rule's FileLocal
// does: a bool carries no host data, and a method with no parameters cannot be handed a callback to pass data to.
func onlyBoolMethods(typ *ast.InterfaceType) bool {
	for _, field := range typ.Methods.List {
		method, isMethod := field.Type.(*ast.FuncType)
		if !isMethod || len(field.Names) != 1 || method.Params.NumFields() != 0 || method.Results.NumFields() != 1 {
			return false
		}
		result, isIdent := method.Results.List[0].Type.(*ast.Ident)
		if !isIdent || result.Name != "bool" {
			return false
		}
	}
	return true
}
