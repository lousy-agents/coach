package projectmodel_test

import (
	"context"
	"strings"
	"testing/fstest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/projectmodel"
)

// literalArgumentGoMod requires only what imports names, so the module is tidy: errgroup from the module cache, and a
// transaction wrapper from a module beside the root, outside it.
func literalArgumentGoMod(imports string) (goMod, goSum string) {
	goMod = "module example.com/lit\n\ngo 1.26.0\n"
	if strings.Contains(imports, "golang.org/x/sync") {
		goMod += "\nrequire golang.org/x/sync v0.25.0\n"
		goSum = "golang.org/x/sync v0.25.0 h1:dJnifr0nMV8/SBnBvdo4eSGGnrc3O4FFx6IqvtLcmRs=\ngolang.org/x/sync v0.25.0/go.mod h1:sUUOizhqBxiL6pEWpqNLUiaJn1ShEbZ6BBqskPbjZm0=\n"
	}
	if strings.Contains(imports, "example.com/txlib") {
		goMod += "\nrequire example.com/txlib v0.0.0\n\nreplace example.com/txlib => ../lib/txlib\n"
	}
	return goMod, goSum
}

const literalArgumentTxLib = `package txlib

import "database/sql"

// WithTx runs fn in a transaction, the way a third-party helper would.
func WithTx(db *sql.DB, fn func(*sql.Tx) error) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	return fn(tx)
}
`

const literalArgumentStore = `package repo

import "database/sql"

type Store struct{ DB *sql.DB }

func (s Store) Find(id string) { s.DB.Query("SELECT 1", id) }
`

func literalArgumentHandler(imports, body string) string {
	return `package lit

import (
	"net/http"
` + imports + `
	"example.com/lit/repo"
	"example.com/lit/service"
)

var _ = repo.Store{}

func Handler(w http.ResponseWriter, r *http.Request) {
	store := repo.Store{}
	_ = store
` + body + `
	service.Unused()
}

func helper(store repo.Store) { store.Find("1") }

func setup() { repo.Store{}.Find("1") }

var kept func()

func keep(f func()) { kept = f }

var _, _, _ = helper, setup, keep
`
}

func searchLiteralArguments(imports, body string) projectmodel.LayerBypassResult {
	goMod, goSum := literalArgumentGoMod(imports)
	snapshot := fstest.MapFS{
		"app/go.mod":             {Data: []byte(goMod)},
		"app/go.sum":             {Data: []byte(goSum)},
		"app/handler.go":         {Data: []byte(literalArgumentHandler(imports, body))},
		"app/repo/repo.go":       {Data: []byte(literalArgumentStore)},
		"app/service/service.go": {Data: []byte("package service\n\nfunc Unused() {}\n")},
		"lib/txlib/go.mod":       {Data: []byte("module example.com/txlib\n\ngo 1.25\n")},
		"lib/txlib/txlib.go":     {Data: []byte(literalArgumentTxLib)},
	}
	result, err := projectmodel.BuildGoLayerBypass(context.Background(), snapshot, projectmodel.LayerBypassOptions{
		RequiredLayer: projectmodel.BypassLayer{Name: "service", Prefixes: []string{"app/service"}},
		Roots:         []string{"app"},
	})
	Expect(err).NotTo(HaveOccurred())
	return result
}

var _ = Describe("a function literal a Go handler hands to code outside the roots is followed as called there (#1232)", func() {
	DescribeTable("the search reports the witness through the literal, on a complete call graph",
		func(imports, body, sink string, through []string) {
			result := searchLiteralArguments(imports, body)

			Expect(result.Coverage.Complete).To(BeTrue(), "got %+v", result.Coverage.Diagnostics)
			Expect(result.Witnesses).To(HaveLen(1), "got witnesses %+v, diagnostics %+v", result.Witnesses, result.Coverage.Diagnostics)
			want := append(append([]string{"example.com/lit.Handler"}, through...), sink)
			Expect(witnessNodeIDs(result.Witnesses[0])).To(Equal(want))
		},
		Entry("errgroup.Go",
			"\t\"golang.org/x/sync/errgroup\"\n", "\tvar g errgroup.Group\n\tg.Go(func() error { store.Find(\"1\"); return nil })\n\t_ = g.Wait()",
			"(*database/sql.DB).Query", []string{"example.com/lit.Handler$1", "(example.com/lit/repo.Store).Find"}),
		Entry("sync.Once.Do",
			"\t\"sync\"\n", "\tvar once sync.Once\n\tonce.Do(func() { store.Find(\"1\") })",
			"(*database/sql.DB).Query", []string{"example.com/lit.Handler$1", "(example.com/lit/repo.Store).Find"}),
		Entry("a transaction wrapper from another module",
			"\t\"database/sql\"\n\t\"example.com/txlib\"\n", "\tvar db *sql.DB\n\t_ = txlib.WithTx(db, func(tx *sql.Tx) error { _, err := tx.Exec(\"DELETE\"); return err })",
			"(*database/sql.Tx).Exec", []string{"example.com/lit.Handler$1"}),
		Entry("a literal that calls a helper reaching the sink",
			"\t\"sync\"\n", "\tvar once sync.Once\n\tonce.Do(func() { helper(store) })",
			"(*database/sql.DB).Query", []string{"example.com/lit.Handler$1", "example.com/lit.helper", "(example.com/lit/repo.Store).Find"}),
	)

	It("does not follow a named function handed outside the roots, only a literal", func() {
		result := searchLiteralArguments("\t\"sync\"\n", "\tvar once sync.Once\n\tonce.Do(setup)")

		Expect(result.Witnesses).To(BeEmpty(), "got %+v", result.Witnesses)
	})

	It("does not take a literal handed to a function in the roots for a call, since that function's own calls are walked", func() {
		result := searchLiteralArguments("", "\tkeep(func() { store.Find(\"1\") })")

		Expect(result.Witnesses).To(BeEmpty(), "keep stores the literal and never calls it, got %+v", result.Witnesses)
	})

	It("keeps the named bound for a call through a function value inside a literal handed outside the roots, with no all-clear", func() {
		body := "\tvar once sync.Once\n\ttype deps struct{ find func(string) }\n\td := deps{find: store.Find}\n\tonce.Do(func() { d.find(\"1\") })"
		result := searchLiteralArguments("\t\"sync\"\n", body)

		Expect(result.Witnesses).To(BeEmpty(), "the search does not follow the func field, got %+v", result.Witnesses)
		Expect(result.Coverage.Complete).To(BeTrue(), "got %+v", result.Coverage.Diagnostics)
		Expect(result.Coverage.Diagnostics).To(ContainElement(And(
			HaveField("Code", projectmodel.DiagLayerBypassFunctionValueNotFollowed),
			HaveField("Path", "app/"+sitePath(literalArgumentHandler("\t\"sync\"\n", body), `d.find("1")`)),
			HaveField("Message", And(ContainSubstring("example.com/lit.Handler$1"), ContainSubstring("reached from example.com/lit.Handler"))),
		)), "got %+v", result.Coverage.Diagnostics)
	})

	It("reports nothing for a literal that reaches no sink, such as a sort.Slice comparator", func() {
		result := searchLiteralArguments("\t\"sort\"\n", "\tids := []string{\"b\", \"a\"}\n\tsort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })")

		Expect(result.Coverage.Complete).To(BeTrue(), "got %+v", result.Coverage.Diagnostics)
		Expect(result.Witnesses).To(BeEmpty(), "got %+v", result.Witnesses)
	})
})
