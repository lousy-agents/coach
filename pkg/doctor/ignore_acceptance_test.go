package doctor_test

import (
	"context"
	"io/fs"
	"slices"
	"strings"
	"sync"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// matcherCall is one question the walk put to a caller's matcher.
type matcherCall struct {
	path  string
	isDir bool
}

// recordingMatcher ignores the paths ignored names and records every call.
type recordingMatcher struct {
	ignored map[string]bool
	mu      sync.Mutex
	calls   []matcherCall
}

func (m *recordingMatcher) Ignored(path string, isDir bool) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.calls = append(m.calls, matcherCall{path: path, isDir: isDir})
	return m.ignored[path]
}

type panickingMatcher struct{}

func (panickingMatcher) Ignored(string, bool) bool { panic(canary + " in the caller's matcher") }

func ignoredAgentFile(path string) doctor.Notice {
	return notice(doctor.NoticeIgnoredAgentFile, path, false, doctor.NoticeDetail{})
}

var _ = Describe("doctor.Run's git-ignore filtering", func() {
	When("the Input sets no ignore field", func() {
		It("applies every .gitignore in the tree, root and nested, and leaves ignored files out of facts (AC-4.1)", func() {
			tree := ignoreTree(map[string]string{".gitignore": "*.log\n", "pkg/.gitignore": "gen/\n"},
				"a.log", "README.md", "pkg/gen/x.go", "pkg/main.go")

			report := runListing(doctor.Input{FS: tree})

			Expect(report.Facts.Files).To(Equal([]string{".gitignore", "README.md", "pkg/.gitignore", "pkg/main.go"}))
			Expect(report.Complete).To(BeTrue())
			Expect(report.Inputs.IgnoreSources).To(Equal([]string{"gitignore_files"}))
		})
	})

	DescribeTable("states the ignore sources it applied in inputs.ignore_sources (AC-4.5)",
		func(ignore doctor.IgnoreInput, sources []string) {
			report := runListing(doctor.Input{FS: treeOf("README.md"), Ignore: ignore})

			Expect(report.Inputs.IgnoreSources).To(Equal(sources))
		},
		Entry("the tree's .gitignore files alone", doctor.IgnoreInput{}, []string{"gitignore_files"}),
		Entry("with .git/info/exclude content", doctor.IgnoreInput{InfoExclude: []byte("x\n")},
			[]string{"gitignore_files", "info_exclude"}),
		Entry("with global excludes content", doctor.IgnoreInput{GlobalExcludes: []byte("x\n")},
			[]string{"gitignore_files", "global_excludes"}),
		Entry("with both, in git's order of precedence", doctor.IgnoreInput{InfoExclude: []byte("x\n"), GlobalExcludes: []byte("y\n")},
			[]string{"gitignore_files", "info_exclude", "global_excludes"}),
		Entry("a caller's matcher", doctor.IgnoreInput{Matcher: &recordingMatcher{}}, []string{"matcher"}),
		Entry("filtering turned off", doctor.IgnoreInput{Disable: true}, []string{}),
	)

	DescribeTable("refuses ignore settings that contradict each other, with a constant reason",
		func(ignore doctor.IgnoreInput) {
			expectInvalidInput(doctor.Input{FS: treeOf("README.md"), Ignore: ignore})

			_, err := doctor.Run(context.Background(), doctor.Input{FS: treeOf("README.md"), Ignore: ignore})
			Expect(err.Error()).To(Equal("doctor: invalid input: invalid ignore settings"))
		},
		Entry("Disable with a matcher", doctor.IgnoreInput{Disable: true, Matcher: &recordingMatcher{}}),
		Entry("Disable with info/exclude content", doctor.IgnoreInput{Disable: true, InfoExclude: []byte("x\n")}),
		Entry("Disable with global excludes content", doctor.IgnoreInput{Disable: true, GlobalExcludes: []byte("x\n")}),
		Entry("a matcher with info/exclude content, which only the built-in matcher reads", doctor.IgnoreInput{
			Matcher: &recordingMatcher{}, InfoExclude: []byte("x\n"),
		}),
		Entry("a matcher with global excludes content", doctor.IgnoreInput{
			Matcher: &recordingMatcher{}, GlobalExcludes: []byte("x\n"),
		}),
	)

	When("Disable is set", func() {
		It("admits every file and never opens a .gitignore", func() {
			recorded := &recordingFS{tree: ignoreTree(map[string]string{".gitignore": "*\n"}, "a.log", "README.md")}

			report := runListing(doctor.Input{FS: recorded, Ignore: doctor.IgnoreInput{Disable: true}})

			Expect(report.Facts.Files).To(Equal([]string{".gitignore", "README.md", "a.log"}))
			Expect(recorded.opened()).To(BeEmpty())
		})
	})

	When("the caller passes a matcher (AC-4.3)", func() {
		It("asks it about every entry by repo path, never reads a .gitignore, and applies only its answers", func() {
			matcher := &recordingMatcher{ignored: map[string]bool{"docs/old.md": true, "out": true}}
			recorded := &recordingFS{tree: fstest.MapFS{
				".gitignore": gitignore("*.md\n"), "docs/old.md": {}, "docs/new.md": {}, "out/x": {}, "src": link("docs"),
			}}

			report := runListing(doctor.Input{FS: recorded, Ignore: doctor.IgnoreInput{Matcher: matcher}})

			Expect(report.Facts.Files).To(Equal([]string{".gitignore", "docs/new.md", "src/new.md", "src/old.md"}))
			Expect(recorded.opened()).To(BeEmpty())
			Expect(matcher.calls).To(ContainElements(
				matcherCall{path: "docs", isDir: true}, matcherCall{path: "out", isDir: true},
				matcherCall{path: "src", isDir: false}, matcherCall{path: "src/old.md", isDir: false},
			))
		})

		It("refuses a matcher that panics, with a constant reason and no panic value", func() {
			_, err := doctor.Run(context.Background(), doctor.Input{
				FS: treeOf("README.md"), Ignore: doctor.IgnoreInput{Matcher: panickingMatcher{}},
			})

			Expect(err).To(MatchError(doctor.ErrInvalidInput))
			Expect(err.Error()).To(Equal("doctor: invalid input: ignore matcher panicked"))
		})
	})

	When("an ignore rule skips an agent file (AC-4.4)", func() {
		It("names it in an ignored-agent-file notice that leaves the run complete, and does not admit it", func() {
			tree := ignoreTree(map[string]string{".gitignore": "CLAUDE.local.md\nnotes.md\n"}, "CLAUDE.local.md", "notes.md", "README.md")

			report := runListing(doctor.Input{FS: tree})

			expectNotices(report, readThoughIgnored("CLAUDE.local.md"))
			Expect(report.Complete).To(BeTrue())
			Expect(report.Facts.AgentFiles).To(BeEmpty())
			Expect(report.Facts.Files).To(Equal([]string{".gitignore", "README.md"}))
		})

		It("gives an ignored folder at an agent location one notice, at the folder, without listing it, where no agent loads a file by its name", func() {
			recorded := &recordingFS{tree: ignoreTree(map[string]string{".gitignore": ".github/\n"}, ".github/instructions/a.instructions.md", "README.md")}

			report := runListing(doctor.Input{FS: recorded})

			expectNotices(report, ignoredAgentFile(".github"))
			Expect(recorded.accessed).NotTo(ContainElement(".github"))
		})

		It("gives an ignored folder below a directory-prefix location a notice, though its name lacks the suffix (review round 1, M1)", func() {
			tree := ignoreTree(map[string]string{".gitignore": ".github/instructions/local/\n"},
				".github/instructions/local/a.instructions.md", "README.md")

			report := runListing(doctor.Input{FS: tree})

			expectNotices(report, ignoredAgentFile(".github/instructions/local"))
			Expect(report.Complete).To(BeTrue())
		})

		It("gives no notice for agent files inside an ignored folder that is not an agent location", func() {
			tree := ignoreTree(map[string]string{".gitignore": "build/\n"}, "build/CLAUDE.md", "README.md")

			report := runListing(doctor.Input{FS: tree})

			expectNotices(report)
			Expect(report.Facts.Files).To(Equal([]string{".gitignore", "README.md"}))
		})
	})

	When("a .gitignore cannot be used", func() {
		It("marks one that cannot be opened unreadable-file, which leaves the run incomplete, and applies none of it", func() {
			fsys := failingPathsFS{
				tree:    ignoreTree(map[string]string{"sub/.gitignore": "*\n"}, "sub/x.md"),
				failing: map[string]error{"open:sub/.gitignore": fs.ErrPermission},
			}

			report := runListing(doctor.Input{FS: fsys})

			expectNotices(report, notice(doctor.NoticeUnreadableFile, "sub/.gitignore", true, reason(doctor.ReasonPermission)))
			Expect(report.Facts.Files).To(Equal([]string{"sub/.gitignore", "sub/x.md"}))
		})

		It("cuts one larger than max_file_bytes with a limit-reached notice and applies none of it", func() {
			tree := ignoreTree(map[string]string{".gitignore": "x.md\n" + strings.Repeat("#", 20) + "\n"}, "x.md")

			report := runListing(doctor.Input{FS: tree, Limits: doctor.Limits{MaxFileBytes: 16}})

			expectNotices(report, limitReached(".gitignore", "max_file_bytes", 16))
			Expect(report.Facts.Files).To(Equal([]string{".gitignore", "x.md"}))
		})

		It("reads one of exactly max_file_bytes whole", func() {
			tree := ignoreTree(map[string]string{".gitignore": "x.md\n"}, "x.md")

			report := runListing(doctor.Input{FS: tree, Limits: doctor.Limits{MaxFileBytes: 5}})

			expectNotices(report)
			Expect(report.Facts.Files).To(Equal([]string{".gitignore"}))
		})
	})

	When("a .gitignore is also an agent file", func() {
		It("opens it once for both its patterns and its check (consensus panel Q16)", func() {
			recorded := &recordingFS{tree: ignoreTree(map[string]string{".claude/.gitignore": "local.json\n"},
				".claude/local.json", ".claude/settings.json")}

			report := runListing(doctor.Input{FS: recorded})

			Expect(recorded.opened()).To(ConsistOf(".claude/.gitignore", ".claude/settings.json"))
			Expect(report.Facts.AgentFiles).To(Equal([]string{".claude/.gitignore", ".claude/settings.json"}))
		})
	})

	When("a link leads to a folder", func() {
		It("matches the copies at the link's path, with the folder's own .gitignore applied there and read once", func() {
			recorded := &recordingFS{tree: fstest.MapFS{
				".gitignore": gitignore("/docs/b.md\n"), "shared/.gitignore": gitignore("*.tmp\n"),
				"shared/a.tmp": {}, "shared/b.md": {}, "shared/c.md": {}, "docs": link("shared"),
			}}

			report := runListing(doctor.Input{FS: recorded})

			Expect(report.Facts.Files).To(Equal([]string{
				".gitignore", "docs/.gitignore", "docs/c.md", "shared/.gitignore", "shared/b.md", "shared/c.md",
			}))
			Expect(slices.DeleteFunc(recorded.opened(), func(name string) bool { return name != "shared/.gitignore" })).
				To(HaveLen(1))
		})

		It("never meets a link inside an ignored folder, so a large linked tree there costs nothing (#1401)", func() {
			tree := fstest.MapFS{".gitignore": gitignore(".venv/\n"), ".venv/lib64": link("lib")}
			for i := range 40 {
				tree[".venv/lib/pkg"+string(rune('a'+i%26))+"/f"+string(rune('a'+i/26))] = &fstest.MapFile{}
			}

			report := runListing(doctor.Input{FS: tree, Limits: doctor.Limits{MaxLinkCopies: 5}})

			expectNotices(report)
			Expect(report.Complete).To(BeTrue())
			Expect(report.Facts.Files).To(Equal([]string{".gitignore"}))
		})
	})

	When("it matches entries against many patterns", func() {
		It("does work that grows with entries times patterns, not faster", func() {
			work := func(files, patterns int) int {
				tree := fstest.MapFS{}
				var lines strings.Builder
				for i := range patterns {
					lines.WriteString("p" + strings.Repeat("x", i) + "*.log\n")
				}
				tree[".gitignore"] = gitignore(lines.String())
				for i := range files {
					tree["d/f"+strings.Repeat("y", i)] = &fstest.MapFile{}
				}
				_, steps, err := doctor.RunCountingWork(context.Background(), doctor.Input{FS: tree})
				Expect(err).NotTo(HaveOccurred())
				return steps
			}

			Expect(work(200, 20)).To(BeNumerically("<=", 2*work(100, 20)+20))
			Expect(work(100, 40)).To(BeNumerically("<=", 2*work(100, 20)+20))
			Expect(work(100, 20)).To(BeNumerically(">=", 100*20), "each pattern tried on each entry counts")
		})
	})
})
