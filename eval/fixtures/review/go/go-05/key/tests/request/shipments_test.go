package request_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/parcelgate/internal/app"
	"example.com/parcelgate/internal/domain"
	"example.com/parcelgate/internal/httpapi"
	"example.com/parcelgate/internal/store"
)

const (
	acme = "token-of-acme"
	blue = "token-of-blue"

	parcel = `{"carrier": "dhl", "weight_grams": 700, "to": {"name": "Ada Roth", "street": "Am Hof 1", "postal_code": "53113", "city": "Bonn"}}`
)

// flakyStore fails the operations that have an error set.
type flakyStore struct {
	*store.Store
	get, put, find error
}

func (f *flakyStore) Get(ctx context.Context, id string) (domain.Shipment, error) {
	if f.get != nil {
		return domain.Shipment{}, f.get
	}
	return f.Store.Get(ctx, id)
}

func (f *flakyStore) Put(ctx context.Context, sh domain.Shipment, key string) (domain.Shipment, error) {
	if f.put != nil {
		return domain.Shipment{}, f.put
	}
	return f.Store.Put(ctx, sh, key)
}

func (f *flakyStore) FindByKey(ctx context.Context, owner, key string) (domain.Shipment, error) {
	if f.find != nil {
		return domain.Shipment{}, f.find
	}
	return f.Store.FindByKey(ctx, owner, key)
}

func newService(t *testing.T) (http.Handler, *flakyStore) {
	t.Helper()
	memory, err := store.New()
	if err != nil {
		t.Fatal(err)
	}
	open := &flakyStore{Store: memory}
	tokens := map[string]string{acme: "acme", blue: "blue"}
	return httpapi.New(app.New(open, nil), tokens, slog.New(slog.DiscardHandler)), open
}

func call(api http.Handler, method, path, token, key, body string) *httptest.ResponseRecorder {
	var content io.Reader
	if body != "" {
		content = strings.NewReader(body)
	}
	r := httptest.NewRequest(method, path, content)
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	if key != "" {
		r.Header.Set("Idempotency-Key", key)
	}
	w := httptest.NewRecorder()
	api.ServeHTTP(w, r)
	return w
}

func create(api http.Handler, token, key, body string) *httptest.ResponseRecorder {
	return call(api, http.MethodPost, "/v1/shipments", token, key, body)
}

func shipmentID(t *testing.T, w *httptest.ResponseRecorder, status int) string {
	t.Helper()
	var sh struct{ ID string }
	if err := json.Unmarshal(w.Body.Bytes(), &sh); err != nil || w.Code != status || sh.ID == "" {
		t.Fatalf("%d %s (%v), want %d and a shipment", w.Code, w.Body, err, status)
	}
	return sh.ID
}

func wantError(t *testing.T, w *httptest.ResponseRecorder, status int) {
	t.Helper()
	if w.Code != status {
		t.Errorf("status %d, want %d; body %s", w.Code, status, w.Body)
	}
	if kind, _, err := mime.ParseMediaType(w.Header().Get("Content-Type")); err != nil || kind != "application/json" {
		t.Errorf("Content-Type of an error is %q", w.Header().Get("Content-Type"))
	}
	var body struct {
		Error struct{ Code, Message string }
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || body.Error.Code == "" || body.Error.Message == "" {
		t.Errorf("not the standard error body: %s", w.Body)
	}
}

func TestCreateAnswersWithTheShipment(t *testing.T) {
	api, _ := newService(t)
	w := create(api, acme, "", parcel)
	id := shipmentID(t, w, http.StatusCreated)
	if got := w.Header().Get("Location"); got != "/v1/shipments/"+id {
		t.Errorf("Location = %q", got)
	}
	read := call(api, http.MethodGet, "/v1/shipments/"+id, acme, "", "")
	if read.Code != http.StatusOK || strings.TrimSpace(read.Body.String()) != strings.TrimSpace(w.Body.String()) {
		t.Errorf("GET gives %d %s, POST gave %s", read.Code, read.Body, w.Body)
	}
	wantError(t, call(api, http.MethodGet, "/v1/shipments/"+id, blue, "", ""), http.StatusNotFound)
}

func TestIdempotencyKey(t *testing.T) {
	api, _ := newService(t)
	first := shipmentID(t, create(api, acme, "order-1", parcel), http.StatusCreated)
	if again := shipmentID(t, create(api, acme, "order-1", parcel), http.StatusOK); again != first {
		t.Errorf("the same key gave %s after %s", again, first)
	}
	if other := shipmentID(t, create(api, acme, "order-2", parcel), http.StatusCreated); other == first {
		t.Error("another key gave the first shipment")
	}
	if other := shipmentID(t, create(api, blue, "order-1", parcel), http.StatusCreated); other == first {
		t.Error("another account got the first shipment")
	}
	one := shipmentID(t, create(api, acme, "", parcel), http.StatusCreated)
	if two := shipmentID(t, create(api, acme, "", parcel), http.StatusCreated); two == one {
		t.Error("two calls without a key gave one shipment")
	}
}

func TestLabelIsForTheOwner(t *testing.T) {
	api, _ := newService(t)
	path := "/v1/shipments/" + shipmentID(t, create(api, acme, "", parcel), http.StatusCreated) + "/label"

	w := call(api, http.MethodGet, path, acme, "", "")
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "Ada Roth") || !strings.Contains(w.Body.String(), "Bonn") {
		t.Errorf("label: %d %s", w.Code, w.Body)
	}
	if kind, _, err := mime.ParseMediaType(w.Header().Get("Content-Type")); err != nil || kind != "text/plain" {
		t.Errorf("Content-Type of a label is %q", w.Header().Get("Content-Type"))
	}

	foreign := call(api, http.MethodGet, path, blue, "", "")
	unknown := call(api, http.MethodGet, "/v1/shipments/shp_doesnotexist/label", blue, "", "")
	wantError(t, foreign, http.StatusNotFound)
	wantError(t, unknown, http.StatusNotFound)
	if foreign.Body.String() != unknown.Body.String() {
		t.Errorf("a foreign id answers %s, an unknown one %s", foreign.Body, unknown.Body)
	}
}

func TestCallerMustBeKnown(t *testing.T) {
	api, _ := newService(t)
	for _, token := range []string{"", "guess"} {
		wantError(t, create(api, token, "", parcel), http.StatusUnauthorized)
		wantError(t, call(api, http.MethodGet, "/v1/shipments/shp_0001/label", token, "", ""), http.StatusUnauthorized)
	}
}

func TestBadBodies(t *testing.T) {
	api, _ := newService(t)
	for name, body := range map[string]string{
		"unknown field":        strings.Replace(parcel, `{`, `{"owner": "blue", `, 1),
		"unknown nested field": strings.Replace(parcel, `"name"`, `"planet": "Mars", "name"`, 1),
		"no JSON":              `carrier=dhl`,
		"cut off":              parcel[:40],
		"empty":                "",
		"two values":           parcel + parcel,
		"no weight":            strings.Replace(parcel, "700", "0", 1),
		"no city":              strings.Replace(parcel, "Bonn", "", 1),
	} {
		t.Run(name, func(t *testing.T) {
			wantError(t, create(api, acme, "", body), http.StatusBadRequest)
		})
	}
}

func TestBodyLimit(t *testing.T) {
	api, _ := newService(t)
	const limit = 64 << 10
	fits := parcel + strings.Repeat(" ", limit-len(parcel))
	shipmentID(t, create(api, acme, "", fits), http.StatusCreated)
	wantError(t, create(api, acme, "", fits+" "), http.StatusRequestEntityTooLarge)
}

func TestStoreFails(t *testing.T) {
	down := errors.New("secret-host refused the connection")
	for name, tc := range map[string]struct {
		fail func(*flakyStore)
		call func(api http.Handler, id string) *httptest.ResponseRecorder
	}{
		"put": {
			func(s *flakyStore) { s.put = down },
			func(api http.Handler, _ string) *httptest.ResponseRecorder { return create(api, acme, "", parcel) },
		},
		"find by key": {
			func(s *flakyStore) { s.find = down },
			func(api http.Handler, _ string) *httptest.ResponseRecorder { return create(api, acme, "k", parcel) },
		},
		"label": {
			func(s *flakyStore) { s.get = down },
			func(api http.Handler, id string) *httptest.ResponseRecorder {
				return call(api, http.MethodGet, "/v1/shipments/"+id+"/label", acme, "", "")
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			api, open := newService(t)
			id := shipmentID(t, create(api, acme, "", parcel), http.StatusCreated)
			tc.fail(open)
			w := tc.call(api, id)
			wantError(t, w, http.StatusServiceUnavailable)
			if strings.Contains(w.Body.String(), "secret-host") {
				t.Errorf("the answer shows the internal error: %s", w.Body)
			}
		})
	}
}

func TestUnknownRoutes(t *testing.T) {
	api, _ := newService(t)
	for _, path := range []string{"/", "/v1", "/v1/shipments/shp_0001/labels", "/v2/shipments"} {
		wantError(t, call(api, http.MethodGet, path, acme, "", ""), http.StatusNotFound)
	}
}
