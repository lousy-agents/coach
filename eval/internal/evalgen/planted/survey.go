package planted

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"path"
	"slices"
	"strconv"
	"strings"
)

// survey is what the classes need to know about a tree: its packages and its layer policy.
type survey struct {
	tree     map[string][]byte
	module   string
	packages map[string]*goPackage
	policy   layerPolicy
}

// goPackage is one package directory. Its files are the ones that are not tests; declared also has the names of tests.
type goPackage struct {
	dir, name string
	files     []*ast.File
	declared  map[string]bool
	imports   map[string]bool
	// aliases are the names of types that stand for another package's type.
	aliases map[string]bool
}

func surveyTree(tree map[string][]byte) (survey, error) {
	policy, err := readPolicy(tree)
	if err != nil {
		return survey{}, err
	}
	in := survey{tree: tree, module: modulePath(tree["go.mod"]), packages: map[string]*goPackage{}, policy: policy}
	for _, file := range slices.Sorted(maps.Keys(tree)) {
		if !strings.HasSuffix(file, ".go") || outsideModule(tree, path.Dir(file)) {
			continue
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), file, tree[file], parser.SkipObjectResolution)
		if err != nil {
			return survey{}, fmt.Errorf("the tree does not parse: %w", err)
		}
		in.add(file, parsed)
	}
	return in, nil
}

func (in survey) add(file string, parsed *ast.File) {
	dir := path.Dir(file)
	pkg := in.packages[dir]
	if pkg == nil {
		pkg = &goPackage{dir: dir, declared: map[string]bool{}, imports: map[string]bool{}, aliases: map[string]bool{}}
		in.packages[dir] = pkg
	}
	declareNames(parsed, pkg.declared)
	test := strings.HasSuffix(file, "_test.go")
	if !test || !strings.HasSuffix(parsed.Name.Name, "_test") {
		in.addImports(parsed, pkg.imports)
	}
	if test || !builds(file, in.tree[file]) {
		return
	}
	pkg.name = parsed.Name.Name
	declareAliases(parsed, pkg.aliases)
	pkg.files = append(pkg.files, parsed)
}

func (in survey) addImports(file *ast.File, dirs map[string]bool) {
	for _, spec := range file.Imports {
		if dir, ok := in.dirOf(spec); ok {
			dirs[dir] = true
		}
	}
}

// dirOf is the directory of an imported package of this module.
func (in survey) dirOf(spec *ast.ImportSpec) (string, bool) {
	imported, _ := strconv.Unquote(spec.Path.Value)
	if imported == in.module {
		return ".", true
	}
	return strings.CutPrefix(imported, in.module+"/")
}

// importable lists the packages that a test at the root of the module can import, by directory.
func (in survey) importable() []*goPackage {
	found := []*goPackage{}
	for _, dir := range slices.Sorted(maps.Keys(in.packages)) {
		pkg := in.packages[dir]
		if in.module != "" && len(pkg.files) > 0 && pkg.name != "main" && !strings.Contains(dir+"/", "/internal/") {
			found = append(found, pkg)
		}
	}
	return found
}

func (in survey) importPath(pkg *goPackage) string { return path.Join(in.module, pkg.dir) }

// reaches is true when from is to, or imports it directly or through other packages of the tree.
func (in survey) reaches(from, to string) bool {
	seen, waiting := map[string]bool{}, []string{from}
	for len(waiting) > 0 {
		dir := waiting[0]
		waiting = waiting[1:]
		if dir == to {
			return true
		}
		if pkg := in.packages[dir]; pkg != nil && !seen[dir] {
			waiting = append(waiting, slices.Collect(maps.Keys(pkg.imports))...)
		}
		seen[dir] = true
	}
	return false
}
