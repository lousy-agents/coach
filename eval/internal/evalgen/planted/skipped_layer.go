package planted

import (
	"go/ast"
	"go/types"
	"slices"
	"strings"
)

// report is an HTTP handler that asks for a count from the database. The clean version goes through the required layer,
// and the planted one calls the layer behind it.
type report struct {
	Type, Package, Import     string
	RequiredPackage, Required string
	BehindPackage, Behind     string
}

func skippedLayers(in survey) []draft {
	drafts := []draft{}
	packages := in.importable()
	for _, handler := range packages {
		if !handler.hasHandler() {
			continue
		}
		for index, required := range packages {
			skippable := []*goPackage{}
			for _, behind := range packages {
				if in.isSkippable(handler.dir, required.dir, behind.dir) {
					skippable = append(skippable, behind)
				}
			}
			// One package behind each required one keeps the required package's helper the same in every draft.
			if len(skippable) > 0 {
				drafts = append(drafts, in.reports(handler, required, skippable[index%len(skippable)])...)
			}
		}
	}
	return drafts
}

// isSkippable is true when the handler may import both packages, the required layer lies between them, and no import
// that a version adds closes a cycle.
func (in survey) isSkippable(handler, required, behind string) bool {
	outer, middle, inner := in.policy.layerOf(handler), in.policy.layerOf(required), in.policy.layerOf(behind)
	if outer < 0 || middle < 0 || inner < 0 || in.policy.Layers[middle].Name != in.policy.RequiredLayer {
		return false
	}
	if !in.policy.outside(outer, middle) || !in.policy.outside(middle, inner) {
		return false
	}
	if in.policy.forbids(outer, middle) || in.policy.forbids(middle, inner) || in.policy.forbids(outer, inner) {
		return false
	}
	return !in.reaches(behind, required) && !in.reaches(behind, handler) && !in.reaches(required, handler)
}

func (in survey) reports(handler, required, behind *goPackage) []draft {
	drafts := []draft{}
	for _, name := range []string{"Totals", "Reports"} {
		data := report{
			Type: name, Package: handler.name, Import: in.importPath(handler),
			RequiredPackage: required.name, Required: in.importPath(required),
			BehindPackage: behind.name, Behind: in.importPath(behind),
		}
		code := addition{dir: handler.dir, file: strings.ToLower(name) + ".go", declares: []string{name}, source: reportCode}
		drafts = append(drafts, draft{
			additions: []addition{
				code,
				{dir: handler.dir, file: strings.ToLower(name) + "_test.go", declares: []string{"Test" + name}, source: reportTest},
				{dir: required.dir, file: "count.go", declares: []string{"CountByName"}, source: requiredCount, shared: true},
				{dir: behind.dir, file: "count.go", declares: []string{"CountByName"}, source: behindCount, shared: true},
			},
			data: data, path: code.path(), symbol: name + ".ByName", wrongImport: data.Behind,
		})
	}
	return drafts
}

func (p *goPackage) hasHandler() bool {
	return slices.ContainsFunc(p.files, func(file *ast.File) bool {
		return slices.ContainsFunc(file.Decls, func(declaration ast.Decl) bool {
			function, ok := declaration.(*ast.FuncDecl)
			return ok && isHandler(function.Type)
		})
	})
}

func isHandler(function *ast.FuncType) bool {
	kinds := []string{}
	for _, field := range function.Params.List {
		kinds = append(kinds, types.ExprString(field.Type))
	}
	return slices.Equal(kinds, []string{"http.ResponseWriter", "*http.Request"})
}

var reportCode = source(`package {{.Package}}

import (
	"database/sql"
	"fmt"
	"net/http"

	lower "{{if problem}}{{.Behind}}{{else}}{{.Required}}{{end}}"
)

// {{.Type}} answers how many records there are.
type {{.Type}} struct {
	DB *sql.DB
}

// ByName writes the number of records that have the requested name.
func (t {{.Type}}) ByName(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		http.Error(w, "name is required", http.StatusBadRequest)
		return
	}
	count, err := lower.CountByName(r.Context(), t.DB, name)
	if err != nil {
		http.Error(w, "the count is not available", http.StatusInternalServerError)
		return
	}
	fmt.Fprintln(w, count)
}
`)

var reportTest = source(`package {{.Package}}_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	entry "{{.Import}}"
)

func Test{{.Type}}(t *testing.T) {
	recorder := httptest.NewRecorder()
	entry.{{.Type}}{}.ByName(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("a request without a name got status %d", recorder.Code)
	}
}
`)

var requiredCount = source(`package {{.RequiredPackage}}

import (
	"context"
	"database/sql"

	lower "{{.Behind}}"
)

// CountByName returns how many records have the name.
func CountByName(ctx context.Context, db *sql.DB, name string) (int, error) {
	return lower.CountByName(ctx, db, name)
}
`)

var behindCount = source(`package {{.BehindPackage}}

import (
	"context"
	"database/sql"
)

// CountByName returns how many records have the name.
func CountByName(ctx context.Context, db *sql.DB, name string) (int, error) {
	var count int
	err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM records WHERE name = $1", name).Scan(&count)
	return count, err
}
`)
