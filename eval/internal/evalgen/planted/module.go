package planted

import (
	"go/ast"
	"path"
	"strings"
)

func modulePath(goMod []byte) string {
	for line := range strings.Lines(string(goMod)) {
		if fields := strings.Fields(line); len(fields) >= 2 && fields[0] == "module" {
			return strings.Trim(fields[1], `"`)
		}
	}
	return ""
}

// outsideModule is true for a directory that the go command leaves out of the root module.
func outsideModule(tree map[string][]byte, dir string) bool {
	for ; dir != "."; dir = path.Dir(dir) {
		name := path.Base(dir)
		if name == "vendor" || name == "testdata" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
			return true
		}
		if _, nested := tree[dir+"/go.mod"]; nested {
			return true
		}
	}
	return false
}

func declareNames(file *ast.File, declared map[string]bool) {
	for _, declaration := range file.Decls {
		switch declaration := declaration.(type) {
		case *ast.FuncDecl:
			if declaration.Recv == nil {
				declared[declaration.Name.Name] = true
			}
		case *ast.GenDecl:
			for _, spec := range declaration.Specs {
				declareSpec(spec, declared)
			}
		}
	}
}

func declareSpec(spec ast.Spec, declared map[string]bool) {
	switch spec := spec.(type) {
	case *ast.TypeSpec:
		declared[spec.Name.Name] = true
	case *ast.ValueSpec:
		for _, name := range spec.Names {
			declared[name.Name] = true
		}
	}
}
