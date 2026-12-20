package main

import (
	"fmt"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const passedValueHandlers = `package handlers

import (
	"database/sql"
	"net/http"
	"sync"
)

var once sync.Once

type store struct{ db *sql.DB }

func (s store) Find(id string) { s.db.Query("SELECT 1", id) }

func Handler(w http.ResponseWriter, r *http.Request) {
	once.Do(func() { store{}.Find("1") })
}
`

const passedValueQuietHandlers = `package handlers

import (
	"net/http"
	"sync"
)

var once sync.Once

func Handler(w http.ResponseWriter, r *http.Request) {
	once.Do(func() {})
}
`

var _ = Describe("coach codesignal reads a Go handler that hands a function reaching the database to code outside the roots as a named bound (#1232, #1239)", func() {
	It("says the search is bounded, names the call it did not follow, and leaves the exit status alone under --fail-on-incomplete-coverage", func() {
		repo := functionValueRepo(passedValueHandlers)

		text, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--fail-on-incomplete-coverage")
		Expect(exitCode).To(Equal(0), "a bound never changes the exit status; stderr: %s", stderr)

		site := fmt.Sprintf("pkg/handlers/handlers.go:%d", lineOf(passedValueHandlers, "once.Do("))
		screen := firstScreen(string(text))
		Expect(coverageBlock(screen)).To(Equal(strings.Join([]string{
			"project coverage: bounded; the project model is complete",
			"  layer bypass: 1 call that hands a function value to code outside the roots, where the function can reach a sink, was not followed, so a bypass through it is not ruled out",
			"  not followed: " + site + ", in example.com/app/pkg/handlers.Handler, reached from example.com/app/pkg/handlers.Handler",
		}, "\n")), "got %s", text)
		Expect(screen).NotTo(ContainSubstring("no direct bypass found"))
		Expect(screen).NotTo(ContainSubstring("no direct layer bypass found"))
	})

	It("prints nothing new when the function it hands reaches no sink (the control)", func() {
		repo := functionValueRepo(passedValueQuietHandlers)

		text, stderr, _ := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json")
		Expect(coverageBlock(firstScreen(string(text)))).To(Equal("project coverage: complete"), "stderr: %s", stderr)
	})
})
