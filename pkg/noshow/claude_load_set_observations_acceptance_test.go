package noshow_test

import (
	"os"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The rows are what Claude Code 2.1.358 loaded, observed on 2026-12-26 (docs/noshow/claude-code-load-set.md). To check a
// newer version, record its rows and see which of these fail.
var _ = Describe("which files Claude Code 2.1.358 loaded from a whole repository (consensus panel round 22)", func() {
	observed := readObservedLoads()

	const (
		listingOrder  = "rules load in the order the file system lists them, which noshow cannot know"
		ignoredFolder = "noshow does not look for memory files inside a folder that git ignores"
		skippedFolder = "noshow does not look inside a folder it skips by name"
	)
	differs := map[string]string{
		"rule order matters: b chain, a short":            listingOrder,
		"nested uncond chain, cond short":                 listingOrder,
		"ignored: nested files":                           ignoredFolder,
		"ignored folder: build/CLAUDE.md":                 ignoredFolder,
		".claude/skills/s/CLAUDE.md and ignored":          ignoredFolder,
		"node_modules/x/CLAUDE.md":                        skippedFolder,
		"rule in dist and node_modules folder":            skippedFolder,
		"agents deep in dist":                             skippedFolder,
		"CLAUDE.md chain and import of .claude/CLAUDE.md": "no file in .claude was read here; once one is, .claude/CLAUDE.md loads by itself again, with its imports",
		"settings local excludes":                         "noshow reads claudeMdExcludes from the shared settings file alone",
		"settings link outside":                           "noshow reads nothing outside the repository",
		"gate blank CLAUDE.md link outside blank":         "noshow reads nothing outside the repository",
	}

	for _, row := range observed.Trees {
		It(row.About, func() {
			report, loaded := noshow.RunHearingLoads(noshow.Input{FS: row.tree()})
			got, want := row.marked(loaded), sorted(row.Loaded)

			if reason, found := differs[row.About]; found {
				Expect(got).NotTo(Equal(want), "this row agrees now: take it off the list. It said: "+reason)
				return
			}
			Expect(got).To(Equal(want))
			for _, path := range row.ExcludedOutside {
				Expect(report.Notices).To(ContainElements(excluded(path), outsideUnloaded(path)))
			}
			if len(row.Outside) > len(row.ExcludedOutside) {
				Expect(report.Complete).To(BeFalse(), "Claude Code may load a file that noshow cannot read")
			}
		})
	}

	for _, row := range observed.Excludes {
		It("with .claude/settings.json holding "+row.Settings, func() {
			tree := observed.excludesTree(row.Settings)

			report, loaded := noshow.RunHearingLoads(noshow.Input{FS: tree})

			switch row.Settings {
			case `{"claudeMdExcludes": ["**/!(CLAUDE).md"]}`, `{"claudeMdExcludes": ["**/CLAUDE.m{a..e}"]}`:
				Expect(notLoaded(tree, loaded)).To(BeEmpty(), "noshow does not read !(…) or {a..e}")
				Expect(report.Notices).To(ContainElement(excludesNotRead(noshow.ReasonUnsupportedPattern, 1)))
			case `{"permissions":3,"claudeMdExcludes":["**/CLAUDE.md"]}`, `{"$schema":3,"claudeMdExcludes":["**/CLAUDE.md"]}`,
				`{"$schema":null,"claudeMdExcludes":["**/CLAUDE.md"]}`, `{"cleanupPeriodDays":"30","claudeMdExcludes":["**/CLAUDE.md"]}`:
				Expect(notLoaded(tree, loaded)).NotTo(BeEmpty(), "noshow does not check the rest of the settings, which make Claude Code skip the file")
				Expect(unverifiedIn(report)).To(ContainElement(HaveField("Detail.Assumption", settingsAccepted)))
			default:
				Expect(notLoaded(tree, loaded)).To(Equal(sorted(row.Excluded)))
			}
		})
	}

	It("holds rows, and names the version and date it was checked on in the spec", func() {
		Expect(observed.treesWithLoads()).To(BeNumerically(">", 100))
		Expect(len(observed.Excludes)).To(BeNumerically(">", 50))
		spec, err := os.ReadFile("../../docs/noshow/spec.md")
		Expect(err).NotTo(HaveOccurred())

		Expect(string(spec)).To(ContainSubstring("Claude Code " + observed.ClaudeCode + ", observed on " + observed.Observed))
	})
})
