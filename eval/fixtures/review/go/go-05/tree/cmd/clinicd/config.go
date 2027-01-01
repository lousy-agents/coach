package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"example.com/clinicd/internal/practice"
)

type setup struct {
	zone    *time.Location
	doctors []practice.Doctor
	people  map[string]practice.Person // by token
}

const minToken = 8

func loadConfig(name string) (setup, error) {
	data, err := os.ReadFile(filepath.Clean(name))
	if err != nil {
		return setup{}, err
	}
	var file struct {
		Zone    string
		Doctors []struct {
			Name, Opens, Closes string
			Weekdays            []string
		}
		People []struct {
			Name, Token string
			Role        practice.Role
		}
	}
	if err := json.Unmarshal(data, &file); err != nil {
		return setup{}, err
	}
	zone, err := time.LoadLocation(file.Zone)
	if err != nil {
		return setup{}, err
	}
	s := setup{zone: zone, people: map[string]practice.Person{}}
	for _, d := range file.Doctors {
		doctor, err := practice.NewDoctor(d.Name, d.Weekdays, d.Opens, d.Closes)
		if err != nil {
			return setup{}, err
		}
		s.doctors = append(s.doctors, doctor)
	}
	for _, p := range file.People {
		if _, ok := s.people[p.Token]; ok || len(p.Token) < minToken {
			return setup{}, fmt.Errorf("%s needs a token of their own with at least %d characters", p.Name, minToken)
		}
		if p.Name == "" || !p.Role.Valid() {
			return setup{}, errors.New("everybody needs a name and one of the roles patient, doctor and desk")
		}
		s.people[p.Token] = practice.Person{Name: p.Name, Role: p.Role}
	}
	return s, nil
}
