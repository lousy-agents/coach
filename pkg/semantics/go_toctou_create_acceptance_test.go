package semantics_test

import (
	"github.com/lousy-agents/coach/pkg/semantics"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const goCreateSourceHeader = `package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

`

func goCreateSource(body string) string {
	return goCreateSourceHeader + "func f(path, base string, other error) error {\n" + body + "\n}\n"
}

const goExistsRecommendation = "Don't gate a filesystem operation behind an os.Stat/os.Lstat check on the same path -- the file can be created, removed, or replaced between the check and the act (CWE-367/TOCTOU). Call the operation directly and handle its fs.ErrNotExist (or equivalent) error instead (EAFP-style); for stronger hardening, prefer errors.Is(err, fs.ErrNotExist) over string/type sniffing, and consider os.Root to scope filesystem access and further shrink this race."

const goCreateFixtureBad = `package files

import "os"

// Lock creates a lock file unless one exists. Between the check and the create another process can make the file, and
// both callers believe they hold the lock.
func Lock(path string) error {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		f, err := os.Create(path)
		if err != nil {
			return err
		}
		return f.Close()
	}
	return os.ErrExist
}
`

const goCreateFixtureGood = `package files

import "os"

// Lock creates a lock file, failing if one exists, in one atomic step.
func Lock(path string) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	return f.Close()
}
`

// goCreateRealPairBaseDir quotes cmd/acceptance-ci-env/base_dir.go:22-24 as it stands in Coach's source: the Stat is in
// the preceding statement, the gate is errors.Is, and the act sits in a nested if that shadows err (ruling R3).
const goCreateRealPairBaseDir = `package main

import (
	"errors"
	"io/fs"
	"os"
)

func ownedBase(base string) (string, error) {
	info, err := os.Lstat(base)
	if errors.Is(err, fs.ErrNotExist) {
		if err := os.MkdirAll(base, 0o755); err != nil {
			return "", err
		}
		info, err = os.Lstat(base)
	}
	if err != nil {
		return "", err
	}
	if err := judgeBase(base, info); err != nil {
		return "", err
	}
	return base, nil
}
`

// goCreateRealPairOutputPath quotes internal/codesignalcli/configauthoring/output_path.go:24-27 as it stands in
// Coach's source: the Stat is in the preceding statement, the gate is a compound case of a tagless switch, and the act
// is nested in a call argument.
const goCreateRealPairOutputPath = `package configauthoring

import (
	"fmt"
	"os"
	"path/filepath"
)

func EnsureDefaultSuggestConfigDir(repositoryRootDir string) error {
	dir := filepath.Join(repositoryRootDir, defaultSuggestConfigDir)
	info, err := os.Lstat(dir)
	switch {
	case err != nil && os.IsNotExist(err):
		return unwrapPathError(DefaultSuggestConfigRel, os.Mkdir(dir, 0o755))
	case err != nil:
		return unwrapPathError(defaultSuggestConfigDir, err)
	case info.Mode()&os.ModeSymlink != 0:
		return fmt.Errorf("parent path component %q is a symlink", defaultSuggestConfigDir)
	case !info.IsDir():
		return fmt.Errorf("parent path component %q is not a directory", defaultSuggestConfigDir)
	default:
		return nil
	}
}
`

var _ = Describe("Go TOCTOU missing-then-create detection (GitHub issue #922, CWE-367)", func() {
	var analyzer *semantics.Analyzer

	BeforeEach(func() {
		analyzer = mustAnalyzer()
	})

	DescribeTable("reports a not-exist check on a Stat'd path followed by a create on the same path",
		func(source, act, path string) {
			result := analyzeGoToctou(analyzer, source)

			findings := toctouFindings(result.Findings)
			Expect(findings).To(HaveLen(1))
			finding := findings[0]
			Expect(source[finding.Location.StartByte:finding.Location.EndByte]).To(Equal(act))
			Expect(finding.Name).To(Equal(path))
			Expect(finding.Confidence).To(Equal("medium"))
			Expect(finding.SuggestedSkill).To(Equal("find-bugs"))
			Expect(finding.Evidence).To(ContainSubstring(" ... " + act))
		},
		Entry("the eval fixture's bad file (AC-1, AC-9)", goCreateFixtureBad, "os.Create(path)", "path"),
		Entry("the base_dir.go pair: Stat in the preceding statement, errors.Is gate, nested err shadow (AC-2, R3)", goCreateRealPairBaseDir, "os.MkdirAll(base, 0o755)", "base"),
		Entry("the output_path.go pair: Stat in the preceding statement, compound case gate, act in a call argument (AC-3)", goCreateRealPairOutputPath, "os.Mkdir(dir, 0o755)", "dir"),
		Entry("os.IsNotExist as the initializer's gate (AC-1)", goCreateSource("if _, err := os.Stat(path); os.IsNotExist(err) {\n\t_, err = os.Create(path)\n}\nreturn nil"), "os.Create(path)", "path"),
		Entry("errors.Is(err, fs.ErrNotExist) as the gate", goCreateSource("if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {\n\t_, err = os.Create(path)\n}\nreturn nil"), "os.Create(path)", "path"),
		Entry("errors.Is(err, os.ErrNotExist) as the gate", goCreateSource("if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {\n\t_, err = os.Create(path)\n}\nreturn nil"), "os.Create(path)", "path"),
		Entry("err != nil && os.IsNotExist(err) as the gate", goCreateSource("if _, err := os.Stat(path); err != nil && os.IsNotExist(err) {\n\t_, err = os.Create(path)\n}\nreturn nil"), "os.Create(path)", "path"),
		Entry("os.Lstat as the check", goCreateSource("if _, err := os.Lstat(path); os.IsNotExist(err) {\n\t_, err = os.Create(path)\n}\nreturn nil"), "os.Create(path)", "path"),
		Entry("the Stat bound with = instead of :=", goCreateSource("var err error\nif _, err = os.Stat(path); os.IsNotExist(err) {\n\t_, err = os.Create(path)\n}\nreturn err"), "os.Create(path)", "path"),
		Entry("os.WriteFile as the act", goCreateSource("if _, err := os.Stat(path); os.IsNotExist(err) {\n\treturn os.WriteFile(path, nil, 0o600)\n}\nreturn nil"), "os.WriteFile(path, nil, 0o600)", "path"),
		Entry("os.Mkdir as the act", goCreateSource("if _, err := os.Stat(path); os.IsNotExist(err) {\n\treturn os.Mkdir(path, 0o755)\n}\nreturn nil"), "os.Mkdir(path, 0o755)", "path"),
		Entry("os.MkdirAll as the act", goCreateSource("if _, err := os.Stat(path); os.IsNotExist(err) {\n\treturn os.MkdirAll(path, 0o755)\n}\nreturn nil"), "os.MkdirAll(path, 0o755)", "path"),
		Entry("os.OpenFile with O_CREATE as the act (AC-5)", goCreateSource("if _, err := os.Stat(path); os.IsNotExist(err) {\n\t_, err = os.OpenFile(path, os.O_WRONLY|os.O_CREATE, 0o600)\n}\nreturn nil"), "os.OpenFile(path, os.O_WRONLY|os.O_CREATE, 0o600)", "path"),
		Entry("an act nested in a call argument inside the missing branch", goCreateSource("if _, err := os.Stat(path); os.IsNotExist(err) {\n\treturn wrap(os.Mkdir(path, 0o755))\n}\nreturn nil"), "os.Mkdir(path, 0o755)", "path"),
		Entry("the Stat in the statement immediately before the if (AC-2)", goCreateSource("_, err := os.Stat(path)\nif os.IsNotExist(err) {\n\treturn os.Mkdir(path, 0o755)\n}\nreturn nil"), "os.Mkdir(path, 0o755)", "path"),
		Entry("the Stat and the if on one line, separated by a semicolon", goCreateSource("_, err := os.Stat(path); if os.IsNotExist(err) {\n\treturn os.Mkdir(path, 0o755)\n}\nreturn nil"), "os.Mkdir(path, 0o755)", "path"),
		Entry("a comment between the Stat and the if is not a statement", goCreateSource("_, err := os.Stat(path)\n// the directory may be missing\nif os.IsNotExist(err) {\n\treturn os.Mkdir(path, 0o755)\n}\nreturn nil"), "os.Mkdir(path, 0o755)", "path"),
		Entry("a positive compound case gate in a tagless switch after a preceding Stat (AC-3)", goCreateSource("_, err := os.Stat(path)\nswitch {\ncase err != nil && errors.Is(err, fs.ErrNotExist):\n\treturn os.Mkdir(path, 0o755)\n}\nreturn nil"), "os.Mkdir(path, 0o755)", "path"),
		Entry("a bare positive case gate in a tagless switch after a preceding Stat", goCreateSource("_, err := os.Stat(path)\nswitch {\ncase os.IsNotExist(err):\n\treturn os.Mkdir(path, 0o755)\n}\nreturn nil"), "os.Mkdir(path, 0o755)", "path"),
		Entry("a negated initializer test: the act in the else branch (AC-4)", goCreateSource("if _, err := os.Stat(path); !os.IsNotExist(err) {\n\treturn nil\n} else {\n\treturn os.Mkdir(path, 0o755)\n}"), "os.Mkdir(path, 0o755)", "path"),
		Entry("a negated errors.Is test after a preceding Stat: the act in the else branch (AC-4)", goCreateSource("_, err := os.Stat(path)\nif !errors.Is(err, fs.ErrNotExist) {\n\treturn nil\n} else {\n\treturn os.Mkdir(path, 0o755)\n}"), "os.Mkdir(path, 0o755)", "path"),
	)

	DescribeTable("reports nothing where only one clause of the pattern is missing (AC-7)",
		func(source string) {
			result := analyzeGoToctou(analyzer, source)

			Expect(toctouFindings(result.Findings)).To(BeEmpty())
		},
		Entry("the eval fixture's good file: an atomic O_EXCL create (AC-9)", goCreateFixtureGood),
		Entry("os.OpenFile that also carries O_EXCL (AC-5)", goCreateSource("if _, err := os.Stat(path); os.IsNotExist(err) {\n\t_, err = os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)\n}\nreturn nil")),
		Entry("os.OpenFile without O_CREATE (AC-5)", goCreateSource("if _, err := os.Stat(path); os.IsNotExist(err) {\n\t_, err = os.OpenFile(path, os.O_WRONLY, 0o600)\n}\nreturn nil")),
		Entry("a create whose first argument is a different path text", goCreateSource("if _, err := os.Stat(base); os.IsNotExist(err) {\n\t_, err = os.Create(filepath.Join(base, \"x\"))\n}\nreturn nil")),
		Entry("a not-exist test on a different error variable than the Stat bound", goCreateSource("if _, err := os.Stat(path); os.IsNotExist(other) {\n\t_, err = os.Create(path)\n}\nreturn nil")),
		Entry("another statement between the Stat and the gate", goCreateSource("_, err := os.Stat(path)\nlog(path)\nif os.IsNotExist(err) {\n\t_, err = os.Create(path)\n}\nreturn nil")),
		Entry("the error rebound between the Stat and the gate", goCreateSource("_, err := os.Stat(path)\nerr = recheck(path)\nif os.IsNotExist(err) {\n\t_, err = os.Create(path)\n}\nreturn nil")),
		Entry("the create in the else of a positive gate", goCreateSource("if _, err := os.Stat(path); os.IsNotExist(err) {\n\treturn nil\n} else {\n\t_, err = os.Create(path)\n}\nreturn nil")),
		Entry("the create in the consequence of a negated gate", goCreateSource("if _, err := os.Stat(path); !os.IsNotExist(err) {\n\t_, err = os.Create(path)\n}\nreturn nil")),
		Entry("err != nil alone as the gate", goCreateSource("if _, err := os.Stat(path); err != nil {\n\t_, err = os.Create(path)\n}\nreturn nil")),
		Entry("err == nil as the gate", goCreateSource("if _, err := os.Stat(path); err == nil {\n\t_, err = os.Create(path)\n}\nreturn nil")),
		Entry("a gate that tests for existence instead of absence", goCreateSource("if _, err := os.Stat(path); errors.Is(err, fs.ErrExist) {\n\t_, err = os.Create(path)\n}\nreturn nil")),
		Entry("a Stat whose results are discarded rather than bound", goCreateSource("os.Stat(path)\nif os.IsNotExist(err) {\n\treturn os.Mkdir(path, 0o755)\n}\nreturn nil")),
		Entry("os.CreateTemp, which has no path to check", goCreateSource("if _, err := os.Stat(path); os.IsNotExist(err) {\n\t_, err = os.CreateTemp(path, \"x\")\n}\nreturn nil")),
		Entry("os.MkdirTemp, which has no path to check", goCreateSource("if _, err := os.Stat(path); os.IsNotExist(err) {\n\t_, err = os.MkdirTemp(path, \"x\")\n}\nreturn nil")),
		Entry("os.Symlink, whose path is not the first argument", goCreateSource("if _, err := os.Stat(path); os.IsNotExist(err) {\n\treturn os.Symlink(\"target\", path)\n}\nreturn nil")),
		Entry("os.Link, whose path is not the first argument", goCreateSource("if _, err := os.Stat(path); os.IsNotExist(err) {\n\treturn os.Link(\"old\", path)\n}\nreturn nil")),
		Entry("os.Rename, whose path is not the first argument", goCreateSource("if _, err := os.Stat(path); os.IsNotExist(err) {\n\treturn os.Rename(\"old\", path)\n}\nreturn nil")),
		Entry("an act that the exists-then-act list owns, under a not-exist gate", goCreateSource("if _, err := os.Stat(path); os.IsNotExist(err) {\n\t_, err = os.Open(path)\n}\nreturn nil")),
		Entry("the inverse form: the missing branch returns and the create follows the if", goCreateSource("if _, err := os.Stat(path); os.IsNotExist(err) {\n\treturn err\n}\n_, err := os.Create(path)\nreturn err")),
		Entry("a create in the default clause rather than the gated case", goCreateSource("_, err := os.Stat(path)\nswitch {\ncase os.IsNotExist(err):\n\treturn nil\ndefault:\n\treturn os.Mkdir(path, 0o755)\n}")),
		Entry("a compound negated gate guards an else that is not purely the missing case (R1)", goCreateSource("if _, err := os.Stat(path); err != nil && !os.IsNotExist(err) {\n\treturn err\n} else {\n\treturn os.Mkdir(path, 0o755)\n}")),
		Entry("a negated case gate, because a case has no else (R2)", goCreateSource("_, err := os.Stat(path)\nswitch {\ncase !os.IsNotExist(err):\n\treturn os.Mkdir(path, 0o755)\n}\nreturn nil")),
		Entry("a case that lists several expressions (R2)", goCreateSource("_, err := os.Stat(path)\nswitch {\ncase os.IsNotExist(err), other != nil:\n\treturn os.Mkdir(path, 0o755)\n}\nreturn nil")),
		Entry("a switch whose initializer rebinds the error after the Stat", goCreateSource("_, err := os.Stat(path)\nswitch err := recheck(path); {\ncase os.IsNotExist(err):\n\treturn os.Mkdir(path, 0o755)\n}\nreturn nil")),
		Entry("a not-exist test in the else if of an if whose initializer holds the Stat", goCreateSource("if _, err := os.Stat(path); err == nil {\n\treturn nil\n} else if os.IsNotExist(err) {\n\treturn os.Mkdir(path, 0o755)\n}\nreturn nil")),
		Entry("an if initializer that rebinds the error after a preceding Stat", goCreateSource("_, err := os.Stat(path)\nif err := recheck(path); os.IsNotExist(err) {\n\t_, err = os.Create(path)\n}\nreturn nil")),
		Entry("a switch with a tag variable, whose cases compare against it", goCreateSource("_, err := os.Stat(path)\nswitch other {\ncase os.IsNotExist(err):\n\treturn os.Mkdir(path, 0o755)\n}\nreturn nil")),
		Entry("err != nil joined with || to the not-exist test, whose true branch holds every error", goCreateSource("if _, err := os.Stat(path); err != nil || os.IsNotExist(err) {\n\t_, err = os.Create(path)\n}\nreturn nil")),
		Entry("err == nil joined with && to the not-exist test, which can never be true", goCreateSource("if _, err := os.Stat(path); err == nil && os.IsNotExist(err) {\n\t_, err = os.Create(path)\n}\nreturn nil")),
		Entry("a switch with a tag, whose cases compare against it", goCreateSource("_, err := os.Stat(path)\nswitch false {\ncase os.IsNotExist(err):\n\treturn os.Mkdir(path, 0o755)\n}\nreturn nil")),
		Entry("a create from another package: ioutil.WriteFile", goCreateSource("if _, err := os.Stat(path); os.IsNotExist(err) {\n\treturn ioutil.WriteFile(path, nil, 0o600)\n}\nreturn nil")),
		Entry("a create from another package: a method on a filesystem value", goCreateSource("if _, err := os.Stat(path); os.IsNotExist(err) {\n\t_, err = myfs.Create(path)\n}\nreturn nil")),
		Entry("IsNotExist from another package", goCreateSource("if _, err := os.Stat(path); myerrs.IsNotExist(err) {\n\t_, err = os.Create(path)\n}\nreturn nil")),
		Entry("Is from another package, with the not-exist sentinel", goCreateSource("if _, err := os.Stat(path); xerrors.Is(err, fs.ErrNotExist) {\n\t_, err = os.Create(path)\n}\nreturn nil")),
		Entry("a conjunct that tests another variable against nil", goCreateSource("if _, err := os.Stat(path); other != nil && os.IsNotExist(err) {\n\t_, err = os.Create(path)\n}\nreturn nil")),
		Entry("a conjunct that compares the error with something other than nil", goCreateSource("if _, err := os.Stat(path); err != other && os.IsNotExist(err) {\n\t_, err = os.Create(path)\n}\nreturn nil")),
		Entry("an aliased os import is matched by text, so it is a miss (R4)", goCreateSource("if _, err := ostat.Stat(path); ostat.IsNotExist(err) {\n\t_, err = ostat.Create(path)\n}\nreturn nil")),
	)

	When("the same create is gated by two enclosing not-exist checks on the same path", func() {
		It("emits exactly one finding, at the create", func() {
			source := goCreateSource("if _, err := os.Stat(path); os.IsNotExist(err) {\n\tif _, err := os.Stat(path); os.IsNotExist(err) {\n\t\treturn os.Mkdir(path, 0o755)\n\t}\n}\nreturn nil")

			result := analyzeGoToctou(analyzer, source)

			Expect(toctouFindings(result.Findings)).To(HaveLen(1))
		})
	})

	DescribeTable("recommends a fix that removes the race for the form the act belongs to (AC-6)",
		func(act string, want ...string) {
			source := goCreateSource("if _, err := os.Stat(path); os.IsNotExist(err) {\n\treturn " + act + "\n}\nreturn nil")

			findings := toctouFindings(analyzeGoToctou(analyzer, source).Findings)

			Expect(findings).To(HaveLen(1))
			for _, fragment := range want {
				Expect(findings[0].Recommendation).To(ContainSubstring(fragment))
			}
			Expect(findings[0].Recommendation).NotTo(ContainSubstring("ErrNotExist"))
			Expect(findings[0].Recommendation).NotTo(ContainSubstring("os.Root"))
		},
		Entry("os.Create: create atomically", "wrap(os.Create(path))", "os.O_CREATE|os.O_EXCL|os.O_WRONLY", "fs.ErrExist"),
		Entry("os.WriteFile: create atomically", "os.WriteFile(path, nil, 0o600)", "os.O_CREATE|os.O_EXCL|os.O_WRONLY", "fs.ErrExist"),
		Entry("os.OpenFile with O_CREATE: create atomically", "wrap(os.OpenFile(path, os.O_CREATE, 0o600))", "os.O_CREATE|os.O_EXCL|os.O_WRONLY", "fs.ErrExist"),
		Entry("os.Mkdir: call it directly and treat ErrExist as the existing case", "os.Mkdir(path, 0o755)", "os.Mkdir directly", "fs.ErrExist"),
		Entry("os.MkdirAll: drop the check", "os.MkdirAll(path, 0o755)", "already succeeds when the directory exists", "remove the check"),
	)

	DescribeTable("keeps the exists-then-act finding when both forms match the same act, whichever gate encloses the other (AC-8)",
		func(source string) {
			findings := toctouFindings(analyzeGoToctou(analyzer, source).Findings)

			Expect(findings).To(HaveLen(1))
			Expect(findings[0].Recommendation).To(Equal(goExistsRecommendation))
		},
		Entry("a missing gate in an initializer outside an exists gate", goCreateSource("if _, err := os.Stat(path); os.IsNotExist(err) {\n\tif _, err := os.Stat(path); err == nil {\n\t\t_, _ = os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)\n\t}\n}\nreturn nil")),
		Entry("a missing gate on a preceding Stat outside an exists gate", goCreateSource("_, err := os.Stat(path)\nif os.IsNotExist(err) {\n\tif _, err := os.Stat(path); err == nil {\n\t\t_, _ = os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)\n\t}\n}\nreturn nil")),
		Entry("a missing switch case outside an exists gate", goCreateSource("_, err := os.Stat(path)\nswitch {\ncase os.IsNotExist(err):\n\tif _, err := os.Stat(path); err == nil {\n\t\t_, _ = os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)\n\t}\n}\nreturn nil")),
		Entry("the else of a negated gate outside an exists gate", goCreateSource("if _, err := os.Stat(path); !os.IsNotExist(err) {\n\treturn nil\n} else {\n\tif _, err := os.Stat(path); err == nil {\n\t\t_, _ = os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)\n\t}\n}\nreturn nil")),
		Entry("an exists gate outside a missing gate", goCreateSource("if _, err := os.Stat(path); err == nil {\n\tif _, err := os.Stat(path); os.IsNotExist(err) {\n\t\t_, _ = os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)\n\t}\n}\nreturn nil")),
	)

	DescribeTable("takes the evidence from the outermost gate of the form that owns the act",
		func(source, check string) {
			findings := toctouFindings(analyzeGoToctou(analyzer, source).Findings)

			Expect(findings).To(HaveLen(1))
			Expect(findings[0].Evidence).To(HavePrefix(check + " ... "))
		},
		Entry("two exists gates: the outer one",
			goCreateSource("if _, err := os.Stat(path); err == nil {\n\tif _, err := os.Lstat(path); err == nil {\n\t\t_, _ = os.Open(path)\n\t}\n}\nreturn nil"),
			"os.Stat(path)"),
		Entry("two missing gates: the outer one",
			goCreateSource("if _, err := os.Stat(path); os.IsNotExist(err) {\n\tif _, err := os.Lstat(path); os.IsNotExist(err) {\n\t\treturn os.Mkdir(path, 0o755)\n\t}\n}\nreturn nil"),
			"os.Stat(path)"),
		Entry("a missing gate around two exists gates: the outer exists gate",
			goCreateSource("if _, err := os.Lstat(path); os.IsNotExist(err) {\n\tif _, err := os.Stat(path); err == nil {\n\t\tif _, err := os.Lstat(path); err == nil {\n\t\t\t_, _ = os.OpenFile(path, os.O_CREATE, 0o600)\n\t\t}\n\t}\n}\nreturn nil"),
			"os.Stat(path)"),
	)

	When("the existing exists-then-act form is analyzed alongside the new one (AC-8)", func() {
		It("still reports every act of the existing list with its original recommendation", func() {
			for _, act := range []string{"os.Open(path)", "os.OpenFile(path, os.O_CREATE|os.O_EXCL, 0o600)", "os.Remove(path)", "os.RemoveAll(path)", "os.ReadFile(path)"} {
				source := goCreateSource("if _, err := os.Stat(path); err == nil {\n\t_ = " + act + "\n}\nreturn nil")

				findings := toctouFindings(analyzeGoToctou(analyzer, source).Findings)

				Expect(findings).To(HaveLen(1), act)
				Expect(findings[0].Recommendation).To(Equal(goExistsRecommendation), act)
			}
		})
	})
})
