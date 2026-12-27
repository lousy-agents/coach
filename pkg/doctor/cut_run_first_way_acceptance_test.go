package doctor_test

import (
	"io/fs"
	"slices"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// Claude Code reads a file once, where it first meets it, so a file that it meets late, or does not load, may keep others from
// loading. A run that sees less of the repository then takes more files for loaded.
var _ = Describe("A run that may have missed how Claude Code first meets a file (review of PR 1514, round 5, M1)", func() {
	const unseenFile = "Doctor did not see everything that Claude Code loads, and a notice in this report says why, so Claude Code may not load the file that holds this import."
	// late leads to a4.md at the last hop first, and then by a shorter way, which Claude Code no longer follows from there.
	late := func(last string, more fstest.MapFS) fstest.MapFS {
		tree := fstest.MapFS{
			"pkg/CLAUDE.md": file("@a1.md\n@a4.md\n"), "pkg/a1.md": file("@a2.md\n"), "pkg/a2.md": file("@a3.md\n" + strings.Repeat("x\n", 40)),
			"pkg/a3.md": file("@a4.md\n"), "pkg/a4.md": file(last + "\n"),
		}
		for name, entry := range more {
			tree[name] = entry
		}
		return tree
	}
	inListItem := late("- run ` @a5.md `", fstest.MapFS{"pkg/a5.md": file("@gone.md\n")})
	inComment := late("- run <!-- @a5.md --> it", fstest.MapFS{"pkg/a5.md": file("@gone.md\n")})
	twoRoots := fstest.MapFS{"pkg/CLAUDE.md": file("@a1.md\n"), "pkg/CLAUDE.local.md": file("@a4.md\n")}
	for name, entry := range inListItem {
		if twoRoots[name] == nil {
			twoRoots[name] = entry
		}
	}
	turnedOut := fstest.MapFS{"pkg/api/CLAUDE.md": file("text\n"), "pkg/api/AGENTS.md": file("@gone.md\n")}
	leftOut := func() fstest.MapFS {
		return fstest.MapFS{
			"pkg/CLAUDE.md": file("text\n"), "pkg/AGENTS.md": file("@m.md\n"), "pkg/m.md": file("@../n.md\n"),
			"pkg/api/AGENTS.md": file("- run ` @../../n.md `\n"), "n.md": file("@gone.md\n"),
		}
	}
	// takesBelow leaves out pkg/AGENTS.md, which takes the AGENTS.md of a folder below for loaded.
	takesBelow := fstest.MapFS{"pkg/CLAUDE.md": file("text\n"), "pkg/AGENTS.md": file("@api/AGENTS.md\n"), "pkg/api/AGENTS.md": file("@gone.md\n")}
	takesTwoBelow := fstest.MapFS{"pkg/CLAUDE.md": file("text\n"), "pkg/AGENTS.md": file("@api/v1/AGENTS.md\n"), "pkg/api/v1/AGENTS.md": file("@gone.md\n")}
	takesFromClaudeFolder := fstest.MapFS{"pkg/.claude/CLAUDE.md": file("text\n"), "pkg/.claude/AGENTS.md": file("@../api/AGENTS.md\n"), "pkg/api/AGENTS.md": file("@gone.md\n")}
	turnedOutAbove := late("@api/CLAUDE.md", fstest.MapFS{"pkg/api/CLAUDE.md": file("text\n"), "pkg/api/AGENTS.md": file("@v1/AGENTS.md\n"), "pkg/api/v1/AGENTS.md": file("@gone.md\n")})
	long := strings.Repeat("x\n", 40)

	DescribeTable("does not block for an import in a file that Claude Code may not load", func(tree fstest.MapFS, failing string, limits doctor.Limits) {
		in := doctor.Input{FS: tree}
		whole := runOnce(in)
		Expect(whole.Complete).To(BeTrue())
		Expect(whole.Findings).To(BeEmpty())
		in.Limits = limits
		if failing != "" {
			in.FS = failingPathsFS{tree, map[string]error{failing: fs.ErrPermission}}
		}

		report := runOnce(in)

		Expect(report.Complete).To(BeFalse())
		Expect(findingsOf(report, malformedImport)).To(ConsistOf(And(
			HaveField("Subject.Text", "gone.md"), HaveField("Blocking", BeFalse()), HaveField("Severity", doctor.SeverityMedium),
			HaveField("Confidence", doctor.ConfidenceMedium), HaveField("Basis", doctor.BasisHeuristic),
			HaveField("Problem", HaveSuffix(unseenFile)), HaveField("Remediation", HavePrefix("First deal with what that notice names, or raise the limit")),
		)))
	},
		Entry("which only code in a list item names, for max_edges", inListItem, "", doctor.Limits{MaxEdges: 6}),
		Entry("which only code in a list item names, for a file that cannot be read", inListItem, "open:pkg/a1.md", doctor.Limits{}),
		Entry("which only code in a list item names, for a file that cannot be looked at", inListItem, "pkg/a1.md", doctor.Limits{}),
		Entry("which only code in a list item names, for a file over max_file_bytes", inListItem, "", doctor.Limits{MaxFileBytes: 60}),
		Entry("which only code in a list item names, for a memory file", twoRoots, "open:pkg/CLAUDE.md", doctor.Limits{}),
		Entry("which only a comment in a list item names", inComment, "open:pkg/a1.md", doctor.Limits{}),
		Entry("such as an AGENTS.md whose CLAUDE.md another file imports", late("@api/CLAUDE.md", turnedOut), "open:pkg/a1.md", doctor.Limits{}),
		Entry("such as an AGENTS.md whose CLAUDE.md code in a list item names", late("- run ` @api/CLAUDE.md `", turnedOut), "open:pkg/a1.md", doctor.Limits{}),
		Entry("since an AGENTS.md that is left out may name it, and cannot be read", leftOut(), "open:pkg/AGENTS.md", doctor.Limits{}),
		Entry("since an AGENTS.md that is left out may name it, and is over max_file_bytes", withLongText(leftOut(), "pkg/AGENTS.md", long), "", doctor.Limits{MaxFileBytes: 60}),
		Entry("since a file that such an AGENTS.md imports may name it, and cannot be read", leftOut(), "open:pkg/m.md", doctor.Limits{}),
		Entry("since a file that such an AGENTS.md imports may name it, and cannot be looked at", leftOut(), "pkg/m.md", doctor.Limits{}),
		Entry("since a file that such an AGENTS.md imports may name it, and is over max_file_bytes", withLongText(leftOut(), "pkg/m.md", long), "", doctor.Limits{MaxFileBytes: 60}),
		Entry("such as an AGENTS.md that one above, which is left out, may name", takesBelow, "open:pkg/AGENTS.md", doctor.Limits{}),
		Entry("such as an AGENTS.md that one two folders up, which is left out, may name", takesTwoBelow, "open:pkg/AGENTS.md", doctor.Limits{}),
		Entry("such as an AGENTS.md that one in a folder which cannot be listed may name", takesFromClaudeFolder, "pkg/.claude", doctor.Limits{}),
		Entry("such as an AGENTS.md that one above, which may be left out after all, names", turnedOutAbove, "open:pkg/a1.md", doctor.Limits{}),
	)

	DescribeTable("still blocks for an import in a file that Claude Code loads whatever the run missed", func(tree fstest.MapFS, failing string) {
		in := doctor.Input{FS: failingPathsFS{tree, map[string]error{failing: fs.ErrPermission}}}

		report := runOnce(in)

		Expect(report.Complete).To(BeFalse())
		Expect(findingsOf(report, malformedImport)).To(ConsistOf(And(
			HaveField("Subject.Text", "gone.md"), HaveField("Blocking", BeTrue()), HaveField("Confidence", doctor.ConfidenceHigh), HaveField("Problem", Not(ContainSubstring(unseenFile))),
		)))
	},
		Entry("which an import in plain text names too", late("- run ` @a5.md `", fstest.MapFS{"pkg/a5.md": file("@gone.md\n"), "zz/CLAUDE.md": file("@b.md\n"), "zz/b.md": file("@../pkg/a5.md\n")}), "open:pkg/a1.md"),
		Entry("an AGENTS.md with none above it", fstest.MapFS{"pkg/AGENTS.md": file("@gone.md\n"), "zz/CLAUDE.md": file("text\n")}, "open:zz/CLAUDE.md"),
		Entry("an AGENTS.md below a CLAUDE.md that leaves none out", fstest.MapFS{"pkg/CLAUDE.md": file("text\n"), "pkg/api/AGENTS.md": file("@gone.md\n")}, "open:pkg/CLAUDE.md"),
		Entry("an AGENTS.md below one that loads", fstest.MapFS{"pkg/AGENTS.md": file("text\n"), "pkg/api/AGENTS.md": file("@gone.md\n"), "zz/CLAUDE.md": file("text\n")}, "open:zz/CLAUDE.md"),
	)

	It("blocks in no repository that a whole run passes, over random ways between files", func() {
		cut, passed := 0, 0
		for seed := range uint64(1500) {
			tree := randomImportWays(seed)
			whole := runOnce(doctor.Input{FS: tree})
			if slices.ContainsFunc(whole.Findings, isBlocking) {
				continue
			}
			passed++
			ins := []doctor.Input{}
			for _, path := range sortedPaths(tree) {
				ins = append(ins, doctor.Input{FS: failingPathsFS{tree, map[string]error{"open:" + path: fs.ErrPermission}}})
			}
			for edges := 1; edges < len(whole.Facts.Edges); edges++ {
				ins = append(ins, doctor.Input{FS: tree, Limits: doctor.Limits{MaxEdges: edges}})
			}
			for _, in := range ins {
				report := runOnce(in)
				Expect(slices.ContainsFunc(report.Findings, isBlocking)).To(BeFalse(), "seed %d, %+v", seed, in)
				if !report.Complete {
					cut++
				}
			}
		}
		Expect([]int{passed, cut}).To(HaveEach(BeNumerically(">", 100)))
	})

	It("blocks for an import in a file that only a list item's code names, when it saw everything", func() {
		tree := fstest.MapFS{"CLAUDE.md": file("- run ` @a.md `\n"), "a.md": file("@gone.md\n")}

		Expect(findingsOf(runOnce(doctor.Input{FS: tree}), malformedImport)).To(ConsistOf(HaveField("Blocking", BeTrue())))
	})

	DescribeTable("says of an import that would only warn what it says of it anywhere", func(imported, rule string) {
		tree := late("- run ` @a5.md `", fstest.MapFS{".gitignore": gitignore("gone.md\n"), "pkg/a5.md": file(imported + "\n")})
		said := func(tree fstest.MapFS, failing map[string]error, at string) []any {
			GinkgoHelper()
			found := slices.DeleteFunc(findingsOf(runOnce(doctor.Input{FS: failingPathsFS{tree, failing}}), rule), func(f doctor.Finding) bool { return f.Path != at })
			Expect(found).To(HaveLen(1))
			Expect(found[0].Blocking).To(BeFalse())
			return []any{found[0].Problem, found[0].Remediation, found[0].Severity, found[0].Confidence, found[0].Basis}
		}
		sure := said(fstest.MapFS{".gitignore": gitignore("gone.md\n"), "pkg/CLAUDE.md": file(imported + "\n")}, nil, "pkg/CLAUDE.md")

		Expect(said(tree, map[string]error{"open:pkg/a1.md": fs.ErrPermission}, "pkg/a5.md")).To(Equal(sure))
	},
		Entry("a file that git ignores", "@gone.md", malformedImport),
		Entry("a name that may be a package", "@acme/chart.js", malformedImport),
		Entry("a file outside the repository", "@~/notes.md", "doctor/external-claude-import"),
	)
})

func withLongText(tree fstest.MapFS, name, text string) fstest.MapFS {
	tree[name] = file(string(tree[name].Data) + text)
	return tree
}

func isBlocking(finding doctor.Finding) bool { return finding.Blocking }
