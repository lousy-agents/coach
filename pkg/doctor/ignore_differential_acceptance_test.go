package doctor_test

import (
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// ignoreInputOf passes repo's exclude content, as a caller that wants it applied does.
func ignoreInputOf(repo ignoreRepo) doctor.IgnoreInput {
	in := doctor.IgnoreInput{}
	if repo.infoExclude != "" {
		in.InfoExclude = []byte(repo.infoExclude)
	}
	if repo.globalExcludes != "" {
		in.GlobalExcludes = []byte(repo.globalExcludes)
	}
	return in
}

// expectAgreesWithGit asks git which paths of repo it ignores and checks that the library agrees, path by path, through
// both its ancestor-only matcher and its walk, over the repository on disk and over the same tree in a MapFS. Where
// want is given, git must ignore exactly those paths, so a case where neither side ignores anything cannot pass.
func expectAgreesWithGit(repo ignoreRepo, want []string) {
	staged := stageIgnoreRepo(repo)
	paths := repoPaths(repo.tree)
	gitSays := staged.gitIgnored(paths)
	switch {
	case want == nil:
	case len(want) == 0:
		Expect(gitSays).To(BeEmpty(), "git's own answer")
	default:
		Expect(slices.Sorted(maps.Keys(gitSays))).To(Equal(want), "git's own answer")
	}
	for _, fsys := range []fs.FS{osfsAt(staged.dir), repo.tree} {
		for _, p := range paths {
			Expect(doctor.AncestorIgnored(fsys, ignoreInputOf(repo), p, isRepoDir(repo.tree, p))).
				To(Equal(gitSays[p]), "ancestor-only matcher at %q", p)
		}
		if !holdsFolderLinks(repo.tree) {
			report := runListing(doctor.Input{FS: fsys, Ignore: ignoreInputOf(repo)})
			Expect(report.Facts.Files).To(Equal(admittedFiles(repo.tree, gitSays)), "files the walk admits")
		}
	}
	expectNoCanary(repo.tree, canaryFailingFor(repo.tree, uint64(len(paths))), doctor.Limits{})
}

func holdsFolderLinks(tree fstest.MapFS) bool {
	for name, file := range tree {
		if file.Mode&fs.ModeSymlink != 0 && !linksToFile(tree, name) {
			return true
		}
	}
	return false
}

func gitignore(lines string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(lines)} }

func ignoreTree(ignoreFiles map[string]string, files ...string) fstest.MapFS {
	tree := treeOf(files...)
	for name, lines := range ignoreFiles {
		tree[name] = gitignore(lines)
	}
	return tree
}

func rootIgnore(lines string, files ...string) ignoreRepo {
	return ignoreRepo{tree: ignoreTree(map[string]string{".gitignore": lines}, files...)}
}

var _ = Describe("The built-in git-ignore matcher against git check-ignore --no-index (AC-4.1, AC-4.2, AC-4.6)", func() {
	DescribeTable("ignores exactly the paths git ignores",
		expectAgreesWithGit,
		Entry("a plain name at any depth", rootIgnore("a.log\n", "a.log", "sub/a.log", "sub/b.md"),
			[]string{"a.log", "sub/a.log"}),
		Entry("a later negation re-includes a file", rootIgnore("*.md\n!keep.md\n", "x.md", "keep.md", "sub/keep.md", "sub/y.md"),
			[]string{"sub/y.md", "x.md"}),
		Entry("a leading slash anchors to the .gitignore's folder", rootIgnore("/top.txt\n", "top.txt", "sub/top.txt"),
			[]string{"top.txt"}),
		Entry("a slash in the middle anchors too", rootIgnore("docs/*.md\n", "docs/a.md", "docs/sub/a.md", "x/docs/a.md"),
			[]string{"docs/a.md"}),
		Entry("a trailing slash matches folders only", rootIgnore("build/\n", "build/out.js", "src/build"),
			[]string{"build", "build/out.js"}),
		Entry("a leading **/ matches at any depth", rootIgnore("**/gen\n", "gen/x", "a/b/gen/y", "a/gen.txt"),
			[]string{"a/b/gen", "a/b/gen/y", "gen", "gen/x"}),
		Entry("a trailing /** matches what a folder holds, not the folder", rootIgnore("logs/**\n", "logs/a", "logs/b/c", "other/logs/a"),
			[]string{"logs/a", "logs/b", "logs/b/c"}),
		Entry("a /**/ in the middle matches zero or more folders", rootIgnore("a/**/z\n", "a/z", "a/b/z", "a/b/c/z", "b/a/z"),
			[]string{"a/b/c/z", "a/b/z", "a/z"}),
		Entry("a file below an excluded folder cannot be re-included", rootIgnore("out/\n!out/keep.txt\n", "out/keep.txt", "out/other.txt"),
			[]string{"out", "out/keep.txt", "out/other.txt"}),
		Entry("a file is re-included when only the folder's contents were excluded", rootIgnore("out/*\n!out/keep.txt\n", "out/keep.txt", "out/other.txt"),
			[]string{"out/other.txt"}),
		Entry("a nested .gitignore overrides its parent's", ignoreRepo{tree: ignoreTree(
			map[string]string{".gitignore": "*.tmp\n", "sub/.gitignore": "!keep.tmp\n"},
			"a.tmp", "keep.tmp", "sub/keep.tmp", "sub/b.tmp")},
			[]string{"a.tmp", "keep.tmp", "sub/b.tmp"}),
		Entry("a nested .gitignore anchors at its own folder", ignoreRepo{tree: ignoreTree(
			map[string]string{"sub/.gitignore": "/only\n"}, "only", "sub/only", "sub/deeper/only")},
			[]string{"sub/only"}),
		Entry("\\# and \\! escape a leading # or !, and \\* a star", rootIgnore("\\#hash\n\\!bang\n#comment\nstar\\*\n",
			"#hash", "!bang", "#comment", "comment", "star*", "starx"),
			[]string{"!bang", "#hash", "star*"}),
		Entry("trailing spaces are trimmed unless escaped", rootIgnore("trail   \nkeep\\ \n", "trail", "keep ", "keep"),
			[]string{"keep ", "trail"}),
		Entry("a BOM and CRLF line ends are not part of a pattern", rootIgnore("\ufeffa.txt\r\nb.txt\r\n", "a.txt", "b.txt", "c.txt"),
			[]string{"a.txt", "b.txt"}),
		Entry("bracket expressions, negated and with classes", rootIgnore("[abc].md\n[!x]y\n[[:digit:]]*\n",
			"a.md", "d.md", "zy", "xy", "1file", "file1"),
			[]string{"1file", "a.md", "zy"}),
		Entry("? matches one character but not a slash", rootIgnore("?.c\n", "a.c", "ab.c", "d/a.c"),
			[]string{"a.c", "d/a.c"}),
		Entry("matching is case-sensitive", rootIgnore("*.MD\n", "a.MD", "a.md"),
			[]string{"a.MD"}),
		Entry("names are compared as bytes, so an NFC pattern misses an NFD name", rootIgnore("caf\u00e9\n", "cafe\u0301"),
			[]string{}),
		Entry("info/exclude, then global excludes, rank below every .gitignore", ignoreRepo{
			tree:        ignoreTree(map[string]string{".gitignore": "!b.txt\n"}, "a.txt", "b.txt", "c.txt", "d.md"),
			infoExclude: "*.txt\n!a.txt\n", globalExcludes: "a.txt\nd.md\n",
		}, []string{"c.txt", "d.md"}),
		Entry("a symbolic link is not a folder, so a trailing-slash pattern misses it", ignoreRepo{tree: fstest.MapFS{
			".gitignore": gitignore("build/\nlnk.md\n"), "out/x": {}, "build": link("out"), "real.md": {}, "lnk.md": link("real.md"),
		}}, []string{"lnk.md"}),
		Entry("a symbolic link named .gitignore applies none of its target's patterns", ignoreRepo{tree: fstest.MapFS{
			"sub/real": gitignore("*\n"), "sub/.gitignore": link("real"), "sub/x": {},
		}}, []string{}),
		Entry("a pattern with a slash matches only from its .gitignore's folder", rootIgnore("sub/x\n", "sub/x", "a/sub/x"),
			[]string{"sub/x"}),
		Entry("a name without a slash ignores a folder of that name at any depth", rootIgnore("tmp\n", "tmp/a", "a/tmp/b"),
			[]string{"a/tmp", "a/tmp/b", "tmp", "tmp/a"}),
		Entry("blank, whitespace-only and lone-CR lines match nothing", rootIgnore("\n   \n\r\nx\n", "x", "y"),
			[]string{"x"}),
		Entry("?, * and a bracket never match a slash in a pattern that has one", rootIgnore(
			"d/a?b\nd/a*c\nd/a[/]e\nd/b*\n!d/bx/\n", "d/a/b", "d/axb", "d/a/c", "d/ayzc", "d/a/e", "d/bx/y", "d/bz"),
			[]string{"d/axb", "d/ayzc", "d/bz"}),
		Entry("a ** that does not stand alone between slashes acts as *", rootIgnore("**x\nm/n**\n",
			"ab/b", "ax/y/b", "a/b", "x", "bx", "m/no", "m/n/o"), nil),
		Entry("a malformed bracket or class makes the whole pattern match nothing", rootIgnore("[\n[[:nope:]]a\n[z-a]\nb\\\n",
			"[", "a", "na", "z", "b", "b\\"), nil),
		Entry("a range bound by an escaped character, and a ] first in a bracket", rootIgnore("[\\a-c]x\n[]]y\n[a-]z\n",
			"bx", "]y", "-z", "az"), nil),
		Entry("a range takes both its ends and nothing past them (review round 4, R4-M4)", rootIgnore("[a-c]x\n[0-z]y\n",
			"ax", "cx", "dx", "`x", "0y", "@y", "zy", "{y"), []string{"0y", "@y", "ax", "cx", "zy"}),
		Entry("a range of bytes above 0x7f takes both its ends (review round 4, R4-M4)", rootIgnore("\xc3[\x81-\x90]y\n",
			"\xc3\x80y", "\xc3\x81y", "\xc3\x90y", "\xc3\x91y"), []string{"\xc3\x81y", "\xc3\x90y"}),
		Entry("a negated unknown class makes the whole pattern match nothing (review round 4, R4-L3)", rootIgnore(
			"[![:nope:]]x\n", "ax", "bx"), []string{}),
		Entry("an escaped ] or * inside a bracket is that byte (review round 4, R4-L4)", rootIgnore("[\\]]y\n[\\*]x\n",
			"]y", "y", "*x", "\\x"), []string{"*x", "]y"}),
		classEntries(),
	)

	It("agrees with git on 300 random repositories with nested .gitignore files and exclude content", func() {
		for seed := range uint64(300) {
			By(fmt.Sprintf("seed %d", seed))
			expectAgreesWithGit(randomIgnoreRepo(seed), nil)
		}
	})
})
