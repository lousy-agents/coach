package httpapi

import (
	"errors"
	"net/http"

	"example.com/parcelgate/internal/domain"
)

var errUnauthenticated = errors.New("a valid bearer token is required")

type errorBody struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// writeError answers with the standard error body.
func (a *API) writeError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		a.writeJSON(w, r, http.StatusNotFound, errorBody{errorDetail{"not_found", "not found"}})
	case errors.Is(err, errUnauthenticated):
		a.writeJSON(w, r, http.StatusUnauthorized, errorBody{errorDetail{"unauthenticated", err.Error()}})
	default:
		a.log.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "err", err)
		a.writeJSON(w, r, http.StatusServiceUnavailable, errorBody{errorDetail{"unavailable", "try again later"}})
	}
}
