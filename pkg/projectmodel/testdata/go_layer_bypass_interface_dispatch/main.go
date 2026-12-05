package layerbypassinterface

import (
	"database/sql"
	"net/http"

	"example.com/layerbypassinterface/service"
)

// dbAccessor has two implementations that are both converted to it, so the
// call through it may dispatch to either.
type dbAccessor interface {
	Query()
}

type realAccessor struct{}

func (realAccessor) Query() {
	var db *sql.DB
	db.Query("SELECT 1")
}

type cachedAccessor struct{}

func (cachedAccessor) Query() {}

// Handler's only route to the pinned database sink is through the
// interface-dispatched a.Query() call.
func Handler(w http.ResponseWriter, r *http.Request) {
	var a dbAccessor = realAccessor{}
	if r == nil {
		a = cachedAccessor{}
	}
	a.Query()
	service.Unused()
}
