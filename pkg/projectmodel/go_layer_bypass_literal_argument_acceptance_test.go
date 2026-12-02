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

var registered []func()

// Register stores f to run later, Never drops it, and OnError runs it only when err is not nil.
func Register(f func()) { registered = append(registered, f) }

func Never(f func()) {}

func OnError(err error, f func()) {
	if err != nil {
		f()
	}
}
`

const literalArgumentStore = `package repo

import "database/sql"

type Store struct{ DB *sql.DB }

func (s Store) Find(id string) { s.DB.Query("SELECT 1", id) }

func (s Store) Flush() { s.Find("1") }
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

type keeper struct{}

func (keeper) Keep(f func()) { kept = f }

func (keeper) Run(f func()) { kept = f }

func keepAll[T any](f func()) { kept = f }

type runner interface{ Run(func()) }

var _, _, _, _, _ = helper, setup, keep, keeper{}, keepAll[int]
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
		Entry("a literal stored by code outside the roots to run later",
			"\t\"example.com/txlib\"\n", "\ttxlib.Register(func() { store.Find(\"1\") })",
			"(*database/sql.DB).Query", []string{"example.com/lit.Handler$1", "(example.com/lit/repo.Store).Find"}),
		Entry("a literal that code outside the roots drops without calling",
			"\t\"example.com/txlib\"\n", "\ttxlib.Never(func() { store.Find(\"1\") })",
			"(*database/sql.DB).Query", []string{"example.com/lit.Handler$1", "(example.com/lit/repo.Store).Find"}),
		Entry("a literal that code outside the roots calls only on a condition",
			"\t\"example.com/txlib\"\n", "\ttxlib.OnError(nil, func() { store.Find(\"1\") })",
			"(*database/sql.DB).Query", []string{"example.com/lit.Handler$1", "(example.com/lit/repo.Store).Find"}),
		Entry("time.AfterFunc",
			"\t\"time\"\n", "\ttime.AfterFunc(time.Second, func() { store.Find(\"1\") })",
			"(*database/sql.DB).Query", []string{"example.com/lit.Handler$1", "(example.com/lit/repo.Store).Find"}),
		Entry("sync.OnceFunc, whose result is never called",
			"\t\"sync\"\n", "\t_ = sync.OnceFunc(func() { store.Find(\"1\") })",
			"(*database/sql.DB).Query", []string{"example.com/lit.Handler$1", "(example.com/lit/repo.Store).Find"}),
		Entry("flag.Func",
			"\t\"flag\"\n", "\tflag.Func(\"n\", \"u\", func(string) error { store.Find(\"1\"); return nil })",
			"(*database/sql.DB).Query", []string{"example.com/lit.Handler$1", "(example.com/lit/repo.Store).Find"}),
		Entry("a method outside the roots reached through a bound method value",
			"\t\"sync\"\n", "\tvar once sync.Once\n\tdo := once.Do\n\tdo(func() { store.Find(\"1\") })",
			"(*database/sql.DB).Query", []string{"example.com/lit.Handler$1", "(example.com/lit/repo.Store).Find"}),
		Entry("a method outside the roots reached through a method expression",
			"\t\"sync\"\n", "\tvar once sync.Once\n\t(*sync.Once).Do(&once, func() { store.Find(\"1\") })",
			"(*database/sql.DB).Query", []string{"example.com/lit.Handler$1", "(example.com/lit/repo.Store).Find"}),
		Entry("a literal that calls a helper reaching the sink",
			"\t\"sync\"\n", "\tvar once sync.Once\n\tonce.Do(func() { helper(store) })",
			"(*database/sql.DB).Query", []string{"example.com/lit.Handler$1", "example.com/lit.helper", "(example.com/lit/repo.Store).Find"}),
	)

	DescribeTable("a literal handed to a call whose callee is in the roots, or not statically known, is not followed by this rule",
		func(imports, body string) {
			result := searchLiteralArguments(imports, body)

			Expect(result.Witnesses).To(BeEmpty(), "got %+v", result.Witnesses)
		},
		Entry("an interface call, which has no static callee", "", "\tvar x interface{ Run(func()) }\n\tx.Run(func() { store.Find(\"1\") })"),
		Entry("an interface method whose one implementation is in the roots", "", "\tvar rn runner = keeper{}\n\trn.Run(func() { store.Find(\"1\") })"),
		Entry("a method in the roots called through a method expression", "", "\tkeeper.Keep(keeper{}, func() { store.Find(\"1\") })"),
		Entry("a method in the roots called through a bound method value", "", "\tset := keeper{}.Keep\n\tset(func() { store.Find(\"1\") })"),
		Entry("a generic function in the roots", "", "\tkeepAll[int](func() { store.Find(\"1\") })"),
		Entry("a method value handed outside the roots", "\t\"sync\"\n", "\tvar once sync.Once\n\tonce.Do(store.Flush)"),
	)

	It("keeps a single finding, sourced at the literal, when a handler registers a literal that is itself a route handler", func() {
		result := searchLiteralArguments("", "\thttp.HandleFunc(\"/x\", func(w http.ResponseWriter, r *http.Request) { store.Find(\"1\") })")

		Expect(result.Witnesses).To(ConsistOf(HaveField("Source", "example.com/lit.Handler$1")),
			"the outer handler registers the literal and never runs it, got %+v", result.Witnesses)
	})

	It("follows a literal handed outside the roots in a root that imports no net/http, where nothing is a route handler", func() {
		snapshot := fstest.MapFS{
			"go.mod": {Data: []byte("module example.com/nohttp\n\ngo 1.25\n")},
			"run.go": {Data: []byte("package nohttp\n\nimport \"sync\"\n\nvar once sync.Once\n\nfunc Run() { once.Do(func() { work() }) }\n\nfunc work() {}\n")},
		}
		result, err := projectmodel.BuildGoCallGraph(context.Background(), snapshot, projectmodel.CallGraphOptions{})
		Expect(err).NotTo(HaveOccurred())

		Expect(result.CallFacts).To(ContainElement(projectmodel.CallFact{From: "example.com/nohttp.Run", To: "example.com/nohttp.Run$1"}), "got %+v", result.CallFacts)
	})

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
