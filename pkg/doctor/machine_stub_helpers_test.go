package doctor_test

import (
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	"golang.org/x/text/unicode/norm"
)

// The stubs below are deliberately machine-dependent: each is the library with one machine dependency of the
// TypeScript doctor added back, numbered as in the audit that epic #1363's §11.2 cites. A machine-independence spec
// that passes against the library and fails against its stub tests the dependency it names, not only today's output.

// readsGlobalExcludes applies the machine user's global git excludes, as git check-ignore with --exclude-standard
// does (audit item 1).
func readsGlobalExcludes(dir string) string {
	in := doctor.Input{FS: osfsAt(dir), ListFiles: true}
	if excludes, err := os.ReadFile(filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "git", "ignore")); err == nil {
		in.Ignore.GlobalExcludes = excludes
	}
	return marshalled(runOnce(in))
}

// namesSourcesByHostPath names each ignore source by its absolute path on the machine, as the TypeScript report
// named its intent file (audit item 3).
func namesSourcesByHostPath(dir string) string {
	report := runListing(doctor.Input{FS: osfsAt(dir)})
	for i, source := range report.Inputs.IgnoreSources {
		report.Inputs.IgnoreSources[i] = filepath.Join(dir, filepath.FromSlash(source))
	}
	return marshalled(report)
}

// readsTildeFromHome reads a path that starts with a folder named ~ from the user's home instead, and leaves it out
// when the home has no such file, as fs-safe did (audit item 7).
func readsTildeFromHome(dir string) string {
	tree := copyCheckout(dir, refuseUnlisted)
	for name, file := range tree {
		if !strings.HasPrefix(name, "~/") || !file.Mode.IsRegular() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(os.Getenv("HOME"), filepath.FromSlash(strings.TrimPrefix(name, "~/"))))
		if err != nil {
			delete(tree, name)
			continue
		}
		file.Data = data
	}
	return marshalled(runListing(doctor.Input{FS: tree}))
}

// normalizesNames reports each file under its NFC name, as a doctor that normalized names would, so the NFD form of a
// name that also exists in NFC merges into it (audit item 8, DR-5).
func normalizesNames(dir string) string {
	report := runListing(doctor.Input{FS: osfsAt(dir)})
	for i, name := range report.Facts.Files {
		report.Facts.Files[i] = norm.NFC.String(name)
	}
	slices.Sort(report.Facts.Files)
	report.Facts.Files = slices.Compact(report.Facts.Files)
	return marshalled(report)
}

// skipsFixturesInTests leaves out a top-level fixtures folder when the checkout's own folder is named tests (audit
// item 2).
func skipsFixturesInTests(dir string) string {
	tree := copyCheckout(dir, refuseUnlisted)
	if filepath.Base(dir) == "tests" {
		maps.DeleteFunc(tree, func(name string, _ *fstest.MapFile) bool {
			return name == "fixtures" || strings.HasPrefix(name, "fixtures/")
		})
	}
	return marshalled(runListing(doctor.Input{FS: tree}))
}

// readsAbsoluteImportsInsideCheckout reads an absolute @import that names a path inside the checkout as the file it
// names there (audit item 4).
func readsAbsoluteImportsInsideCheckout(dir string) string {
	return checkRewritten(dir, func(data string) string { return strings.ReplaceAll(data, "@"+escapedImportPath(dir)+"/", "@./") })
}

// emptiesRefusedDirectories turns a directory it cannot list into an empty one, as the TypeScript walk did (audit
// item 5).
func emptiesRefusedDirectories(dir string) string {
	return marshalled(runListing(doctor.Input{FS: copyCheckout(dir, func(string, error) error { return nil })}))
}

// windowsSeparator matches a backslash that does not escape a space.
var windowsSeparator = regexp.MustCompile(`\\([^ ])`)

// readsBackslashAsSeparator reads a backslash in an import as a path separator, as Windows path rules do (audit item 9).
func readsBackslashAsSeparator(dir string) string {
	return checkRewritten(dir, func(data string) string { return windowsSeparator.ReplaceAllString(data, "/$1") })
}

// linkTarget matches a Markdown link from the ] that ends its text.
var linkTarget = regexp.MustCompile(`\]\([^)]*\)`)

// readsLinkBackslashAsSeparator reads a backslash in a Markdown link's target as a path separator, and one in an
// import as part of the name, as a rule with a link resolver of its own could (#1432).
func readsLinkBackslashAsSeparator(dir string) string {
	return checkRewritten(dir, func(data string) string {
		return linkTarget.ReplaceAllStringFunc(data, func(target string) string { return strings.ReplaceAll(target, `\`, "/") })
	})
}

// keepsCarriageReturns ends a line only at LF and keeps its CR as text, shown to the library as DEL (audit item 11).
func keepsCarriageReturns(dir string) string {
	return checkRewritten(dir, func(data string) string { return strings.ReplaceAll(data, "\r\n", "\x7f\n") })
}

// keepsBOM keeps a leading BOM as text, shown to the library as a zero-width space, which is not whitespace to it.
func keepsBOM(dir string) string {
	return checkRewritten(dir, func(data string) string { return strings.Replace(data, "\ufeff", "\u200b", 1) })
}

// checkRewritten runs the library over a copy of the checkout whose markdown files rewrite changed.
func checkRewritten(dir string, rewrite func(string) string) string {
	tree := copyCheckout(dir, refuseUnlisted)
	for name, file := range tree {
		if path.Ext(name) == ".md" && file.Mode.IsRegular() {
			file.Data = []byte(rewrite(string(file.Data)))
		}
	}
	return marshalled(runListing(doctor.Input{FS: tree}))
}
