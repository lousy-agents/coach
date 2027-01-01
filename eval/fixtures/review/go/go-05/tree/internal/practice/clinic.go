// Package practice has the rules for appointments at a clinic.
package practice

import (
	"errors"
	"fmt"
	"slices"
	"time"
)

// notice is how long before an appointment patients can still cancel it.
const notice = 24 * time.Hour

// Kinds of errors. The message of an error says more.
var (
	ErrInvalid   = errors.New("invalid request")
	ErrForbidden = errors.New("not allowed")
	ErrNotFound  = errors.New("not found")
	ErrConflict  = errors.New("not possible")
)

// Role is what a person does at the clinic.
type Role string

// The roles.
const (
	Patient Role = "patient"
	Medic   Role = "doctor"
	Desk    Role = "desk"
)

// Valid tells whether the role exists.
func (r Role) Valid() bool {
	return r == Patient || r == Medic || r == Desk
}

// Person is somebody who uses the service.
type Person struct {
	Name string
	Role Role
}

// Appointment is a patient's time with a doctor.
type Appointment struct {
	ID      int       `json:"id"`
	Patient string    `json:"patient"`
	Doctor  string    `json:"doctor"`
	Start   time.Time `json:"start"`
}

// Reader gives access to the records.
type Reader interface {
	// Appointments returns those for which match is true, the earliest first.
	Appointments(match func(Appointment) bool) []Appointment
}

// Writer can also change the records.
type Writer interface {
	Reader
	AddAppointment(a Appointment) Appointment // with a new ID
	RemoveAppointment(id int)
}

// Store keeps the records. Update makes all changes of a function or, if it
// returns an error, none of them. Nobody else changes anything meanwhile.
type Store interface {
	View(func(Reader) error) error
	Update(func(Writer) error) error
}

// Clinic is the appointment book with its rules.
type Clinic struct {
	store   Store
	doctors []Doctor
	zone    *time.Location
	now     func() time.Time
}

// New returns a clinic in a time zone.
func New(store Store, doctors []Doctor, zone *time.Location, now func() time.Time) *Clinic {
	return &Clinic{store: store, doctors: doctors, zone: zone, now: now}
}

func (c *Clinic) doctor(name string) (Doctor, error) {
	i := slices.IndexFunc(c.doctors, func(d Doctor) bool { return d.Name == name })
	if i < 0 {
		return Doctor{}, fmt.Errorf("%w: there is no doctor %q", ErrInvalid, name)
	}
	return c.doctors[i], nil
}

// parseDate reads a date as the beginning of that day at the clinic.
func (c *Clinic) parseDate(s string) (time.Time, error) {
	day, err := time.ParseInLocation(time.DateOnly, s, c.zone)
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: %q is not a date like 2026-05-04", ErrInvalid, s)
	}
	return day, nil
}

// FreeSlots returns the times of a day at which a doctor can still be booked.
func (c *Clinic) FreeSlots(doctor, date string) ([]time.Time, error) {
	d, err := c.doctor(doctor)
	if err != nil {
		return nil, err
	}
	day, err := c.parseDate(date)
	if err != nil {
		return nil, err
	}
	free := []time.Time{}
	err = c.store.View(func(r Reader) error {
		for _, start := range d.slots(day) {
			if start.After(c.now()) && !taken(r, func(a Appointment) bool { return a.Doctor == doctor && a.Start.Equal(start) }) {
				free = append(free, start)
			}
		}
		return nil
	})
	return free, err
}

func taken(r Reader, match func(Appointment) bool) bool {
	return len(r.Appointments(match)) > 0
}

// patientFor returns the patient for whom a person acts. Patients act for
// themselves and the desk for the one it names.
func patientFor(who Person, name string) (string, error) {
	switch {
	case who.Role == Patient && (name == "" || name == who.Name):
		return who.Name, nil
	case who.Role == Desk && name != "":
		return name, nil
	case who.Role == Desk:
		return "", fmt.Errorf("%w: the patient is missing", ErrInvalid)
	}
	return "", fmt.Errorf("%w: only the front desk acts for other patients", ErrForbidden)
}

// Book makes an appointment.
func (c *Clinic) Book(who Person, patient, doctor string, start time.Time) (Appointment, error) {
	patient, err := patientFor(who, patient)
	if err != nil {
		return Appointment{}, err
	}
	d, err := c.doctor(doctor)
	if err != nil {
		return Appointment{}, err
	}
	start = start.In(c.zone)
	if !slices.ContainsFunc(d.slots(start), start.Equal) || !start.After(c.now()) {
		return Appointment{}, fmt.Errorf("%w: %s has no appointments at that time", ErrInvalid, doctor)
	}
	a := Appointment{Patient: patient, Doctor: doctor, Start: start}
	err = c.store.Update(func(w Writer) error {
		if taken(w, func(b Appointment) bool { return b.Start.Equal(start) && (b.Doctor == doctor || b.Patient == patient) }) {
			return fmt.Errorf("%w: the doctor or the patient has another appointment", ErrConflict)
		}
		a = w.AddAppointment(a)
		return nil
	})
	return a, err
}

// AppointmentsOf returns what a person may see, the earliest first.
func (c *Clinic) AppointmentsOf(who Person) ([]Appointment, error) {
	var found []Appointment
	err := c.store.View(func(r Reader) error {
		found = r.Appointments(func(a Appointment) bool { return maySee(who, a.Patient, a.Doctor) })
		return nil
	})
	return found, err
}

func maySee(who Person, patient, doctor string) bool {
	return who.Role == Desk || who.Role == Patient && patient == who.Name || who.Role == Medic && doctor == who.Name
}

// Cancel removes an appointment.
func (c *Clinic) Cancel(who Person, id int) error {
	return c.store.Update(func(w Writer) error {
		found := w.Appointments(func(a Appointment) bool { return a.ID == id && maySee(who, a.Patient, a.Doctor) })
		if len(found) == 0 {
			return fmt.Errorf("%w: appointment %d", ErrNotFound, id)
		}
		if who.Role != Desk && found[0].Start.Sub(c.now()) < notice {
			return fmt.Errorf("%w: it is too late to cancel, please call the front desk", ErrConflict)
		}
		w.RemoveAppointment(id)
		return nil
	})
}
