package projectmodel_test

import (
	"context"
	"testing/fstest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/projectmodel"
)

const sinkRegistryRepo = `package repo

import (
	"context"
	"database/sql"
)

type Execer interface {
	Exec(query string, args ...any) (sql.Result, error)
}

type ContextExecer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

type Querier interface {
	Query(query string, args ...any) (*sql.Rows, error)
}

type ContextQuerier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

type RowQuerier interface {
	QueryRow(query string, args ...any) *sql.Row
}

type ContextRowQuerier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

type memory struct{}

func (memory) Query(query string, args ...any) (*sql.Rows, error) { return nil, nil }

// NewMemory is the in-memory Querier a first-party test double would hand out.
func NewMemory() Querier { return memory{} }
`

func sinkRegistrySnapshot(handlerBody string, extra map[string]string) fstest.MapFS {
	snapshot := fstest.MapFS{
		"go.mod":       {Data: []byte("module example.com/registry\n\ngo 1.25\n")},
		"repo/repo.go": {Data: []byte(sinkRegistryRepo)},
		"handler.go": {Data: []byte(`package registry

import (
	"context"
	"database/sql"
	"net/http"

	"example.com/registry/repo"
	"example.com/registry/service"
)

var (
	_ = context.Background
	_ repo.Execer
)

func Handler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	_ = ctx
	var db *sql.DB
	var tx *sql.Tx
	var conn *sql.Conn
	_, _, _ = db, tx, conn
` + handlerBody + `
	service.Unused()
}
`)},
		"service/service.go": {Data: []byte("package service\n\nfunc Unused() {}\n")},
	}
	for path, contents := range extra {
		snapshot[path] = &fstest.MapFile{Data: []byte(contents)}
	}
	return snapshot
}

func searchSinkRegistry(handlerBody string, extra map[string]string) projectmodel.LayerBypassResult {
	result, err := projectmodel.BuildGoLayerBypass(context.Background(), sinkRegistrySnapshot(handlerBody, extra), projectmodel.LayerBypassOptions{
		RequiredLayer: projectmodel.BypassLayer{Name: "service", Prefixes: []string{"service"}},
	})
	Expect(err).NotTo(HaveOccurred())
	return result
}

var _ = Describe("The Go layer-bypass sink registry covers every database/sql type that has a pinned method's shape", func() {
	DescribeTable("a handler calling the method directly reports it as the sink",
		func(call, sink string) {
			result := searchSinkRegistry("	"+call, nil)

			Expect(result.Witnesses).To(ConsistOf(HaveField("Sink", sink)), "got %+v", result.Witnesses)
		},
		Entry("(*sql.Tx).Exec", `tx.Exec("DELETE")`, "(*database/sql.Tx).Exec"),
		Entry("(*sql.Tx).ExecContext", `tx.ExecContext(ctx, "DELETE")`, "(*database/sql.Tx).ExecContext"),
		Entry("(*sql.Tx).Query", `tx.Query("SELECT 1")`, "(*database/sql.Tx).Query"),
		Entry("(*sql.Tx).QueryContext", `tx.QueryContext(ctx, "SELECT 1")`, "(*database/sql.Tx).QueryContext"),
		Entry("(*sql.Conn).ExecContext", `conn.ExecContext(ctx, "DELETE")`, "(*database/sql.Conn).ExecContext"),
		Entry("(*sql.Conn).QueryContext", `conn.QueryContext(ctx, "SELECT 1")`, "(*database/sql.Conn).QueryContext"),
		Entry("(*sql.DB).Query, the control", `db.Query("SELECT 1")`, "(*database/sql.DB).Query"),
		Entry("(*sql.DB).QueryRow", `db.QueryRow("SELECT 1")`, "(*database/sql.DB).QueryRow"),
		Entry("(*sql.DB).QueryRowContext", `db.QueryRowContext(ctx, "SELECT 1")`, "(*database/sql.DB).QueryRowContext"),
		Entry("(*sql.Tx).QueryRow", `tx.QueryRow("SELECT 1")`, "(*database/sql.Tx).QueryRow"),
		Entry("(*sql.Tx).QueryRowContext", `tx.QueryRowContext(ctx, "SELECT 1")`, "(*database/sql.Tx).QueryRowContext"),
		Entry("(*sql.Conn).QueryRowContext", `conn.QueryRowContext(ctx, "SELECT 1")`, "(*database/sql.Conn).QueryRowContext"),
	)

	DescribeTable("an interface declaring the pinned method, implemented only by pinned sinks, is the sink, with every implementation named",
		func(call, sink string, implementations []string) {
			result := searchSinkRegistry("	"+call, nil)

			Expect(result.Witnesses).To(HaveLen(1), "got %+v, diagnostics %+v", result.Witnesses, result.Coverage.Diagnostics)
			witness := result.Witnesses[0]
			Expect(witness.Sink).To(Equal(sink))
			Expect(witness.Confidence).To(Equal(projectmodel.LayerBypassConfidenceHigh))
			Expect(witness).To(HaveField("SinkImplementations", Equal(implementations)))
			Expect(witnessNodeIDs(witness)).To(Equal([]string{"example.com/registry.Handler", sink}))
		},
		Entry("Exec", `var e repo.Execer = db; e.Exec("DELETE")`, "(example.com/registry/repo.Execer).Exec",
			[]string{"(*database/sql.DB).Exec", "(*database/sql.Tx).Exec"}),
		Entry("ExecContext", `var e repo.ContextExecer = db; e.ExecContext(ctx, "DELETE")`, "(example.com/registry/repo.ContextExecer).ExecContext",
			[]string{"(*database/sql.Conn).ExecContext", "(*database/sql.DB).ExecContext", "(*database/sql.Tx).ExecContext"}),
		Entry("QueryContext", `var q repo.ContextQuerier = db; q.QueryContext(ctx, "SELECT 1")`, "(example.com/registry/repo.ContextQuerier).QueryContext",
			[]string{"(*database/sql.Conn).QueryContext", "(*database/sql.DB).QueryContext", "(*database/sql.Tx).QueryContext"}),
		Entry("QueryRow", `var q repo.RowQuerier = db; q.QueryRow("SELECT 1")`, "(example.com/registry/repo.RowQuerier).QueryRow",
			[]string{"(*database/sql.DB).QueryRow", "(*database/sql.Tx).QueryRow"}),
		Entry("QueryRowContext", `var q repo.ContextRowQuerier = db; q.QueryRowContext(ctx, "SELECT 1")`, "(example.com/registry/repo.ContextRowQuerier).QueryRowContext",
			[]string{"(*database/sql.Conn).QueryRowContext", "(*database/sql.DB).QueryRowContext", "(*database/sql.Tx).QueryRowContext"}),
	)

	It("does not report an interface that a first-party type in a non-test file also implements", func() {
		result := searchSinkRegistry(`	var q repo.Querier = db; q.Query("SELECT 1")`, nil)

		Expect(result.Witnesses).To(BeEmpty(), "repo.memory also implements Querier, got %+v", result.Witnesses)
		Expect(result.Coverage.Complete).To(BeTrue(), "got %+v", result.Coverage.Diagnostics)
	})
})
