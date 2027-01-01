package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

// The reference applications under testdata/reference-apps are team-written Express and Fastify apps, each with one planted
// layer bypass (#1262, gate 1). Each app's expected.json is the single record of what Coach reports for it; this spec reads it
// and checks a scan against it, so a value lives in one place. Nothing is installed into the app: the only package beside it
// is this repository's own TypeScript compiler, copied from js/semantics as every real-compiler spec does.

// materializedReferenceApp commits the app with every .fixture suffix removed, as its README says, and copies in the
// repository's TypeScript compiler. Like every ts-project-backend spec, it skips where that compiler is absent (the verify-coach
// leaf); the ts-project-backend leaf installs it and runs with -ginkgo.fail-on-empty, so it cannot skip silently there.
func materializedReferenceApp(app string) string {
	GinkgoHelper()
	skipWithoutRealTypeScriptCompiler()
	root := filepath.Join(referenceAppsRoot, app)
	files := map[string]string{}
	Expect(filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		relative, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		files[strings.TrimSuffix(filepath.ToSlash(relative), ".fixture")] = string(data)
		return nil
	})).To(Succeed())
	repo := newTempGitRepo()
	commitFiles(repo, files)
	installRealTypescriptCompiler(repo, true)
	return repo
}

func observeReferenceApp(repo string) referenceAppObservation {
	GinkgoHelper()
	args := []string{"--project-config", ".lousy-agents/coach.json", "--project-language", "typescript", "--no-interactive"}
	jsonOut, stderr, _ := runCoachCodesignalBaselineRaw(repo, append(args, "--format=json")...)
	text, _, defaultExit := runCoachCodesignalBaselineRaw(repo, append(args, "--format=text")...)
	strictText, _, strictExit := runCoachCodesignalBaselineRaw(repo, append(args, "--format=text", "--fail-on-incomplete-coverage")...)
	report := decodeCoachReport(jsonOut)
	Expect(report.ProjectCoverage).NotTo(BeNil(), "stderr: %s\n%.600s", stderr, jsonOut)
	return referenceAppObservationFrom(report, string(text), string(strictText), defaultExit, strictExit)
}

func referenceAppObservationFrom(report *codesignal.Report, text, strictText string, defaultExit, strictExit int) referenceAppObservation {
	coverage := report.ProjectCoverage
	var causeCodes, changeSources []string
	for _, diagnostic := range coverage.Diagnostics {
		causeCodes = append(causeCodes, string(diagnostic.Code))
	}
	for _, change := range report.ProjectChanges {
		changeSources = append(changeSources, change.MachineEvidence["source"])
	}
	return referenceAppObservation{
		ProjectCoverageComplete:    coverage.Complete,
		RouteRegistrations:         coverage.Counts["route_registrations"],
		RouteRegistrationsSearched: coverage.Counts["route_registrations_searched"],
		Signals:                    len(report.Signals),
		DefaultExit:                defaultExit,
		StrictExit:                 strictExit,
		CoverageCauses:             coverageCauseCounts(causeCodes),
		Text:                       text,
		StrictText:                 strictText,
		ReportedChangeSources:      changeSources,
	}
}

func referenceAppEntries() []TableEntry {
	names, err := referenceAppNames()
	if err != nil {
		return nil
	}
	entries := make([]TableEntry, 0, len(names))
	for _, name := range names {
		entries = append(entries, Entry(name, name))
	}
	return entries
}

var _ = Describe("The reference applications read as their expected.json records (#1262, gate 1)", func() {
	It("holds the Express and Fastify apps, and a table entry for each app directory", func() {
		names, err := referenceAppNames()
		Expect(err).NotTo(HaveOccurred())
		Expect(names).To(ContainElements("express", "fastify"))
	})

	DescribeTable("a scan of the materialized app is held to measured_on_main, with the planted bypass listed as a known miss",
		Label("ts-project-backend"),
		func(app string) {
			expected, err := loadReferenceAppExpectation(filepath.Join(referenceAppsRoot, app))
			Expect(err).NotTo(HaveOccurred())
			observed := observeReferenceApp(materializedReferenceApp(app))
			Expect(referenceAppDeviations(expected, observed)).To(BeEmpty())
		},
		referenceAppEntries(),
	)
})
