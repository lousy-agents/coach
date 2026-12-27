package doctor_test

import (
	"path"
	"slices"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const danglingMethod = "inventory.danglingLink"

// placesWith are the places of a rule that has one, a sound place with field set to value.
func placesWith(field string, value any) []any {
	place := map[string]any{"pattern": "a/*", "agent": "Claude Code", "loses": "skill"}
	place[field] = value
	return []any{place}
}

// agentPaths returns each path the spec data gives a file or folder of an agent, a folder with a slash at its end.
func agentPaths(spec *doctor.SpecData) []string {
	var paths []string
	for _, location := range spec.Catalog.Locations {
		at := location.Path
		if location.Match == "directory-prefix" {
			at += "/"
		}
		paths = append(paths, at)
	}
	for _, harness := range spec.Harnesses {
		paths = append(paths, harness.PrimaryIndicators...)
	}
	slices.Sort(paths)
	return slices.Compact(paths)
}

var _ = Describe("The places of the rule that finds links to nothing", func() {
	expectFound := func(at string) {
		report := runOnce(doctor.Input{FS: fstest.MapFS{at: link("gone")}})

		Expect(linkFindings(report)).To(HaveLen(1), at)
		Expect(report.Complete).To(BeTrue(), at)
	}

	It("hold every path that the spec data gives an agent, and the folders above it", func() {
		spec, err := doctor.BuiltinSpec()
		Expect(err).NotTo(HaveOccurred())

		for _, at := range agentPaths(spec) {
			for above := strings.TrimSuffix(at, "/"); above != "."; above = path.Dir(above) {
				expectFound(above)
			}
		}
	})

	It("hold whatever lies below a folder that the spec data gives an agent", func() {
		spec, err := doctor.BuiltinSpec()
		Expect(err).NotTo(HaveOccurred())

		for _, at := range agentPaths(spec) {
			if folder, isFolder := strings.CutSuffix(at, "/"); isFolder {
				for _, below := range []string{"x", "x.md", ".x", "a/b/x", "a/b/x.json", ".a/x", "SKILL.md"} {
					expectFound(folder + "/" + below)
				}
			}
		}
	})

	DescribeTable("refuses a place that this clause alone rejects", func(field string, value any) {
		tree := embeddedSpecTree()
		editSpecFile(tree, "criteria.json", setCriterionArg(danglingMethod, "places", placesWith(field, value)))

		Expect(loadSpecError(tree)).To(MatchError(ContainSubstring("spec/criteria.json")))
	},
		Entry("with a pattern that is no path", "pattern", "../a"),
		Entry("with no agent", "agent", ""),
		Entry("with nothing lost and nothing that needs it", "loses", ""),
		Entry("with both", "needed_by", "a skill"),
		Entry("with a condition that the library does not know", "when", "on-tuesday"),
	)

	DescribeTable("lets a place that says what needs the file only warn", func(warns bool, refused bool) {
		tree := embeddedSpecTree()
		editSpecFile(tree, "criteria.json", setCriterionArg(danglingMethod, "places",
			[]any{map[string]any{"pattern": "a/*", "agent": "Claude Code", "needed_by": "a skill", "warns": warns}}))

		Expect(loadSpecError(tree) != nil).To(Equal(refused))
	},
		Entry("when it warns", true, false),
		Entry("when it blocks", false, true),
	)
})
