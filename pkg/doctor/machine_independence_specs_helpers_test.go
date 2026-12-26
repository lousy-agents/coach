package doctor_test

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// equivalenceSpec checks tree through osfs and fstest.MapFS, at two checkout paths, with HOME and XDG_CONFIG_HOME
// empty and then a developer's (audit items 1, 3 and 7). Each of names must reach the report as its own file; where
// the file system stores two of them as one, the spec cannot be built and skips.
func equivalenceSpec(tree func() fstest.MapFS, names ...string) machineSpec {
	return func() func(checker) {
		isolateHome()
		repo := newScriptedRepo().commit(tree())
		first := repo.checkout(false, "first", "repo")
		second := repo.checkout(false, "second", "elsewhere", "repo")
		skipUnlessStoredApart(first, names)
		home, config := developersHome()
		return func(check checker) {
			want := check(first)

			Expect(reportOf(want).Facts.Files).To(ContainElements(names), "a name the checkout holds is missing from the report")
			Expect(check(second)).To(Equal(want), "a second checkout path gives another report")
			useHome(home, config)
			Expect(check(second)).To(Equal(want), "a developer's HOME and XDG_CONFIG_HOME give another report than empty ones")
			Expect(checkThroughMapFS(first)).To(Equal(want), "an fstest.MapFS copy of the first checkout gives another report")
			Expect(checkThroughMapFS(second)).To(Equal(want), "an fstest.MapFS copy of the second checkout gives another report")
		}
	}
}

// skipUnlessStoredApart skips the spec when the checkout at dir does not list each of names as its own entry, as a
// normalization-insensitive file system lists NFC and NFD forms of one name as one file. It skips in CI too: every CI
// leg today runs on Linux, whose file systems keep both forms, so a leg added on a file system that merges them, such
// as macOS's APFS, skips this entry and runs the rest.
func skipUnlessStoredApart(dir string, names []string) {
	listed := map[string]bool{}
	for _, name := range names {
		entries, err := os.ReadDir(filepath.Join(dir, filepath.FromSlash(path.Dir(name))))
		Expect(err).NotTo(HaveOccurred())
		for _, entry := range entries {
			listed[path.Join(path.Dir(name), entry.Name())] = true
		}
	}
	for _, name := range names {
		if !listed[name] {
			Skip(fmt.Sprintf("this file system does not store %q as a name of its own, so the checkout cannot hold it; a CI leg that must run this entry needs a file system that keeps NFC and NFD names apart", name))
		}
	}
}

// rootNameSpec checks the same tree in checkout folders named proj and tests (audit item 2).
func rootNameSpec() func(checker) {
	isolateHome()
	repo := newScriptedRepo().commit(rootNameTree())
	proj := repo.checkout(false, "first", "proj")
	tests := repo.checkout(false, "second", "tests")
	return func(check checker) {
		want := check(proj)

		Expect(reportOf(want).Facts.AgentFiles).To(ContainElement("fixtures/CLAUDE.md"), "a top-level fixtures folder is skipped")
		Expect(reportOf(want).Facts.AgentFiles).NotTo(ContainElement("tests/fixtures/CLAUDE.md"), "tests/fixtures inside the tree is not skipped")
		Expect(check(tests)).To(Equal(want), "a checkout folder named tests gives another report than one named proj")
	}
}

// absoluteImportSpec checks an import of the first checkout's absolute path there and in a second checkout (audit
// item 4).
func absoluteImportSpec() func(checker) {
	isolateHome()
	repo := newScriptedRepo()
	first := repo.checkoutPath("first", "repo")
	repo.commit(absoluteImportTree(first)).checkout(false, "first", "repo")
	Expect(reportOf(checkThroughOSFS(first)).Facts.Edges).To(HaveLen(1), "the absolute import of %s is not one import", first)
	second := repo.checkout(false, "second", "elsewhere", "repo")
	return func(check checker) {
		want := check(first)

		Expect(reportOf(want).edgeTo(first+"/docs/a.md")).To(Equal([2]string{"absolute", ""}), "an absolute import naming the first checkout is not external there")
		Expect(check(second)).To(Equal(want), "an absolute import gives another report in a second checkout")
	}
}

// unreadableDirectorySpec checks a checkout whose .claude/agents a non-root user cannot list against the same refusal
// made by an fs.FS (audit item 5).
func unreadableDirectorySpec() func(checker) {
	isolateHome()
	dir := newScriptedRepo().commit(unreadableTree()).checkout(false, "first", "repo")
	refused := refusedListingFS{MapFS: copyCheckout(dir, refuseUnlisted), dir: ".claude/agents"}
	agents := filepath.Join(dir, ".claude", "agents")
	Expect(os.Chmod(agents, 0)).To(Succeed())
	DeferCleanup(os.Chmod, agents, os.FileMode(0o755))
	if _, err := os.ReadDir(agents); err == nil {
		skipOrFailListable()
	}
	return func(check checker) {
		got := check(dir)

		Expect(reportOf(got).noticeAt(string(doctor.NoticeUnreadableDirectory), ".claude/agents")).To(BeTrue(), "a directory the user cannot list is not reported")
		Expect(reportOf(got).Complete).To(BeFalse(), "a run that could not list a directory is called complete")
		Expect(got).To(Equal(marshalled(runListing(doctor.Input{FS: refused}))), "the refusal on disk gives another report than the same refusal from an fs.FS")
	}
}

// skipOrFailListable stops a spec whose mode 000 directory the process can still list, as root can. Under
// COACH_REQUIRE_NONROOT=1, which `mise run acceptance-ci-env` and CI's distro-git legs set because they must run the
// spec, that is a failure rather than a skip, so a run that lost its non-root user cannot pass without the spec.
func skipOrFailListable() {
	if required, _ := strconv.ParseBool(os.Getenv("COACH_REQUIRE_NONROOT")); required {
		Fail("this process can list a mode 000 directory, so the unreadable-directory spec cannot run; with COACH_REQUIRE_NONROOT set it must run as a user that cannot, as `mise run acceptance-ci-env` does")
	}
	Skip("this process lists a mode 000 directory, as root does, so the refusal cannot be made; `mise run acceptance-ci-env` runs it as non-root")
}

// backslashSpec checks that a backslash is no separator: one in a Markdown link is part of the name, and one in an import
// ends the path there, though before a space it is a space (audit item 9, #1432; consensus panel round 22).
func backslashSpec() func(checker) {
	isolateHome()
	plain := newScriptedRepo().commit(backslashTree(false)).checkout(false, "first", "repo")
	literal := newScriptedRepo().commit(backslashTree(true)).checkout(false, "first", "repo")
	return func(check checker) {
		report := reportOf(check(plain))

		Expect(report.edgeTo(`docs\a.md`)).To(Equal([2]string{"missing-target", ""}), "a backslash in an import is read as a separator")
		Expect(report.edgeTo("Design Docs/x.md")).To(Equal([2]string{"ok", "Design Docs/x.md"}), "an escaped space in an import is not read as a space")
		Expect(report.brokenReferences()).To(Equal([]placedReference{{path: "CLAUDE.md", line: 3, target: `docs\a.md`}}), "a backslash in a link is read as a separator")
		found := reportOf(check(literal))
		Expect(found.edgeTo(`docs\a.md`)).To(Equal([2]string{"missing-target", ""}), "an import whose path Claude Code ends at the backslash finds the file named with one")
		Expect(found.brokenReferences()).To(BeEmpty(), "a link to a file named with a backslash does not find it")
	}
}

// lineEndingsSpec checks one tree checked out with LF and, by core.autocrlf, with CRLF, with and without a BOM at the
// start of each file (audit item 11).
func lineEndingsSpec() func(checker) {
	isolateHome()
	lf, bom := newScriptedRepo().commit(lineEndingTree(false)), newScriptedRepo().commit(lineEndingTree(true))
	plain, crlf := lf.checkout(false, "lf", "repo"), lf.checkout(true, "crlf", "repo")
	bomLF, bomCRLF := bom.checkout(false, "lf", "repo"), bom.checkout(true, "crlf", "repo")
	expectLFCheckout(plain)
	expectLFCheckout(bomLF)
	expectCRLFCheckout(crlf)
	expectCRLFCheckout(bomCRLF)
	return func(check checker) {
		want := check(plain)

		Expect(reportOf(want).edgeTo("docs/missing.md")).To(Equal([2]string{"missing-target", ""}), "the LF checkout gives the comparison no finding to place")
		Expect(reportOf(want).brokenReferences()).To(HaveLen(3), "the LF checkout gives the comparison no broken reference to place")
		Expect(check(crlf)).To(Equal(want), "a checkout with CRLF line endings gives another report than one with LF")
		Expect(check(bomLF)).To(Equal(want), "files that start with a BOM give another report than files without one")
		Expect(check(bomCRLF)).To(Equal(want), "files with a BOM and CRLF line endings give another report than LF files without one")
	}
}

// expectLFCheckout fails unless git wrote every text file in the checkout with LF line endings and no CR, so the
// line-ending spec cannot pass by comparing two CRLF checkouts, as a system gitattributes file could make them.
func expectLFCheckout(dir string) {
	for name, file := range copyCheckout(dir, refuseUnlisted) {
		if file.Mode.IsRegular() && !strings.HasPrefix(name, ".git/") {
			Expect(string(file.Data)).NotTo(ContainSubstring("\r"), "git wrote %s with a CR", name)
		}
	}
}

// expectCRLFCheckout fails unless git wrote every text file in the checkout with CRLF line endings, so the line-ending
// spec cannot pass by comparing two LF checkouts.
func expectCRLFCheckout(dir string) {
	for name, file := range copyCheckout(dir, refuseUnlisted) {
		if file.Mode.IsRegular() && !strings.HasPrefix(name, ".git/") && strings.Contains(string(file.Data), "\n") {
			Expect(hasCRLF(file.Data)).To(BeTrue(), "git wrote %s without CRLF line endings", name)
		}
	}
}
