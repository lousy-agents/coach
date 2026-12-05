package main

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

const (
	loadedRootGoMod    = "module example.com/a\n\ngo 1.25\n"
	loadedRootService  = "package service\n\nfunc S() {}\n"
	loadedRootDB       = "package db\n\nvar Name = \"db\"\n"
	loadedRootHandlers = "package handlers\n\nimport (\n\t\"net/http\"\n\n\t\"example.com/a/service\"\n)\n\nfunc H(w http.ResponseWriter, r *http.Request) { service.S() }\n"
	// loadedRootForbiddenHandlers imports the db layer from handlers, which the policy forbids.
	loadedRootForbiddenHandlers = "package handlers\n\nimport (\n\t\"net/http\"\n\n\t\"example.com/a/db\"\n\t\"example.com/a/service\"\n)\n\nfunc H(w http.ResponseWriter, r *http.Request) { service.S(); _ = db.Name }\n"
	otherRootHandlers           = "package handlers\n\nimport \"net/http\"\n\nfunc H(w http.ResponseWriter, r *http.Request) {}\n"
)

// twoRootPolicy declares roots a and b. a's handler means a search that ran always has a source, so no
// project_layer_bypass_no_sources can stand in for the cause these rows are about.
func twoRootPolicy(requiredLayer bool) string {
	policy := `{"schema_version":"1","roots":["a","b"],"layers":[{"name":"handlers","prefixes":["a/handlers","b/handlers"]},{"name":"service","prefixes":["a/service"]},{"name":"db","prefixes":["a/db"]}],"forbidden_imports":[{"from":"handlers","to":"db"}]`
	if requiredLayer {
		policy += `,"required_layer":"service"`
	}
	return policy + "}"
}

func twoRootRepo(aHandlers string, requiredLayer bool, b map[string]string) string {
	repo := newTempGitRepo()
	files := map[string]string{
		"a/go.mod":        loadedRootGoMod,
		"a/service/s.go":  loadedRootService,
		"a/db/d.go":       loadedRootDB,
		"a/handlers/h.go": aHandlers,
		"b/handlers/h.go": otherRootHandlers,
		"project.json":    twoRootPolicy(requiredLayer),
	}
	for path, contents := range b {
		files[path] = contents
	}
	commitFiles(repo, files)
	return repo
}

func rootLoadScan(repo string) (text string, report *codesignal.Report, strictExit int) {
	GinkgoHelper()
	textOut, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--fail-on-incomplete-coverage")
	jsonOut, _, _ := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--format=json")
	report = decodeCoachReport(jsonOut)
	Expect(report.ProjectCoverage).NotTo(BeNil(), "stderr: %s\n%s", stderr, jsonOut)
	return string(textOut), report, exitCode
}

func projectCoverageCodes(report *codesignal.Report) []string {
	var codes []string
	for _, diagnostic := range report.ProjectCoverage.Diagnostics {
		codes = append(codes, string(diagnostic.Code))
	}
	return codes
}

var _ = Describe("A declared Go root that fails to load leaves project coverage incomplete (#1266)", func() {
	DescribeTable("names the root that did not load on the first screen, qualifies the verdict, and exits 3 under --fail-on-incomplete-coverage, beside a root that loaded",
		func(requiredLayer bool, b map[string]string, named string) {
			text, report, strictExit := rootLoadScan(twoRootRepo(loadedRootHandlers, requiredLayer, b))
			screen := firstScreen(text)

			Expect(report.ProjectCoverage.Complete).To(BeFalse(), "%s", text)
			Expect(screen).To(ContainSubstring("project coverage: INCOMPLETE"), "%s", text)
			Expect(screen).To(ContainSubstring("cause: project_root_invalid: "+named), "the root that did not load is named: %s", text)
			Expect(screen).NotTo(ContainSubstring("project_layer_bypass_no_sources"), "a loaded root has a handler: %s", text)
			Expect(text).NotTo(MatchRegexp(`(?m)^No active CodeSignal findings\.$`), "no unqualified all-clear: %s", text)
			Expect(strictExit).To(Equal(3), "%s", text)
		},
		Entry("a go.mod that does not parse, with no required_layer", false, map[string]string{"b/go.mod": "garbage\n"}, "b/go.mod"),
		Entry("a go.mod that does not parse, with a required_layer", true, map[string]string{"b/go.mod": "garbage\n"}, "b/go.mod"),
		Entry("a go.work that does not parse", false, map[string]string{"b/go.mod": "module example.com/b\n\ngo 1.25\n", "b/go.work": "garbage\n"}, "b/go.work"),
	)

	DescribeTable("reads as main does when the go.mod or go.work that does not parse lies outside every declared root, and lists it as a project diagnostic",
		func(roots string, broken map[string]string, named string) {
			repo := newTempGitRepo()
			files := map[string]string{
				"a/go.mod":        loadedRootGoMod,
				"a/service/s.go":  loadedRootService,
				"a/db/d.go":       loadedRootDB,
				"a/handlers/h.go": loadedRootHandlers,
				"project.json":    `{"schema_version":"1","roots":` + roots + `,"layers":[{"name":"handlers","prefixes":["a/handlers"]},{"name":"service","prefixes":["a/service"]},{"name":"db","prefixes":["a/db"]}],"forbidden_imports":[{"from":"handlers","to":"db"}]}`,
			}
			for path, contents := range broken {
				files[path] = contents
			}
			commitFiles(repo, files)

			text, report, strictExit := rootLoadScan(repo)

			Expect(report.ProjectCoverage.Complete).To(BeTrue(), "the declared roots were read in full: %s", text)
			Expect(strictExit).To(Equal(0), "%s", text)
			Expect(firstScreen(text)).NotTo(ContainSubstring("cause: project_root_invalid"), "%s", text)
			Expect(text).To(ContainSubstring("project diagnostic: project_root_invalid: "+named), "still listed, as on main: %s", text)
		},
		Entry("a sibling directory outside roots [a]", `["a"]`, map[string]string{"c/go.mod": "garbage\n", "c/c.go": "package c\n"}, "c/go.mod"),
		Entry("a sibling module outside roots [a] that holds a route handler", `["a"]`, map[string]string{"b/go.mod": "garbage\n", "b/handlers/h.go": otherRootHandlers}, "b/go.mod"),
		Entry("the repository root's go.mod, above roots [a]", `["a"]`, map[string]string{"go.mod": "garbage\n"}, "go.mod"),
		Entry("the repository root's go.mod, above roots [a, b]", `["a","b"]`, map[string]string{"go.mod": "garbage\n", "b/go.mod": "module example.com/b\n\ngo 1.25\n", "b/b.go": "package b\n"}, "go.mod"),
		// With no required_layer nothing loads packages, so no loader reads a go.work above the roots.
		Entry("the repository root's go.work, above roots [a, b]", `["a","b"]`, map[string]string{"go.work": "garbage\n", "b/go.mod": "module example.com/b\n\ngo 1.25\n", "b/b.go": "package b\n"}, "go.work"),
	)

	It("reads incomplete through the call graph, as on main, when a required_layer's package load reads a go.work above the roots that does not parse", func() {
		// The go tool reads the go.work above a root's module when it loads that root's packages, so the declared roots were
		// not read: the cause is the load that failed, not the go.work as a root.
		text, report, strictExit := rootLoadScan(twoRootRepo(loadedRootHandlers, true, map[string]string{"b/go.mod": "module example.com/b\n\ngo 1.25\n", "go.work": "garbage\n"}))

		Expect(report.ProjectCoverage.Complete).To(BeFalse(), "%s", text)
		Expect(projectCoverageCodes(report)).To(ContainElement("project_callgraph_build_failed"), "%s", text)
		Expect(strictExit).To(Equal(3), "%s", text)
	})

	It("reads as it did when every declared root loads (the control)", func() {
		text, report, strictExit := rootLoadScan(twoRootRepo(loadedRootHandlers, true, map[string]string{"b/go.mod": "module example.com/b\n\ngo 1.25\n"}))

		Expect(report.ProjectCoverage.Complete).To(BeTrue(), "%s", text)
		Expect(projectCoverageCodes(report)).NotTo(ContainElement("project_root_invalid"))
		Expect(strictExit).To(Equal(0), "%s", text)
	})

	DescribeTable("names a single declared root that fails to load on the first screen, reads incomplete, and exits 3 under --fail-on-incomplete-coverage",
		func(roots, prefix string, requiredLayer bool, alsoNamed, notNamed string) {
			repo := newTempGitRepo()
			policy := `{"schema_version":"1","roots":` + roots + `,"layers":[{"name":"handlers","prefixes":["` + prefix + `handlers"]},{"name":"service","prefixes":["` + prefix + `service"]}]`
			if requiredLayer {
				policy += `,"required_layer":"service"`
			}
			commitFiles(repo, map[string]string{
				prefix + "go.mod":        "garbage\n",
				prefix + "handlers/h.go": otherRootHandlers,
				prefix + "service/s.go":  loadedRootService,
				"project.json":           policy + "}",
			})

			text, report, strictExit := rootLoadScan(repo)
			screen := firstScreen(text)

			Expect(report.ProjectCoverage.Complete).To(BeFalse(), "%s", text)
			Expect(screen).To(ContainSubstring("project coverage: INCOMPLETE"), "%s", text)
			Expect(screen).To(ContainSubstring("cause: project_root_invalid: "+prefix+"go.mod"), "the root that did not load is named: %s", text)
			Expect(strictExit).To(Equal(3), "%s", text)
			if alsoNamed != "" {
				Expect(projectCoverageCodes(report)).To(ContainElement(alsoNamed))
			}
			if notNamed != "" {
				Expect(projectCoverageCodes(report)).NotTo(ContainElement(notNamed), "%s", text)
			}
		},
		// project_roots_empty is a fallback that judges only a coverage otherwise complete with no file seen, and an
		// incomplete coverage keeps its own cause: the root that did not load now makes it incomplete first (#1266).
		Entry("the repository root, with no required_layer", `["."]`, "", false, "", "project_roots_empty"),
		Entry("the repository root, with a required_layer", `["."]`, "", true, "project_layer_bypass_ambiguous_layer", ""),
		Entry("a subdirectory root, with no required_layer", `["b"]`, "b/", false, "", "project_roots_empty"),
		Entry("a subdirectory root, with a required_layer", `["b"]`, "b/", true, "project_layer_bypass_ambiguous_layer", ""),
	)

	It("still reports a finding from the root that loaded, beside the root that did not", func() {
		text, report, _ := rootLoadScan(twoRootRepo(loadedRootForbiddenHandlers, false, map[string]string{"b/go.mod": "garbage\n"}))

		Expect(report.ProjectCoverage.Complete).To(BeFalse(), "%s", text)
		Expect(projectCoverageCodes(report)).To(ContainElement("project_root_invalid"))
		violations := projectLayerViolations(report)
		Expect(violations).To(HaveLen(1), "%s", text)
		Expect(strings.Join([]string{violations[0].MachineEvidence["importer"], violations[0].MachineEvidence["importee"]}, "->")).To(Equal("a/handlers->a/db"))
	})
})
