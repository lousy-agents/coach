package main_test

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("coach-eval detection reads a cache that other kinds of entry share", func() {
	var fixtures string

	BeforeEach(func() {
		fixtures = GinkgoT().TempDir()
		detectionFixture{key: "layer", rows: []string{violationRow("fire")}, base: detectionTree(reportOf(), nil), mutated: detectionTree(reportOf(violationSignal()), nil)}.write(fixtures)
	})

	writeEntry := func(key, manifest string) {
		dir := filepath.Join(fixtures, key)
		Expect(os.MkdirAll(dir, 0o755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(dir, "manifest.json"), []byte(manifest), 0o644)).To(Succeed())
	}

	DescribeTable("scores the detection fixture, skips an entry of another valid kind and says how many",
		func(kind string) {
			writeEntry("other", `{"schema_version":"1","id":"other","kind":"`+kind+`","language":["go"]}`)

			outcome := runDetection(fixtures, detectionCoach(""))

			Expect(outcome.exitCode).To(Equal(0), outcome.stderr)
			table := decodeDetection(outcome.stdout)
			Expect(table.Summary.Pass).To(Equal(1))
			Expect(table.Fixtures).To(HaveLen(1))
			Expect(table.SkippedCacheEntries).To(Equal(1))
		},
		Entry("a feature template instance, which eval-generate writes", "feature_template_instance"),
		Entry("a refactor template instance", "refactor_template_instance"),
		Entry("a census repository", "census_repo"),
	)

	It("counts every skipped entry, and prints the count under the table in markdown", func() {
		writeEntry("one", `{"kind":"feature_template_instance"}`)
		writeEntry("two", `{"kind":"census_repo"}`)

		outcome := runDetection(fixtures, detectionCoach(""), "--format", "markdown")

		Expect(outcome.exitCode).To(Equal(0), outcome.stderr)
		Expect(outcome.stdout).To(ContainSubstring("skipped 2 cache entries of other kinds\n"))
	})

	It("prints no skip line when no entry was skipped", func() {
		outcome := runDetection(fixtures, detectionCoach(""), "--format", "markdown")

		Expect(outcome.exitCode).To(Equal(0), outcome.stderr)
		Expect(outcome.stdout).NotTo(ContainSubstring("skipped"))
		Expect(decodeDetection(runDetection(fixtures, detectionCoach("")).stdout).SkippedCacheEntries).To(Equal(0))
	})

	DescribeTable("still exits 2 when an entry is not usable, whatever else the cache holds",
		func(manifest, cause string) {
			writeEntry("other", `{"kind":"feature_template_instance"}`)
			writeEntry("broken", manifest)

			outcome := runDetection(fixtures, detectionCoach(""))

			Expect(outcome.exitCode).To(Equal(2), outcome.stderr)
			Expect(outcome.stderr).To(ContainSubstring("broken"))
			Expect(outcome.stderr).To(ContainSubstring(cause))
		},
		Entry("a kind that is none of the four", `{"kind":"made_up_kind"}`, "made_up_kind"),
		Entry("a manifest that is not JSON", `not json`, "not JSON"),
		Entry("a detection fixture that does not follow the schema", `{"kind":"detection_fixture"}`, "schema"),
		Entry("a manifest with no kind", `{"id":"broken"}`, "kind"),
	)
})
