package planted

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"go/format"
	"go/parser"
	"go/token"
	"path"
	"slices"
	"strings"
	"text/template"

	"github.com/lousy-agents/coach/eval/internal/evalmanifest"
)

// draft is one way to plant a problem: the files it adds, and where the problem is among them.
type draft struct {
	additions []addition
	data      any
	proof     *template.Template
	// path and symbol are the file and the function that hold the problem.
	path, symbol string
	// wrongImport is the import that is itself the problem, or empty.
	wrongImport string
}

// addition is one file a draft adds, and the names it declares in the package it joins.
type addition struct {
	dir, file string
	declares  []string
	source    *template.Template
	// shared marks a helper that several problems may bring. It is the same in both versions, and it joins a tree that
	// already holds it.
	shared bool
}

func (a addition) path() string { return path.Join(a.dir, a.file) }

// fits is false when the problem's function or its import is used, a file of the tree would be replaced, or a package would declare a
// name twice.
func (d draft) fits(in survey, used usedPlaces) bool {
	if used.functions[placeKey(d.path, d.symbol)] || used.imports[placeKey(d.path, d.wrongImport)] {
		return false
	}
	for _, added := range d.additions {
		if existing, exists := in.tree[added.path()]; exists {
			if added.shared && bytes.Equal(existing, d.rendered(added, false)) {
				continue
			}
			return false
		}
		for _, name := range slices.Concat(added.declares, d.importedNames(added)) {
			if in.packages[added.dir].declared[name] {
				return false
			}
		}
	}
	return true
}

// usedPlaces are the functions and the wrong imports of the problems that a task already has. A second wrong import of
// one package by another would read as the first problem again.
type usedPlaces struct{ functions, imports map[string]bool }

func placesOf(sites []evalmanifest.Site) usedPlaces {
	used := usedPlaces{functions: map[string]bool{}, imports: map[string]bool{}}
	for _, site := range sites {
		switch site.Kind {
		case evalmanifest.FunctionSite:
			used.functions[placeKey(site.Path, site.Symbol)] = true
		case evalmanifest.ImportSite:
			used.imports[placeKey(site.Path, site.Symbol)] = true
		}
	}
	return used
}

// placeKey names a function or an import by its package, so it is the same in whichever file it stands.
func placeKey(file, symbol string) string { return path.Dir(file) + "." + symbol }

func (d draft) version(withProblem bool) map[string][]byte {
	files := map[string][]byte{}
	for _, added := range d.additions {
		files[added.path()] = d.rendered(added, withProblem)
	}
	return files
}

// rendered is one file of the draft. A template asks for the problem through its "problem" function.
func (d draft) rendered(added addition, withProblem bool) []byte {
	source := template.Must(added.source.Clone()).Funcs(template.FuncMap{"problem": func() bool { return withProblem }})
	return render(source, d.data)
}

// importedNames are the names under which either version of the file imports its packages.
func (d draft) importedNames(added addition) []string {
	names := []string{}
	for _, withProblem := range []bool{true, false} {
		parsed, err := parser.ParseFile(token.NewFileSet(), added.path(), d.rendered(added, withProblem), parser.ImportsOnly)
		if err != nil {
			panic("planted: " + err.Error())
		}
		for _, spec := range parsed.Imports {
			if spec.Name != nil {
				names = append(names, spec.Name.Name)
				continue
			}
			names = append(names, path.Base(strings.Trim(spec.Path.Value, `"`)))
		}
	}
	return names
}

func source(text string) *template.Template {
	return template.Must(template.New("").Funcs(template.FuncMap{"problem": func() bool { return false }}).Parse(text))
}

func render(from *template.Template, data any) []byte {
	var out bytes.Buffer
	if err := from.Execute(&out, data); err != nil {
		panic("planted: " + err.Error())
	}
	formatted, err := format.Source(out.Bytes())
	if err != nil {
		panic("planted: the source does not parse: " + err.Error() + "\n" + out.String())
	}
	return formatted
}

// chosen draws from a hash, so that a choice depends on no library's random stream.
func chosen(class string, seed int64, count int) int {
	sum := sha256.Sum256(fmt.Appendf(nil, "%s|%d", class, seed))
	return int(binary.BigEndian.Uint64(sum[:8]) % uint64(count))
}
