package main_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// A fire fixture has one variant, fire/, in which every expected finding is reported, and no bad and good pair: the rows of
// the manifest schema's fire kind, which says nothing about a silent variant (design section 11).
var _ = Describe("coach-eval antipatterns: a fixture with a fire variant and no bad and good pair (GitHub issue #986)", func() {
	var fixtures string

	BeforeEach(func() { fixtures = GinkgoT().TempDir() })

	const (
		voidSubject   = "collect:out"
		returnSubject = "collectAndReturn:out"
	)
	findings := func(voidConfidence, returnConfidence string) string {
		return `{"rule_id":"state.hidden_input_mutation","path":"src/a.ts","subject":"` + voidSubject + `","confidence":"` + voidConfidence + `","recommendation":{"excludes":["Return a copy"]},"basis":"#268"},` +
			`{"rule_id":"state.hidden_input_mutation","path":"src/a.ts","subject":"` + returnSubject + `","confidence":"` + returnConfidence + `","recommendation":{"contains":["Return a copy"]},"basis":"#268"}`
	}
	expectFire := func(list string) string {
		return `{"id":"collect","name":"Collect","source":"Fowler","seed":"none","status":"covered","language":["typescript"],"expect":{"fire":[` + list + `]}}`
	}
	reported := func(voidConfidence, returnConfidence string) string {
		void, _ := json.Marshal(map[string]string{"rule_id": "state.hidden_input_mutation", "path": "src/a.ts", "subject": voidSubject, "confidence": voidConfidence, "recommendation": "A declared out-parameter."})
		returned, _ := json.Marshal(map[string]string{"rule_id": "state.hidden_input_mutation", "path": "src/a.ts", "subject": returnSubject, "confidence": returnConfidence, "recommendation": "Return a copy instead."})
		return `{"signals":[` + string(void) + `,` + string(returned) + `]}`
	}
	writeFire := func(expect, report string) {
		dir := filepath.Join(fixtures, "collect")
		Expect(os.MkdirAll(filepath.Join(dir, "fire", "src"), 0o755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(dir, "expect.json"), []byte(expect), 0o644)).To(Succeed())
		for name, content := range typeScriptVariant(report, nil) {
			Expect(os.WriteFile(filepath.Join(dir, "fire", name), []byte(content), 0o644)).To(Succeed())
		}
	}
	// tableOf is the table's fixture entry, with its variants as written.
	tableOf := func(stdout string) map[string]map[string]any {
		var table struct {
			Fixtures []map[string]map[string]any `json:"fixtures"`
		}
		_ = json.Unmarshal([]byte(stdout), &table)
		return table.Fixtures[0]
	}

	It("passes when two findings of one variant are graded differently, and reports the fire variant and no bad or good", func() {
		writeFire(expectFire(findings("low", "medium")), reported("low", "medium"))

		outcome := runAntipatterns(fixtures, cannedCoach())

		Expect(outcome.exitCode).To(Equal(0), outcome.stderr)
		entry := tableOf(outcome.stdout)
		Expect(entry).To(HaveKey("fire"))
		Expect(entry["fire"]["result"]).To(Equal("pass"))
		Expect(entry).NotTo(HaveKey("bad"))
		Expect(entry).NotTo(HaveKey("good"))
		Expect(outcome.stdout).To(ContainSubstring(`"pass": 1`))
	})

	It("exits 1 and names the finding when the two are graded the other way round", func() {
		writeFire(expectFire(findings("low", "medium")), reported("medium", "low"))

		outcome := runAntipatterns(fixtures, cannedCoach())

		Expect(outcome.exitCode).To(Equal(1), outcome.stderr)
		Expect(outcome.stderr).To(ContainSubstring("collect fire"))
		Expect(outcome.stderr).To(ContainSubstring("(" + voidSubject + ") confidence: expected low, got medium"))
		Expect(outcome.stderr).To(ContainSubstring("(" + returnSubject + ") confidence: expected medium, got low"))
	})

	DescribeTable("exits 1 when the variant does not report what the fire expectation lists",
		func(report, differs string) {
			writeFire(expectFire(findings("low", "medium")), report)

			outcome := runAntipatterns(fixtures, cannedCoach())

			Expect(outcome.exitCode).To(Equal(1), outcome.stderr)
			Expect(outcome.stderr).To(ContainSubstring(differs))
		},
		Entry("nothing is reported", reportOf(), "missing"),
		Entry("a finding nobody expected is reported as well", strings.Replace(reported("low", "medium"), `]}`, `,{"rule_id":"complexity.branch_density","path":"src/a.ts","subject":"collect"}]}`, 1), "unexpected complexity.branch_density"),
	)

	It("holds the fire variant's findings to the schema: a confidence with no basis is refused", func() {
		noBasis := expectFire(`{"rule_id":"state.hidden_input_mutation","path":"src/a.ts","subject":"` + voidSubject + `","confidence":"low"}`)
		writeFire(noBasis, reported("low", "medium"))

		outcome := runAntipatterns(fixtures, cannedCoach())

		Expect(outcome.exitCode).To(Equal(2), outcome.stderr)
		Expect(outcome.stderr).To(ContainSubstring("fire variant"))
		Expect(outcome.stderr).To(ContainSubstring("basis"))
	})

	It("exits 1 and counts the fixture as failed when the fire variant's scan is incomplete and the fixture does not say it is", func() {
		incomplete := strings.TrimSuffix(reported("low", "medium"), "}") + `,"diagnostics":[{"kind":"project_coverage_incomplete"}]}`
		writeFire(expectFire(findings("low", "medium")), incomplete)
		Expect(os.WriteFile(filepath.Join(fixtures, "collect", "fire", "exit_code"), []byte("3"), 0o644)).To(Succeed())

		outcome := runAntipatterns(fixtures, cannedCoach())

		Expect(outcome.exitCode).To(Equal(1), outcome.stderr)
		Expect(outcome.stderr).To(ContainSubstring("collect fire"))
		Expect(outcome.stderr).To(ContainSubstring("incomplete"))
		Expect(outcome.stdout).To(ContainSubstring(`"fail": 1`))
	})

	DescribeTable("exits 2 and names the fixture when the expectation is not a fire fixture's",
		func(expect, problem string) {
			writeFire(expect, reported("low", "medium"))

			outcome := runAntipatterns(fixtures, cannedCoach())

			Expect(outcome.exitCode).To(Equal(2), outcome.stderr)
			Expect(outcome.stderr).To(ContainSubstring("collect"))
			Expect(outcome.stderr).To(ContainSubstring(problem))
		},
		Entry("a fire list that is empty", expectFire(""), "at least one finding"),
		Entry("a fire list that is none", strings.Replace(expectFire(""), `"fire":[]`, `"fire":"none"`, 1), "at least one finding"),
		Entry("a fire list beside a bad variant", strings.Replace(expectFire(findings("low", "medium")), `"fire":[`, `"bad":[],"fire":[`, 1), "fire or bad and good"),
		Entry("a fire list beside a good variant", strings.Replace(expectFire(findings("low", "medium")), `"fire":[`, `"good":"none","fire":[`, 1), "fire or bad and good"),
		Entry("a fire fixture that is not covered", strings.Replace(expectFire(findings("low", "medium")), `"covered"`, `"not_covered"`, 1), "must be covered"),
	)
})
