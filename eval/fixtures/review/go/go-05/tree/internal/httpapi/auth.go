package httpapi

import (
	"context"
	"crypto/sha256"
	"net/http"
	"strings"
)

type digest [sha256.Size]byte

type callerKey struct{}

// authenticate lets known callers through and puts their account in the
// context. It looks tokens up by digest, so that the time of a lookup does not
// tell how much of a guess is right.
func (a *API) authenticate(tokens map[string]string, next http.Handler) http.Handler {
	accounts := make(map[digest]string, len(tokens))
	for token, account := range tokens {
		accounts[sha256.Sum256([]byte(token))] = account
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		scheme, token, _ := strings.Cut(r.Header.Get("Authorization"), " ")
		account := accounts[sha256.Sum256([]byte(token))]
		if !strings.EqualFold(scheme, "Bearer") || token == "" || account == "" {
			w.Header().Set("WWW-Authenticate", "Bearer")
			a.writeError(w, r, errUnauthenticated)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), callerKey{}, account)))
	})
}

// caller returns the authenticated account of the request.
func caller(r *http.Request) string {
	account, _ := r.Context().Value(callerKey{}).(string)
	return account
}
