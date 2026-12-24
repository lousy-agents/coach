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
