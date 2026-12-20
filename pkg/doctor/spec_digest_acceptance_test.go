package doctor_test

import (
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// laterSpecVersion is above any version this package will carry for a long while, so the specs that bump to it stay
// valid as the real spec_version moves.
const laterSpecVersion = "999.0.0"

func setSpecVersion(tree fstest.MapFS, version string) {
	editSpecFile(tree, "version.json", func(doc map[string]any) { doc["spec_version"] = version })
}

var _ = Describe("the committed spec digest (AC-8.6)", func() {
	It("matches the embedded spec files at their spec_version", func() {
		digests, err := readSpecDigests()
		Expect(err).NotTo(HaveOccurred())

		Expect(checkSpecDigest(doctor.SpecFiles, digests)).To(Succeed())
	})

	When("the spec files change", func() {
		var (
			tree    fstest.MapFS
			current string
			digests specDigests
		)

		BeforeEach(func() {
			tree = embeddedSpecTree()
			spec, err := doctor.LoadSpec(tree)
			Expect(err).NotTo(HaveOccurred())
			current = spec.Version
			digest, err := specDigest(tree)
			Expect(err).NotTo(HaveOccurred())
			digests = specDigests{Versions: []specDigestEntry{{SpecVersion: current, SHA256: digest}}}
			editSpecFile(tree, "criteria.json", func(doc map[string]any) { firstCriterion(doc)["severity"] = "low" })
		})

		It("fails when spec_version stays the same", func() {
			Expect(checkSpecDigest(tree, digests)).To(MatchError(ContainSubstring("spec_version is still " + current)))
		})

		It("fails when spec_version moves but the new version has no entry", func() {
			setSpecVersion(tree, laterSpecVersion)

			Expect(checkSpecDigest(tree, digests)).To(MatchError(ContainSubstring(laterSpecVersion + " has no entry")))
		})

		It("passes when spec_version moves and the new version's entry is appended", func() {
			setSpecVersion(tree, laterSpecVersion)
			digest, err := specDigest(tree)
			Expect(err).NotTo(HaveOccurred())
			digests.Versions = append(digests.Versions, specDigestEntry{SpecVersion: laterSpecVersion, SHA256: digest})

			Expect(checkSpecDigest(tree, digests)).To(Succeed())
		})
	})

	It("changes when a spec file is renamed, though no byte of it changed", func() {
		tree := embeddedSpecTree()
		before, err := specDigest(tree)
		Expect(err).NotTo(HaveOccurred())
		tree["spec/zz-version.json"] = tree["spec/version.json"]
		delete(tree, "spec/version.json")

		after, err := specDigest(tree)

		Expect(err).NotTo(HaveOccurred())
		Expect(after).NotTo(Equal(before))
	})

	When("the record of versions is not an increasing list ending at the current version", func() {
		DescribeTable("fails, naming the problem", func(record func(current string) []specDigestEntry, want string) {
			spec, err := doctor.BuiltinSpec()
			Expect(err).NotTo(HaveOccurred())

			err = checkSpecDigest(doctor.SpecFiles, specDigests{Versions: record(spec.Version)})

			Expect(err).To(MatchError(ContainSubstring(want)))
		},
			Entry("an empty record", func(string) []specDigestEntry { return nil }, "records no spec_version"),
			Entry("a version that goes back", func(c string) []specDigestEntry {
				return []specDigestEntry{{laterSpecVersion, "x"}, {c, "y"}}
			}, "does not follow"),
			Entry("a version given twice", func(c string) []specDigestEntry {
				return []specDigestEntry{{c, "x"}, {c, "y"}}
			}, "does not follow"),
			Entry("a version that is not semantic", func(c string) []specDigestEntry {
				return []specDigestEntry{{"two", "x"}}
			}, "entry 0"),
			Entry("a newer entry than the spec's version", func(c string) []specDigestEntry {
				return []specDigestEntry{{c, "x"}, {laterSpecVersion, "y"}}
			}, "only moves forward"),
		)
	})
})

var _ = Describe("keeping the record of spec versions append-only (AC-8.6)", func() {
	released := specDigestEntry{SpecVersion: "0.2.0", SHA256: "aaa"}
	next := specDigestEntry{SpecVersion: "0.3.0", SHA256: "bbb"}

	DescribeTable("accepts a head record that keeps the base branch's entries", func(base, head []specDigestEntry) {
		Expect(checkAppendOnly(specDigests{Versions: base}, specDigests{Versions: head})).To(Succeed())
	},
		Entry("an unchanged record", []specDigestEntry{released}, []specDigestEntry{released}),
		Entry("an appended entry", []specDigestEntry{released}, []specDigestEntry{released, next}),
		Entry("a base with no record yet", nil, []specDigestEntry{released}),
	)

	DescribeTable("refuses a head record that changes the base branch's entries", func(base, head []specDigestEntry, want string) {
		Expect(checkAppendOnly(specDigests{Versions: base}, specDigests{Versions: head})).To(
			MatchError(ContainSubstring(want)))
	},
		Entry("a released digest overwritten in place", []specDigestEntry{released},
			[]specDigestEntry{{SpecVersion: "0.2.0", SHA256: "ccc"}}, "append-only"),
		Entry("a released version renamed", []specDigestEntry{released},
			[]specDigestEntry{{SpecVersion: "0.2.1", SHA256: "aaa"}}, "append-only"),
		Entry("a released entry dropped", []specDigestEntry{released, next}, []specDigestEntry{released}, "drops entries"),
	)

	DescribeTable("whether a label filter selects the spec-history check, so selecting it without a base record fails",
		func(filter string, selected bool) {
			Expect(specHistorySelected(filter)).To(Equal(selected))
		},
		Entry("the check's own label selects it", "spec-history-base", true),
		Entry("a regular expression matching the label selects it", "/spec-history/", true),
		Entry("labels match case-insensitively", "Spec-History-Base", true),
		Entry("no filter runs every spec but selects nothing", "", false),
		Entry("a filter that excludes another label selects nothing", "!integration", false),
		Entry("a longer label containing the name is a different label", "spec-history-base-extra", false),
	)

	It("keeps every entry of the base commit's record", Label(specHistoryLabel), func() {
		base, err := readSpecDigestsFile(requiredBaseRecordPath())
		Expect(err).NotTo(HaveOccurred())
		head, err := readSpecDigests()
		Expect(err).NotTo(HaveOccurred())

		Expect(checkAppendOnly(base, head)).To(Succeed())
	})
})
