package doctor_test

import (
	"errors"
	"io/fs"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Broken references: a target an ignore rule matches", func() {
	DescribeTable("gives no finding, wherever the rule is",
		func(target string, ignores map[string]string) {
			tree := agentsTree("[a]("+target+")\n", nil)
			for name, content := range ignores {
				tree[name] = fileOrLink(content)
			}

			expectNoFindings(runOnce(doctor.Input{FS: tree}))
		},
		Entry("the file itself", "notes.local.md", map[string]string{".gitignore": "*.local.md\n"}),
		Entry("a folder above it that is not there", "build/out/report.md", map[string]string{".gitignore": "build/\n"}),
		Entry("a folder the link names, not there", "coverage", map[string]string{".gitignore": "coverage/\n"}),
		Entry("a folder below one that is not there", "gen/api/x.md", map[string]string{".gitignore": "api/\n"}),
		Entry("a nested .gitignore", "docs/gen/api.md", map[string]string{"docs/.gitignore": "/gen/\n"}),
		Entry("a .gitignore deeper than the walk goes", "1/2/3/4/5/6/7/8/9/10/11/out.md", map[string]string{"1/2/3/4/5/6/7/8/9/10/11/.gitignore": "out.md\n"}),
		Entry("a folder above it that is there", "build/gone.md", map[string]string{".gitignore": "build/\n", "build/x.o": ""}),
		Entry("a folder two above it that is there, with one between that is not", "build/a/gone.md", map[string]string{".gitignore": "build/\n", "build/x.o": ""}),
		Entry("only its reading as an address matches", "out.log#L1", map[string]string{".gitignore": "*.log\n"}),
		Entry("only its reading as written matches", "c#.gen", map[string]string{".gitignore": "*.gen\n"}),
		Entry("only its reading without a line number matches", "logs/out.log:12", map[string]string{".gitignore": "*.log\n"}),
		Entry("a rule on the real path below a link", "latest/gen/x.md", map[string]string{".gitignore": "docs/gen/\n", "latest": "-> docs", "docs/a.md": ""}),
		Entry("a rule for a folder below a link, by the link's own path", "latest/out/x.md", map[string]string{".gitignore": "/latest/out/\n", "latest": "-> docs", "docs/a.md": ""}),
		Entry("a rule for a path below the missing folder a link leads to", "l/x/y.md", map[string]string{".gitignore": "/gone/x/y.md\n", "l": "-> gone"}),
		Entry("a name of 256 characters below an ignored folder", "build/"+strings.Repeat("a", 256), map[string]string{".gitignore": "build/\n"}),
		Entry("a name of 256 characters that a rule matches", strings.Repeat("a", 252)+".log", map[string]string{".gitignore": "*.log\n"}),
		Entry("a ! rule for the name, then a rule for a folder of it", "gone", map[string]string{".gitignore": "!gone\ngone/\n"}),
		Entry("the folder a link on the way leads to holds the rule", "l/../gone.md", map[string]string{"o/.gitignore": "gone.md\n", "l": "-> o/d", "o/d/x.md": ""}),
	)

	DescribeTable("still gives one where no rule matches the target",
		func(target string, ignores map[string]string) {
			tree := agentsTree("[a]("+target+")\n", nil)
			for name, content := range ignores {
				tree[name] = fileOrLink(content)
			}

			Expect(brokenIn(tree)).To(Equal([]string{target}))
		},
		Entry("a rule for another file", "gone.md", map[string]string{".gitignore": "*.log\n"}),
		Entry("a rule that a later one negates", "keep.log", map[string]string{".gitignore": "*.log\n!keep.log\n"}),
		Entry("a rule for a folder of the name of a file above it", "notes/x.md", map[string]string{".gitignore": "notes/\n", "notes": ""}),
		Entry("a rule anchored at the root for a folder of the name of one below it", "docs/gen/x.md", map[string]string{".gitignore": "/gen/\n", "docs/a.md": ""}),
		Entry("the same, where that folder is there", "docs/gen/x.md", map[string]string{".gitignore": "/gen/\n", "docs/gen/a.md": ""}),
		Entry("an anchored rule in the .gitignore of a folder reached through a link", "latest/a/gen/x.md", map[string]string{"docs/.gitignore": "/gen/\n", "docs/a/b.md": "", "latest": "-> docs"}),
		Entry("a rule anchored at the root for a file of its name", "docs/gone.md", map[string]string{".gitignore": "/gone.md\n"}),
		Entry("the same, where its folder is there", "docs/gone.md", map[string]string{".gitignore": "/gone.md\n", "docs/a.md": ""}),
		Entry("a rule in a folder beside it", "docs/gone.md", map[string]string{"other/.gitignore": "*\n"}),
	)

	It("follows Ignore: exclude content and a caller's matcher count, and Disable applies no rule", func() {
		tree := agentsTree("[a](build/gone.md)\n", fstest.MapFS{".gitignore": file("build/\n")})
		plain := agentsTree("[a](build/gone.md)\n", nil)

		expectNoFindings(runOnce(doctor.Input{FS: plain, Ignore: doctor.IgnoreInput{InfoExclude: []byte("build/\n")}}))
		expectNoFindings(runOnce(doctor.Input{FS: plain, Ignore: doctor.IgnoreInput{Matcher: folderMatcher("build")}}))
		expectNoFindings(runOnce(doctor.Input{FS: plain, Ignore: doctor.IgnoreInput{Matcher: fileMatcher("build/gone.md")}}))
		Expect(subjectsOf(runOnce(doctor.Input{FS: tree, Ignore: doctor.IgnoreInput{Disable: true}}), brokenReference)).To(Equal([]string{"build/gone.md"}))
	})

	It("applies a folder's own .gitignore at the path of a link to the folder, as the walk does", func() {
		fsys := newImportRecordingFS(agentsTree("[a](latest/gen/x.md) [b](latest/gone.md)\n", fstest.MapFS{"latest": link("docs"), "docs/.gitignore": file("gen/\n")}))

		report := runOnce(doctor.Input{FS: fsys})

		Expect(subjectsOf(report, brokenReference)).To(Equal([]string{"latest/gone.md"}))
		Expect(fsys.touched("latest/")).To(BeFalse(), "a path through a link reaches the FS")
	})

	It("does not match a rule for a folder against a link to one above the target, as git does not", func() {
		tree := agentsTree("[a](latest/gone.md)\n", fstest.MapFS{".gitignore": file("latest/\n"), "latest": link("docs"), "docs/a.md": file("")})

		Expect(brokenIn(tree)).To(Equal([]string{"latest/gone.md"}))
	})

	It("asks for no .gitignore below a file, or below a link to one, where an FS may give any error", func() {
		fsys := failingPathsFS{
			tree:    agentsTree("[a](notes/x.md) [b](latest/x.md)\n", fstest.MapFS{"notes": file(""), "latest": link("notes")}),
			failing: map[string]error{"lstat:notes/.gitignore": errors.New("not a directory")},
		}

		report := runOnce(doctor.Input{FS: fsys})

		Expect(subjectsOf(report, brokenReference)).To(Equal([]string{"notes/x.md", "latest/x.md"}))
		Expect(report.Notices).To(Equal([]doctor.Notice{checkFailed("AGENTS.md")}))
	})

	It("asks for no .gitignore when Disable applies no rule", func() {
		fsys := failingPathsFS{tree: agentsTree("[a](docs/gone.md)\n", fstest.MapFS{"docs/.gitignore": file("")}), failing: map[string]error{"open:docs/.gitignore": fs.ErrPermission}}

		report := runOnce(doctor.Input{FS: fsys, Ignore: doctor.IgnoreInput{Disable: true}})

		Expect(subjectsOf(report, brokenReference)).To(Equal([]string{"docs/gone.md"}))
		Expect(report.Notices).To(Equal([]doctor.Notice{checkFailed("AGENTS.md")}))
	})

	It("applies nothing from a .gitignore that is a symbolic link, as git does not", func() {
		tree := agentsTree("[a](gone.md)\n", fstest.MapFS{".gitignore": link("rules"), "rules": file("gone.md\n")})

		Expect(brokenIn(tree)).To(Equal([]string{"gone.md"}))
	})

	It("asks a caller's matcher about each path an address names, and never about ., a NUL or a name that is not UTF-8", func() {
		asked := &askedMatcher{}
		tree := agentsTree("[a](svc/gone.md#x) [b](nope/..) [c](a%00b/x.md) [f](n%00/c/d/x.md) [d](%FF/x.md) [e](%FE.md)", fstest.MapFS{"svc/a.md": file("")})

		report := runOnce(doctor.Input{FS: tree, Ignore: doctor.IgnoreInput{Matcher: asked}})

		Expect(subjectsOf(report, brokenReference)).To(Equal([]string{"svc/gone.md#x", "a%00b/x.md", "n%00/c/d/x.md", "%FF/x.md", "%FE.md"}))
		Expect(asked.paths).To(ContainElements("svc", "svc/gone.md"))
		for _, path := range asked.paths {
			Expect(path).NotTo(Or(Equal("."), ContainSubstring("\x00"), ContainSubstring("\xff"), ContainSubstring("\xfe"), HavePrefix(".."), HavePrefix("/")))
		}
	})

	It("asks a caller's matcher about the real path of a target below a link too, and a yes for any folder on it excuses the target (review round 3, R3-L3)", func() {
		tree := agentsTree("[a](link/gone.md)\n", fstest.MapFS{"link": link("real/dir"), "real/dir/a.md": file("")})
		asked := &askedMatcher{}

		Expect(subjectsOf(runOnce(doctor.Input{FS: tree, Ignore: doctor.IgnoreInput{Matcher: asked}}), brokenReference)).To(Equal([]string{"link/gone.md"}))
		Expect(asked.paths).To(ContainElements("link", "link/gone.md", "real", "real/dir", "real/dir/gone.md"))
		expectNoFindings(runOnce(doctor.Input{FS: tree, Ignore: doctor.IgnoreInput{Matcher: fileMatcher("real/dir/gone.md")}}))
		expectNoFindings(runOnce(doctor.Input{FS: tree, Ignore: doctor.IgnoreInput{Matcher: folderMatcher("real")}}))
	})

	It("reads no .gitmodules for an ignored target, and asks the FS about a missing one once", func() {
		fsys := newImportRecordingFS(failingPathsFS{
			tree:    fstest.MapFS{"CLAUDE.md": file("[a](build/x.md) [a](build/x.md)\n"), ".gitignore": file("build/\n"), "build/a": file(""), ".gitmodules": file("")},
			failing: map[string]error{"open:.gitmodules": fs.ErrPermission},
		})

		report := runOnce(doctor.Input{FS: fsys})

		expectNoFindings(report)
		Expect(report.Notices).To(BeEmpty())
		Expect(fsys.calls("lstat:build/x.md")).To(Equal(1))
	})

	It("asks the FS about no path that is not valid UTF-8", func() {
		report := runOnce(doctor.Input{FS: strictPathsFS{agentsTree("[a](%FF/x.md) [b](%FF.md)\n", nil)}})

		Expect(subjectsOf(report, brokenReference)).To(Equal([]string{"%FF/x.md", "%FF.md"}))
	})

	It("still applies the rules when a limit stopped the walk", func() {
		tree := agentsTree("[a](build/gone.md) [b](gone.md)\n", fstest.MapFS{".gitignore": file("build/\n"), "z/a.md": file(""), "z/b.md": file("")})

		report := runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxEntries: 3}})

		Expect(report.Complete).To(BeFalse())
		Expect(subjectsOf(report, brokenReference)).To(Equal([]string{"gone.md"}))
	})
})

// folderMatcher ignores the folder it names, and nothing else, as a caller's own matcher could.
type folderMatcher string

func (f folderMatcher) Ignored(path string, isDir bool) bool { return isDir && path == string(f) }

// fileMatcher ignores the file it names, and no folder.
type fileMatcher string

func (f fileMatcher) Ignored(path string, isDir bool) bool { return !isDir && path == string(f) }

// askedMatcher records the paths it is asked about, and ignores those ignored reports, or none when that is nil.
type askedMatcher struct {
	paths   []string
	ignored func(path string, isDir bool) bool
}

func (a *askedMatcher) Ignored(path string, isDir bool) bool {
	a.paths = append(a.paths, path)
	return a.ignored != nil && a.ignored(path, isDir)
}

// strictPathsFS panics when it is asked about a path fs.ValidPath refuses, as a caller's own FS may.
type strictPathsFS struct{ fstest.MapFS }

func (s strictPathsFS) Lstat(name string) (fs.FileInfo, error) {
	if !fs.ValidPath(name) {
		panic("an invalid path")
	}
	return s.MapFS.Lstat(name)
}

// fileOrLink returns a link for content written "-> target", and a file for any other.
func fileOrLink(content string) *fstest.MapFile {
	if target, found := strings.CutPrefix(content, "-> "); found {
		return link(target)
	}
	return file(content)
}
