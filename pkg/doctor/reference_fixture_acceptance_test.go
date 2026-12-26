package doctor_test

import (
	"os"
	"path/filepath"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("doctor/broken-reference over a repository whose links are partly broken and partly only look it (AC-10.1 to 10.3)", func() {
	var said labels
	var checkout string

	BeforeEach(func() {
		isolateHome()
		tree, read := labelledTree(storefront)
		said = read
		checkout = newScriptedRepo().commit(tree, storefrontSubmodule).checkout(false, "first", "storefront")
		for _, folder := range []string{"build", storefrontSecrets, storefrontPrivate} {
			Expect(os.Mkdir(filepath.Join(checkout, filepath.FromSlash(folder)), 0o755)).To(Succeed())
		}
		Expect(os.WriteFile(filepath.Join(checkout, "build", "app.js"), []byte("built\n"), 0o644)).To(Succeed())
	})

	throughOSFS := checker(func(dir string) string {
		return marshalled(runListing(doctor.Input{FS: storefrontAsReader(osfsAt(dir).(linkReadingFS))}))
	})
	throughMapFS := checker(func(dir string) string {
		return marshalled(runListing(doctor.Input{FS: storefrontAsReader(copyCheckout(dir, refuseUnlisted))}))
	})

	DescribeTable("reports exactly the references labelled broken",
		func(check checker) {
			report := reportOf(check(checkout))

			Expect(report.brokenReferences()).To(ConsistOf(said.broken))
			Expect(report.Notices).To(ConsistOf(storefrontUnreadable))
		},
		Entry("through osfs", throughOSFS),
		Entry("through fstest.MapFS", throughMapFS),
	)

	DescribeTable("gives a complete report with no notice where Claude Code's memory files hold the same text",
		func(check checker) {
			at := func(name string) string { return filepath.Join(checkout, filepath.FromSlash(name)) }
			Expect(os.Rename(at("AGENTS.md"), at("CLAUDE.md"))).To(Succeed())
			want := []placedReference{}
			for _, other := range []string{".claude/skills/release/SKILL.md", ".github/copilot-instructions.md", ".github/instructions/web.instructions.md", "services/api/AGENTS.md"} {
				Expect(os.Remove(at(other))).To(Succeed())
			}
			Expect(os.Remove(at(storefrontPrivate))).To(Succeed(), "only a file removed above links to it")
			for _, reference := range said.broken {
				switch reference.path {
				case "AGENTS.md":
					reference.path = "CLAUDE.md"
					want = append(want, reference)
				case ".claude/rules/api.md":
					want = append(want, reference)
				}
			}

			report := reportOf(check(checkout))

			Expect(report.brokenReferences()).To(ConsistOf(want))
			Expect(report.Notices).To(BeEmpty())
			Expect(report.Complete).To(BeTrue())
		},
		Entry("through osfs", throughOSFS),
		Entry("through fstest.MapFS", throughMapFS),
	)

	It("misses a broken one through a checker that reads a backslash in a link as a separator (AC-5.2)", func() {
		Expect(reportOf(readsLinkBackslashAsSeparator(checkout)).brokenReferences()).NotTo(ConsistOf(said.broken))
	})

	It("holds a label on every line with a reference, and at least one reference for each reason", func() {
		Expect(said.unlabelled).To(BeEmpty())
		Expect(said.broken).NotTo(BeEmpty())
		for _, why := range append([]string{fineExists, fineNotPath, fineNotInstructs}, naiveFalseAlarms...) {
			Expect(said.fine).To(HaveKey(why))
		}
		Expect(said.fine).To(HaveLen(len(naiveFalseAlarms) + 3))
	})

	It("would give a checker that only asks whether the path exists a false alarm for each reason", func() {
		flagged := naiveChecker(checkout, reportOf(checkThroughOSFS(checkout)).Facts.AgentFiles)

		for _, why := range naiveFalseAlarms {
			Expect(flagged).To(ContainElement(BeElementOf(said.fine[why])), why)
		}
	})
})
