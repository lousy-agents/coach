package doctor_test

import (
	"io/fs"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Copies through links read the same listing as the search that decides them", func() {
	DescribeTable("a folder behind a link inside a copy, whose listing is malformed (review round 6, R6-M2)",
		func(extra namedEntry) {
			tree := extraEntriesFS{
				MapFS: fstest.MapFS{"a": link("b"), "b/l": link("../lib"), "lib/AGENTS.md": {}, "lib/x.md": {}},
				extra: []fs.DirEntry{extra}, at: "lib",
			}

			report := runListing(doctor.Input{FS: tree})

			Expect(report.Facts.AgentFiles).To(Equal([]string{"a/l/AGENTS.md", "b/l/AGENTS.md", "lib/AGENTS.md"}))
			Expect(report.Notices).To(ContainElement(notice(doctor.NoticeUnreadableDirectory, "lib", true, reason(doctor.ReasonInvalid))))
		},
		Entry("lists a name that is not one path segment", namedEntry("bad/name")),
		Entry("lists a name twice", namedEntry("x.md")),
	)
})

var _ = Describe("Notices inside copies land on the first path in byte order (review round 6, R6-L1)", func() {
	When("a dangling agent file sorts after a link in its folder that leads to another path for it", func() {
		It("reports it at the path inside the link's copy, which sorts first", func() {
			tree := fstest.MapFS{"z": link("p/b"), "p/b/.x": link("../../p"), "p/b/AGENTS.md": link("../../missing")}

			report := runListing(doctor.Input{FS: tree})

			Expect(report.Notices).To(ContainElement(unresolved("z/.x/b/AGENTS.md", doctor.ReasonNotExist)))
			Expect(report.Notices).NotTo(ContainElement(unresolved("z/AGENTS.md", doctor.ReasonNotExist)))
		})
	})

	When("a folder only links reach holds what the walk reports, after a link back to the folder above", func() {
		It("reports it at the first of its paths in byte order, inside the link's copy", func() {
			tree := fstest.MapFS{
				"z": link("node_modules/p/b"), "node_modules/p/b/.x": link("../../p"), "node_modules/p/b/u": link(""),
			}

			report := runListing(doctor.Input{FS: tree})

			Expect(report.Notices).To(ContainElement(unresolved("z/.x/b/u", doctor.ReasonInvalid)))
			Expect(report.Notices).NotTo(ContainElement(unresolved("z/u", doctor.ReasonInvalid)))
		})
	})

	When("the FS lists every folder in reverse", func() {
		It("gives the same report", func() {
			tree := fstest.MapFS{"z": link("p/b"), "p/b/.x": link("../../p"), "p/b/AGENTS.md": link("../../missing")}

			Expect(runListing(doctor.Input{FS: reversedListingFS{tree}})).To(Equal(runListing(doctor.Input{FS: tree})))
		})
	})
})
