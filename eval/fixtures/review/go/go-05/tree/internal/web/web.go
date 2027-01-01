// Package web answers the HTTP requests of the clinic.
package web

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"example.com/clinicd/internal/practice"
)

const maxBody = 16 << 10

type server struct {
	clinic *practice.Clinic
	people map[string]practice.Person // by token
}

// Handler returns the handler for all requests. The people are found by their
// tokens.
func Handler(clinic *practice.Clinic, people map[string]practice.Person) http.Handler {
	s := &server{clinic: clinic, people: people}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /slots", s.signedIn(s.freeSlots))
	mux.HandleFunc("GET /appointments", s.signedIn(s.listAppointments))
	mux.HandleFunc("POST /appointments", s.signedIn(s.book))
	mux.HandleFunc("DELETE /appointments/{id}", s.signedIn(s.cancel))
	return mux
}

// action answers a request of a known person with a status and a body, which
// can be nil.
type action func(r *http.Request, who practice.Person) (status int, body any, err error)

// signedIn finds out who sends a request and writes the answer.
func (s *server) signedIn(act action) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		who, ok := s.people[token]
		if !ok {
			w.Header().Set("WWW-Authenticate", "Bearer")
			respond(w, http.StatusUnauthorized, failure{"a valid token is missing"})
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxBody)
		status, body, err := act(r, who)
		if err != nil {
			status, body = explain(err)
		}
		respond(w, status, body)
	}
}

type failure struct {
	Error string `json:"error"`
}

func explain(err error) (int, failure) {
	for kind, status := range map[error]int{
		practice.ErrInvalid:   http.StatusBadRequest,
		practice.ErrForbidden: http.StatusForbidden,
		practice.ErrNotFound:  http.StatusNotFound,
		practice.ErrConflict:  http.StatusConflict,
	} {
		if errors.Is(err, kind) {
			return status, failure{err.Error()}
		}
	}
	log.Print(err)
	return http.StatusInternalServerError, failure{"something went wrong"}
}

func respond(w http.ResponseWriter, status int, body any) {
	if body == nil {
		w.WriteHeader(status)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("answering: %v", err)
	}
}

// decode reads the body of a request, which must be one JSON object without
// unknown fields.
func decode(r *http.Request, into any) error {
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(into); err != nil {
		return errors.Join(practice.ErrInvalid, err)
	}
	if _, err := d.Token(); !errors.Is(err, io.EOF) {
		return errors.Join(practice.ErrInvalid, errors.New("more than one JSON value"))
	}
	return nil
}

func (s *server) freeSlots(r *http.Request, _ practice.Person) (int, any, error) {
	query := r.URL.Query()
	slots, err := s.clinic.FreeSlots(query.Get("doctor"), query.Get("date"))
	return http.StatusOK, slots, err
}

func (s *server) listAppointments(_ *http.Request, who practice.Person) (int, any, error) {
	all, err := s.clinic.AppointmentsOf(who)
	return http.StatusOK, all, err
}

func (s *server) book(r *http.Request, who practice.Person) (int, any, error) {
	var wish struct {
		Patient, Doctor string
		Start           time.Time
	}
	if err := decode(r, &wish); err != nil {
		return 0, nil, err
	}
	a, err := s.clinic.Book(who, wish.Patient, wish.Doctor, wish.Start)
	return http.StatusCreated, a, err
}

func (s *server) cancel(r *http.Request, who practice.Person) (int, any, error) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		return 0, nil, practice.ErrNotFound
	}
	return http.StatusNoContent, nil, s.clinic.Cancel(who, id)
}
