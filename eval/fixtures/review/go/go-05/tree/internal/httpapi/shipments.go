package httpapi

import (
	"net/http"

	"example.com/parcelgate/internal/domain"
)

func (a *API) getShipment(w http.ResponseWriter, r *http.Request) {
	sh, err := a.service.Shipment(r.Context(), caller(r), r.PathValue("id"))
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	a.writeJSON(w, r, http.StatusOK, sh)
}

func (a *API) getHistory(w http.ResponseWriter, r *http.Request) {
	shipments, err := a.service.History(r.Context(), caller(r), r.PathValue("name"))
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	a.writeJSON(w, r, http.StatusOK, map[string][]domain.Shipment{"shipments": shipments})
}
