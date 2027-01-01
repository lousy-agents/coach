// Package httpapi serves shipments over HTTP.
package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"example.com/parcelgate/internal/app"
	"example.com/parcelgate/internal/domain"
)

// API holds the handlers.
type API struct {
	service *app.Service
	log     *slog.Logger
}

// New returns the handler of the whole service. tokens maps the bearer token of
// each caller to an account, and every route needs one.
func New(service *app.Service, tokens map[string]string, log *slog.Logger) http.Handler {
	a := &API{service: service, log: log}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/shipments/{id}", a.getShipment)
	mux.HandleFunc("GET /v1/carriers/{name}/history", a.getHistory)
	mux.HandleFunc("/", a.unknownRoute)
	return a.authenticate(tokens, mux)
}

func (a *API) unknownRoute(w http.ResponseWriter, r *http.Request) {
	a.writeError(w, r, domain.ErrNotFound)
}

func (a *API) writeJSON(w http.ResponseWriter, r *http.Request, status int, body any) {
	encoded, err := json.Marshal(body)
	if err != nil {
		a.log.ErrorContext(r.Context(), "encode response", "path", r.URL.Path, "err", err)
		http.Error(w, `{"error":{"code":"internal","message":"internal error"}}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err := w.Write(append(encoded, '\n')); err != nil {
		a.log.DebugContext(r.Context(), "client went away", "path", r.URL.Path, "err", err)
	}
}
