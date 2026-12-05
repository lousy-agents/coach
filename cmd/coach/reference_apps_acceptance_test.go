package main

import (
	"encoding/json"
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
// is this repository's own TypeScript compiler, copied from js/semantics as every real-compiler spec does. The @prisma/client
// the sink matcher needs is the app's committed vendor/prisma-client, which the sidecar serves from its own package.json.
const referenceAppsRoot = "../../testdata/reference-apps"

const referenceAppUnreadHandlerGap = "ts_reachability_unresolved_handler_gap"

const referenceAppStrictExemptionLine = "the strict flag did not fail on unread route handlers in this release"

type referenceAppExpectation struct {
	MeasuredOnMain struct {
		ProjectCoverageComplete       bool `json:"project_coverage_complete"`
		RouteRegistrations            int  `json:"route_registrations"`
		RouteRegistrationsSearched    int  `json:"route_registrations_searched"`
		Signals                       int  `json:"signals"`
		ExitDefault                   int  `json:"exit_default"`
		ExitFailOnIncompleteCoverage  int  `json:"exit_fail_on_incomplete_coverage"`
		StrictExceptionLinePrinted    bool `json:"strict_exception_line_printed"`
		UnreadRegistrationsGapEntries int  `json:"unread_registration_gaps"`
	} `json:"measured_on_main"`
	ExpectedFinding struct {
		SemanticKey string `json:"semantic_key"`
		Source      struct {
			Handler string `json:"handler"`
		} `json:"source"`
	} `json:"expected_finding"`
	KnownMiss struct {
		Reason string `json:"reason"`
	} `json:"known_miss"`
	Status string `json:"status"`
}

func readReferenceAppExpectation(app string) referenceAppExpectation {
	GinkgoHelper()
	data, err := os.ReadFile(filepath.Join(referenceAppsRoot, app, "expected.json"))
	Expect(err).NotTo(HaveOccurred())
	var expectation referenceAppExpectation
	Expect(json.Unmarshal(data, &expectation)).To(Succeed())
	return expectation
}

// materializedReferenceApp commits the app with every .fixture suffix removed, as its README says, and copies in the
// repository's TypeScript compiler. It fails, rather than skips, when that compiler is missing: a reference app that is not
// scanned proves nothing, and the ts-project-backend leaf installs it.
func materializedReferenceApp(app string) string {
	GinkgoHelper()
	Expect(ensureRealTypeScriptCompilerAvailable()).To(BeEmpty(), "the reference-app specs need js/semantics' TypeScript compiler; run mise run js-install")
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

type referenceAppScan struct {
	report                  *codesignal.Report
	text, strictText        string
	defaultExit, strictExit int
}

func scanReferenceApp(repo string) referenceAppScan {
	GinkgoHelper()
	args := []string{"--project-config", ".lousy-agents/coach.json", "--project-language", "typescript", "--no-interactive"}
	jsonOut, stderr, _ := runCoachCodesignalBaselineRaw(repo, append(args, "--format=json")...)
	text, _, defaultExit := runCoachCodesignalBaselineRaw(repo, append(args, "--format=text")...)
	strictText, _, strictExit := runCoachCodesignalBaselineRaw(repo, append(args, "--format=text", "--fail-on-incomplete-coverage")...)
	report := decodeCoachReport(jsonOut)
	Expect(report.ProjectCoverage).NotTo(BeNil(), "stderr: %s\n%.600s", stderr, jsonOut)
	return referenceAppScan{report: report, text: string(text), strictText: string(strictText), defaultExit: defaultExit, strictExit: strictExit}
}

var _ = Describe("The reference applications read as their expected.json records (#1262, gate 1)", Label("ts-project-backend"), func() {
	DescribeTable("reads the coverage, the route registrations, the exits and the known miss that expected.json records",
		func(app string) {
			expected := readReferenceAppExpectation(app)
			measured := expected.MeasuredOnMain
			scan := scanReferenceApp(materializedReferenceApp(app))
			coverage := scan.report.ProjectCoverage

			Expect(coverage.Complete).To(Equal(measured.ProjectCoverageComplete), "%+v", coverage.Diagnostics)
			Expect(coverage.Counts["route_registrations"]).To(Equal(measured.RouteRegistrations), "%+v", coverage.Counts)
			Expect(coverage.Counts["route_registrations_searched"]).To(Equal(measured.RouteRegistrationsSearched), "%+v", coverage.Counts)
			unread := 0
			for _, diagnostic := range coverage.Diagnostics {
				if string(diagnostic.Code) == referenceAppUnreadHandlerGap {
					unread++
				}
			}
			Expect(unread).To(Equal(measured.UnreadRegistrationsGapEntries), "every unread registration is named: %+v", coverage.Diagnostics)
			Expect(scan.report.Signals).To(HaveLen(measured.Signals))
			Expect(scan.defaultExit).To(Equal(measured.ExitDefault), "%s", scan.text)
			Expect(scan.strictExit).To(Equal(measured.ExitFailOnIncompleteCoverage), "%s", scan.strictText)
			if measured.StrictExceptionLinePrinted {
				Expect(scan.strictText).To(ContainSubstring(referenceAppStrictExemptionLine))
			} else {
				Expect(scan.strictText).NotTo(ContainSubstring(referenceAppStrictExemptionLine))
			}
			if !measured.ProjectCoverageComplete {
				Expect(scan.text).NotTo(MatchRegexp(`(?m)^No active CodeSignal findings\.$`), "no unqualified all-clear on incomplete coverage: %s", scan.text)
			}

			Expect(expected.Status).To(Equal("known_miss"))
			Expect(expected.KnownMiss.Reason).NotTo(BeEmpty(), "the miss is listed with its reason")
			for _, change := range scan.report.ProjectChanges {
				Expect(change.MachineEvidence["source"]).NotTo(HaveSuffix(expected.ExpectedFinding.Source.Handler), "the planted bypass is a known miss: if it is reported, update expected.json: %+v", change)
			}
		},
		Entry("Express", "express"),
		Entry("Fastify", "fastify"),
	)
})
