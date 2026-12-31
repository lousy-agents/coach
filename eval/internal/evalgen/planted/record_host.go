package planted

import (
	"go/ast"
	"strings"
	"text/template"
)

// recordHost is an exported struct with two exported string fields, in a package that a test can import. The
// file-local classes add a function on such a record.
type recordHost struct {
	Import, Package, Record string
	// ID is the field named ID, or else the first text field. Text is the first other one.
	ID, Text string
	// Name is the function the draft adds.
	Name string
	dir  string
}

func (in survey) recordHosts() []recordHost {
	hosts := []recordHost{}
	for _, pkg := range in.importable() {
		for _, file := range pkg.files {
			for _, record := range exportedStructs(file) {
				texts := textFields(record.Type.(*ast.StructType))
				if len(texts) < 2 {
					continue
				}
				hosts = append(hosts, recordHost{Import: in.importPath(pkg), Package: pkg.name, Record: record.Name.Name, ID: texts[0], Text: texts[1], dir: pkg.dir})
			}
		}
	}
	return hosts
}

func exportedStructs(file *ast.File) []*ast.TypeSpec {
	found := []*ast.TypeSpec{}
	for _, declaration := range file.Decls {
		types, ok := declaration.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, spec := range types.Specs {
			named, ok := spec.(*ast.TypeSpec)
			if !ok || !named.Name.IsExported() || named.TypeParams != nil {
				continue
			}
			if _, ok := named.Type.(*ast.StructType); ok {
				found = append(found, named)
			}
		}
	}
	return found
}

// textFields lists the exported string fields, the one named ID first.
func textFields(record *ast.StructType) []string {
	names := []string{}
	for _, field := range record.Fields.List {
		if kind, ok := field.Type.(*ast.Ident); !ok || kind.Name != "string" {
			continue
		}
		for _, name := range field.Names {
			switch {
			case name.Name == "ID":
				names = append([]string{name.Name}, names...)
			case name.IsExported():
				names = append(names, name.Name)
			}
		}
	}
	return names
}

// recordFunction is a file-local class's code: a function on a record, its visible test and its proof, if it has one.
type recordFunction struct {
	names               []string
	code, visible, test *template.Template
}

func (f recordFunction) drafts(in survey) []draft {
	drafts := []draft{}
	for _, host := range in.recordHosts() {
		for _, name := range f.names {
			host.Name = name
			code := addition{dir: host.dir, file: strings.ToLower(name) + ".go", declares: []string{name}, source: f.code}
			drafts = append(drafts, draft{
				additions: []addition{code, {dir: host.dir, file: strings.ToLower(name) + "_test.go", declares: []string{"Test" + name}, source: f.visible}},
				data:      host, proof: f.test, path: code.path(), symbol: name,
			})
		}
	}
	return drafts
}
