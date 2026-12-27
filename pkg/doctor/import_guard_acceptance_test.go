package doctor_test

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const libraryRoot = "."

func plantFile(dir, rel, source string) {
	path := filepath.Join(dir, filepath.FromSlash(rel))
	Expect(os.MkdirAll(filepath.Dir(path), 0o755)).To(Succeed())
	Expect(os.WriteFile(path, []byte(source), 0o644)).To(Succeed())
}

func importing(pkg, path string) string { return "package " + pkg + "\nimport _ \"" + path + "\"\n" }

func offAllowlist(rel, path string) string {
	return rel + ` imports "` + path + `", which is not on its package's standard-library allowlist`
}

const yamlParser = yamlParserModule

func notInStandardLibrary(rel, path string) string {
	return rel + ` imports "` + path + `", which is not in the standard library`
}

func expectGuardReports(rel, source, want string) {
	dir := GinkgoT().TempDir()
	plantFile(dir, rel, source)

	Expect(scanLibraryCode(dir)).To(ContainElement(want))
}

func expectGuardSilent(rel, source string) {
	dir := GinkgoT().TempDir()
	plantFile(dir, rel, source)

	Expect(scanLibraryCode(dir)).To(BeEmpty())
}

// selectorUse plants one use of pkg.name in osfs, where every rule on selectors holds.
func selectorUse(pkg, name string) TableEntry {
	source := "package osfs\nimport \"" + pkg + "\"\nvar _ = " + pkg + "." + name + "\n"
	return Entry(pkg+"."+name, "osfs/planted.go", source, "osfs/planted.go uses "+pkg+"."+name)
}

func nonGoSource(ext string) TableEntry {
	return Entry(ext, "planted"+ext, "", "planted"+ext+" is not Go source, so the guard cannot check it")
}

func rootMethod(call, name string) TableEntry {
	source := "package osfs\nimport \"os\"\nfunc f(root *os.Root) { " + call + " }\n"
	return Entry(name, "osfs/planted.go", source, "osfs/planted.go uses ."+name+", which osfs may not use")
}

var _ = Describe("the library's import guard", func() {
	When("osfs uses any banned selector", func() {
		DescribeTable("reports it (AC-1.6)", expectGuardReports,
			selectorUse("fmt", "Print"), selectorUse("fmt", "Printf"), selectorUse("fmt", "Println"),
			selectorUse("fmt", "Fprint"), selectorUse("fmt", "Fprintf"), selectorUse("fmt", "Fprintln"),
			selectorUse("fmt", "Scan"), selectorUse("fmt", "Scanf"), selectorUse("fmt", "Scanln"),
			selectorUse("context", "WithTimeout"), selectorUse("context", "WithTimeoutCause"),
			selectorUse("context", "WithDeadline"), selectorUse("context", "WithDeadlineCause"),
			selectorUse("os", "Stdout"), selectorUse("os", "Stderr"), selectorUse("os", "Stdin"),
		)
	})

	When("a package holds a file of any non-Go source kind", func() {
		DescribeTable("reports it", expectGuardReports,
			nonGoSource(".s"), nonGoSource(".S"), nonGoSource(".sx"), nonGoSource(".syso"), nonGoSource(".c"),
			nonGoSource(".cc"), nonGoSource(".cpp"), nonGoSource(".cxx"), nonGoSource(".h"), nonGoSource(".hh"),
			nonGoSource(".hpp"), nonGoSource(".hxx"), nonGoSource(".m"), nonGoSource(".f"), nonGoSource(".F"),
			nonGoSource(".for"), nonGoSource(".f90"), nonGoSource(".swig"), nonGoSource(".swigcxx"),
		)
	})

	When("osfs calls a method on a value that writes, changes the disk or exposes the host", func() {
		DescribeTable("reports it, because osfs may use only what reading through os.Root needs (AC-5.7, DR-22)", expectGuardReports,
			rootMethod(`_ = root.WriteFile("x", nil, 0o600)`, "WriteFile"),
			rootMethod(`_ = root.RemoveAll("y")`, "RemoveAll"),
			rootMethod(`_, _ = root.Create("x")`, "Create"),
			rootMethod(`_ = root.Chmod("x", 0o600)`, "Chmod"),
			rootMethod(`_ = root.Symlink("a", "b")`, "Symlink"),
			rootMethod(`_ = root.Rename("a", "b")`, "Rename"),
			rootMethod(`_ = root.Name()`, "Name"),
			rootMethod(`f, _ := root.Open("x"); _ = f.Fd()`, "Fd"),
		)
	})

	When("it scans pkg/doctor and pkg/doctor/osfs", func() {
		It("finds no banned import, use or non-Go source in the library's package files (AC-1.2, AC-1.6, AC-9.5)", func() {
			Expect(scanLibraryCode(libraryRoot)).To(BeEmpty())
		})

		It("finds only standard-library and already-required modules in the test code (AC-9.5)", func() {
			Expect(scanTestImports(libraryRoot)).To(BeEmpty())
		})
	})

	When("a library file imports a standard-library package off its allowlist", func() {
		DescribeTable("reports it (AC-1.2, DR-1)",
			func(path string) {
				expectGuardReports("planted.go", importing("doctor", path), offAllowlist("planted.go", path))
			},
			Entry(nil, "os"), Entry(nil, "os/exec"), Entry(nil, "os/user"), Entry(nil, "os/signal"),
			Entry(nil, "net"), Entry(nil, "net/http"), Entry(nil, "syscall"), Entry(nil, "syscall/js"),
			Entry(nil, "math/rand"), Entry(nil, "math/rand/v2"), Entry(nil, "crypto/rand"), Entry(nil, "hash/maphash"),
			Entry(nil, "time"), Entry(nil, "runtime"), Entry(nil, "runtime/debug"), Entry(nil, "mime"),
			Entry(nil, "log"), Entry(nil, "log/slog"), Entry(nil, "log/syslog"), Entry(nil, "flag"), Entry(nil, "plugin"),
			Entry(nil, "path/filepath"), Entry(nil, "io/ioutil"), Entry(nil, "reflect"), Entry(nil, "unsafe"),
			Entry(nil, "go/build"), Entry(nil, "crypto/tls"),
		)

		It("reports cgo's import \"C\"", func() {
			expectGuardReports("planted.go", "package doctor\nimport \"C\"\n", offAllowlist("planted.go", "C"))
		})
	})

	When("a library file makes a banned use", func() {
		DescribeTable("reports it (AC-1.6, DR-13)", expectGuardReports,
			Entry("fmt.Print", "planted.go", "package doctor\nimport \"fmt\"\nfunc f() { fmt.Print() }\n", "planted.go uses fmt.Print"),
			Entry("fmt.Printf", "planted.go", "package doctor\nimport \"fmt\"\nfunc f() { fmt.Printf(\"\") }\n", "planted.go uses fmt.Printf"),
			Entry("fmt.Println through an alias", "planted.go", "package doctor\nimport out \"fmt\"\nfunc f() { out.Println() }\n", "planted.go uses fmt.Println"),
			Entry("fmt.Fprintf", "planted.go", "package doctor\nimport (\n\"fmt\"\n\"io\"\n)\nfunc f(w io.Writer) { fmt.Fprintf(w, \"\") }\n", "planted.go uses fmt.Fprintf"),
			Entry("context.WithTimeout", "planted.go", "package doctor\nimport \"context\"\nvar _, _ = context.WithTimeout(context.Background(), 1)\n", "planted.go uses context.WithTimeout"),
			Entry("context.WithDeadline as a method value", "planted.go", "package doctor\nimport \"context\"\nvar _ = context.WithDeadline\n", "planted.go uses context.WithDeadline"),
			Entry("time.Now in the overlay package, which may name time.Time alone", "internal/overlay/planted.go",
				"package overlay\nimport \"time\"\nvar _ = time.Now\n", "internal/overlay/planted.go uses time.Now, which the library may not use"),
			Entry("the print builtin", "planted.go", "package doctor\nfunc f() { print() }\n", "planted.go uses print"),
			Entry("the println builtin", "planted.go", "package doctor\nfunc f() { println() }\n", "planted.go uses println"),
			Entry("fmt.Scanln, which reads stdin", "planted.go", "package doctor\nimport \"fmt\"\nfunc f() { fmt.Scanln() }\n", "planted.go uses fmt.Scanln"),
			Entry("a parenthesised println", "planted.go", "package doctor\nfunc f() { (println)() }\n", "planted.go uses println"),
			Entry("a dot import of fmt", "planted.go", "package doctor\nimport . \"fmt\"\nfunc f() { Println() }\n", `planted.go dot-imports "fmt", which would hide a banned use`),
			Entry("a dot import of context", "planted.go", "package doctor\nimport . \"context\"\nvar _ = Background\n", `planted.go dot-imports "context", which would hide a banned use`),
		)
	})

	When("a library file could reach host data through what an FS returns", func() {
		DescribeTable("reports it, because a file's host path, owner or local time must never reach a report (DR-3, DR-4)", expectGuardReports,
			Entry("FileInfo.Sys, which holds the owner's user and group ids", "planted.go",
				"package doctor\nimport \"io/fs\"\nfunc f(i fs.FileInfo) { _ = i.Sys() }\n", "planted.go uses .Sys, which could reach host data"),
			Entry("FileInfo.ModTime, which is in the machine's time zone", "planted.go",
				"package doctor\nimport \"io/fs\"\nfunc f(i fs.FileInfo) { _ = i.ModTime() }\n", "planted.go uses .ModTime, which could reach host data"),
			Entry("errors.As, which reaches a *fs.PathError's host path", "planted.go",
				"package doctor\nimport \"errors\"\nfunc f(err error) { var target error; _ = errors.As(err, &target) }\n", "planted.go uses errors.As, which could reach host data"),
			Entry("errors.AsType", "planted.go",
				"package doctor\nimport \"errors\"\nvar _ = errors.AsType\n", "planted.go uses errors.AsType, which could reach host data"),
			Entry("fs.PathError in the overlay package, where it is not one that the package makes", "internal/overlay/planted.go",
				"package overlay\nimport \"io/fs\"\nfunc f(err *fs.PathError) error { return &fs.PathError{Path: err.Path} }\n",
				"internal/overlay/planted.go uses io/fs.PathError, which could reach host data"),
			Entry("fs.PathError made outside the overlay package", "planted.go",
				"package doctor\nimport \"io/fs\"\nvar _ = fs.PathError{}\n", "planted.go uses io/fs.PathError, which could reach host data"),
			Entry("a type assertion to an inline interface with a method that any package may have beside one of its own", "planted.go",
				"package doctor\nfunc f(v any) { _, _ = v.(interface{ own() string; Name() string }) }\n",
				"planted.go type-asserts to a type outside io and io/fs's interfaces, which could reach host data"),
			Entry("fs.PathError, whose Path an FS may fill with a host path", "planted.go",
				"package doctor\nimport \"io/fs\"\nvar _ *fs.PathError\n", "planted.go uses io/fs.PathError, which could reach host data"),
			Entry("an error's text, which os.DirFS fills with the host path", "planted.go",
				"package doctor\nfunc f(err error) string { return err.Error() }\n", "planted.go uses .Error, which could reach host data"),
			Entry("an error's wrapped error", "planted.go",
				"package doctor\nfunc f(err interface{ Unwrap() error }) error { return err.Unwrap() }\n", "planted.go uses .Unwrap, which could reach host data"),
			Entry("fs.FormatFileInfo, which writes the local-time ModTime", "planted.go",
				"package doctor\nimport \"io/fs\"\nvar _ = fs.FormatFileInfo\n", "planted.go uses io/fs.FormatFileInfo, which could reach host data"),
			Entry("fs.FormatDirEntry", "planted.go",
				"package doctor\nimport \"io/fs\"\nvar _ = fs.FormatDirEntry\n", "planted.go uses io/fs.FormatDirEntry, which could reach host data"),
			Entry("json.Marshal, which would encode an error or FileInfo whole", "planted.go",
				"package doctor\nimport \"encoding/json\"\nvar _, _ = json.Marshal(nil)\n", "planted.go uses encoding/json.Marshal, which could reach host data"),
			Entry("json.NewEncoder", "planted.go",
				"package doctor\nimport \"encoding/json\"\nvar _ = json.NewEncoder\n", "planted.go uses encoding/json.NewEncoder, which could reach host data"),
			Entry("a dot import of errors, which would hide errors.As", "planted.go",
				"package doctor\nimport . \"errors\"\nvar _ = Is\n", `planted.go dot-imports "errors", which could reach host data`),
			Entry("a dot import of io/fs", "planted.go",
				"package doctor\nimport . \"io/fs\"\nvar _ FS\n", `planted.go dot-imports "io/fs", which could reach host data`),
			Entry("a type assertion to an interface that reaches a file's host name", "planted.go",
				"package doctor\nimport \"io/fs\"\nfunc f(file fs.File) { _, _ = file.(interface{ Name() string }) }\n",
				"planted.go type-asserts to a type outside io and io/fs's interfaces, which could reach host data"),
			Entry("a type assertion to an inline interface with a method that returns a string", "planted.go",
				"package doctor\nfunc f(v any) { _, _ = v.(interface{ Name() string }) }\n",
				"planted.go type-asserts to a type outside io and io/fs's interfaces, which could reach host data"),
			Entry("a type assertion to an inline interface with a method that takes a callback, which the value could call with its data", "planted.go",
				"package doctor\nfunc f(v any) { _, _ = v.(interface{ Each(func(string)) bool }) }\n",
				"planted.go type-asserts to a type outside io and io/fs's interfaces, which could reach host data"),
			Entry("a type assertion to an inline interface that returns a bool and a string", "planted.go",
				"package doctor\nfunc f(v any) { _, _ = v.(interface{ Pair() (bool, string) }) }\n",
				"planted.go type-asserts to a type outside io and io/fs's interfaces, which could reach host data"),
			Entry("a type assertion to an inline interface that embeds another", "planted.go",
				"package doctor\nimport \"io/fs\"\nfunc f(v any) { _, _ = v.(interface{ fs.File; Ok() bool }) }\n",
				"planted.go type-asserts to a type outside io and io/fs's interfaces, which could reach host data"),
			Entry("a type switch case naming an inline interface with a method that returns a string", "planted.go",
				"package doctor\nfunc f(v any) { switch v.(type) { case interface{ Name() string }: } }\n",
				"planted.go type-asserts to a type outside io and io/fs's interfaces, which could reach host data"),
			Entry("a type switch case naming a local type", "planted.go",
				"package doctor\ntype named interface{ Name() string }\nfunc f(v any) { switch v.(type) { case named: } }\n",
				"planted.go type-asserts to a type outside io and io/fs's interfaces, which could reach host data"),
			Entry("a type assertion to an io/fs type that is not one of its interfaces", "planted.go",
				"package doctor\nimport \"io/fs\"\nfunc f(err error) { _, _ = err.(*fs.PathError) }\n",
				"planted.go type-asserts to a type outside io and io/fs's interfaces, which could reach host data"),
			Entry("fmt.Sprint of an error, which writes its text", "planted.go",
				"package doctor\nimport \"fmt\"\nfunc f(err error) string { return fmt.Sprint(err) }\n",
				"planted.go passes fmt.Sprint a value the library did not make, which could reach host data"),
			Entry("fmt.Sprintf of a FileInfo, which writes its owner and local time", "planted.go",
				"package doctor\nimport (\n\"fmt\"\n\"io/fs\"\n)\nfunc f(i fs.FileInfo) string { return fmt.Sprintf(\"%+v\", i) }\n",
				"planted.go passes fmt.Sprintf a value the library did not make, which could reach host data"),
			Entry("fmt.Errorf of an error", "planted.go",
				"package doctor\nimport \"fmt\"\nfunc f(err error) error { return fmt.Errorf(\"%v\", err) }\n",
				"planted.go passes fmt.Errorf a value the library did not make, which could reach host data"),
			Entry("fmt.Append of a FileInfo", "planted.go",
				"package doctor\nimport (\n\"fmt\"\n\"io/fs\"\n)\nfunc f(i fs.FileInfo) []byte { return fmt.Append(nil, i) }\n",
				"planted.go passes fmt.Append a value the library did not make, which could reach host data"),
			Entry("fmt.Sprintf with a format the library did not write", "planted.go",
				"package doctor\nimport \"fmt\"\nfunc f(format string) string { return fmt.Sprintf(format) }\n",
				"planted.go passes fmt.Sprintf a value the library did not make, which could reach host data"),
			Entry("a spec_ file that is not one of the spec decoders (review round 3)", "spec_planted.go",
				"package doctor\nimport \"fmt\"\nfunc f(name string, err error) error { return fmt.Errorf(\"%s: %w\", name, err) }\n",
				"spec_planted.go passes fmt.Errorf a value the library did not make, which could reach host data"),
			Entry("recover()'s value outside callReturned (review round 3)", "planted.go",
				"package doctor\nimport \"fmt\"\nfunc f() (err error) { defer func() { err = fmt.Errorf(\"%v\", recover()) }(); return nil }\n",
				"planted.go passes fmt.Errorf a value the library did not make, which could reach host data"),
			Entry("a formatter used as a value (review round 3)", "planted.go",
				"package doctor\nimport \"fmt\"\nvar format = fmt.Sprint\n",
				"planted.go uses fmt.Sprint as a value, which could reach host data"),
			Entry("a local variable named like a sentinel (review round 3)", "planted.go",
				"package doctor\nimport \"fmt\"\nfunc f(err error) error { ErrLocal := err; return fmt.Errorf(\"%w\", ErrLocal) }\n",
				"planted.go passes fmt.Errorf a value the library did not make, which could reach host data"),
			Entry("a range variable named like a sentinel (review round 4)", "planted.go",
				"package doctor\nimport \"fmt\"\nfunc f(errs []error) error { for _, ErrEach := range errs { return fmt.Errorf(\"%w\", ErrEach) }; return nil }\n",
				"planted.go passes fmt.Errorf a value the library did not make, which could reach host data"),
			Entry("a package variable named like a sentinel that holds an FS error (review round 4)", "planted.go",
				"package doctor\nimport (\n\"fmt\"\n\"io/fs\"\n)\nvar ErrHost error\nfunc f(fsys fs.FS) error { _, ErrHost = fs.Stat(fsys, \".\"); return fmt.Errorf(\"%w\", ErrHost) }\n",
				"planted.go passes fmt.Errorf a value the library did not make, which could reach host data"),
			Entry("a sentinel made by errors.New that a function reassigns (review round 4)", "planted.go",
				"package doctor\nimport (\n\"errors\"\n\"fmt\"\n)\nvar ErrMoved = errors.New(\"x\")\nfunc g(err error) { ErrMoved = err }\nfunc f() error { return fmt.Errorf(\"%w\", ErrMoved) }\n",
				"planted.go passes fmt.Errorf a value the library did not make, which could reach host data"),
			Entry("recover()'s value in a callReturned that is not the walker's (review round 4)", "planted.go",
				"package doctor\nimport \"fmt\"\nfunc callReturned() (err error) { defer func() { err = fmt.Errorf(\"%v\", recover()) }(); return nil }\n",
				"planted.go passes fmt.Errorf a value the library did not make, which could reach host data"),
			Entry("link text passed to a spec decoder's require from outside the decoders (review round 5)", "planted.go",
				"package doctor\nimport \"io/fs\"\nfunc f(fsys fs.FS) error { text, err := fs.ReadLink(fsys, \"x\"); return firstUnmet(require(false, \"link %s: %w\", text, err)) }\n",
				"planted.go passes require a value the library did not make, which could reach host data"),
			Entry("an FS error returned through a spec decoder's eachUnmet from outside the decoders (review round 5)", "planted.go",
				"package doctor\nimport \"io/fs\"\nfunc f(fsys fs.FS) error { return eachUnmet(\"x\", []string{\"a\"}, func(s string) error { _, err := fs.Stat(fsys, s); return err }) }\n",
				"planted.go passes eachUnmet a value the library did not make, which could reach host data"),
			Entry("a sentinel reassigned through its address (review round 5)", "planted.go",
				"package doctor\nimport (\n\"errors\"\n\"fmt\"\n)\nvar ErrZZ = errors.New(\"x\")\nfunc g(err error) { p := &ErrZZ; *p = err }\nfunc f() error { return fmt.Errorf(\"%w\", ErrZZ) }\n",
				"planted.go passes fmt.Errorf a value the library did not make, which could reach host data"),
			Entry("a sentinel reassigned in parentheses (review round 5)", "planted.go",
				"package doctor\nimport (\n\"errors\"\n\"fmt\"\n)\nvar ErrZZ = errors.New(\"x\")\nfunc g(err error) { (ErrZZ) = err }\nfunc f() error { return fmt.Errorf(\"%w\", ErrZZ) }\n",
				"planted.go passes fmt.Errorf a value the library did not make, which could reach host data"),
			Entry("recover()'s value even in the walker's callReturned, as Run's errors hold only constant reasons (consensus panel Q18b)", "planted.go",
				"package doctor\nimport \"fmt\"\ntype walker struct{}\nfunc (w *walker) callReturned() (err error) { defer func() { err = fmt.Errorf(\"%v\", recover()) }(); return nil }\n",
				"planted.go passes fmt.Errorf a value the library did not make, which could reach host data"),
			Entry("a parameter named like a sentinel (review round 3)", "planted.go",
				"package doctor\nimport \"fmt\"\nfunc f(ErrParam error) error { return fmt.Errorf(\"%w\", ErrParam) }\n",
				"planted.go passes fmt.Errorf a value the library did not make, which could reach host data"),
		)

		DescribeTable("does not report a use that reaches no host data", expectGuardSilent,
			Entry("a type assertion to fs.ReadLinkFS", "planted.go",
				"package doctor\nimport \"io/fs\"\nfunc f(fsys fs.FS) { _, _ = fsys.(fs.ReadLinkFS) }\n"),
			Entry("a type assertion to a predeclared type", "planted.go", "package doctor\nfunc f(v any) { _, _ = v.(string) }\n"),
			Entry("a type assertion to an interface whose methods take nothing and return only a bool, as asking a rule whether it is file-local does", "planted.go",
				"package doctor\nfunc f(v any) { _, _ = v.(interface{ FileLocal() bool }) }\n"),
			Entry("a type switch over io interfaces", "planted.go",
				"package doctor\nimport \"io\"\nfunc f(v any) { switch v.(type) { case io.Reader, nil: } }\n"),
			Entry("osfs's own Close", "osfs/planted.go", "package osfs\nimport \"os\"\nfunc f(root *os.Root) { _ = root.Close() }\n"),
			Entry("fmt.Errorf wrapping a library sentinel with a constant message", "planted.go",
				"package doctor\nimport (\n\"errors\"\n\"fmt\"\n)\nvar ErrX = errors.New(\"x\")\nfunc f() error { return fmt.Errorf(\"%w: y %d\", ErrX, 3) }\n"),
			Entry("a spec decoder's fmt.Errorf, which sees only the embedded spec data", "spec_catalog.go",
				"package doctor\nimport \"fmt\"\nfunc f(name string, err error) error { return fmt.Errorf(\"%s: %w\", name, err) }\n"),
		)
	})

	When("a library package holds a file the guard cannot read, or imports outside the library", func() {
		DescribeTable("reports it (AC-1.2, AC-9.5)", expectGuardReports,
			Entry("assembly", "zz_amd64.s", "TEXT ·f(SB),0,$0\n", "zz_amd64.s is not Go source, so the guard cannot check it"),
			Entry("a C file", "rules/helper.c", "int f(void) { return 0; }\n", "rules/helper.c is not Go source, so the guard cannot check it"),
			Entry("a module outside the standard library", "planted.go", importing("doctor", "github.com/onsi/gomega"), `planted.go imports "github.com/onsi/gomega", which is not in the standard library`),
			Entry("another coach package", "planted.go", importing("doctor", "github.com/lousy-agents/coach/pkg/domain"), `planted.go imports "github.com/lousy-agents/coach/pkg/domain", which is not in the standard library`),
			Entry("a path that only starts like the library's", "planted.go", importing("doctor", "github.com/lousy-agents/coach/pkg/doctorx"), `planted.go imports "github.com/lousy-agents/coach/pkg/doctorx", which is not in the standard library`),
			Entry("osfs, from a library subpackage", "rules/planted.go", importing("rules", osfsImportPath), `rules/planted.go imports "`+osfsImportPath+`", which only callers may import`),
			Entry("a package under testdata, which the guard does not scan", "planted.go", importing("doctor", libraryImportPath+"/testdata/hostenv"), `planted.go imports "`+libraryImportPath+`/testdata/hostenv", whose directory the guard does not scan`),
			Entry("a package under an underscore directory", "planted.go", importing("doctor", libraryImportPath+"/_scratch"), `planted.go imports "`+libraryImportPath+`/_scratch", whose directory the guard does not scan`),
			Entry("a package under a dot directory", "planted.go", importing("doctor", libraryImportPath+"/rules/.cache"), `planted.go imports "`+libraryImportPath+`/rules/.cache", whose directory the guard does not scan`),
			Entry("a package under osfs", "planted.go", importing("doctor", osfsImportPath+"/disk"), `planted.go imports "`+osfsImportPath+`/disk", which only callers may import`),
		)
	})

	When("a file imports the YAML parser, or a part of it (issue #1463)", func() {
		DescribeTable("reports it anywhere but in the package that wraps it", expectGuardReports,
			Entry("the library itself", "planted.go", importing("doctor", yamlParser), notInStandardLibrary("planted.go", yamlParser)),
			Entry("a part of the parser", "planted.go", importing("doctor", yamlParser+"/plugin/loaderlimits"), notInStandardLibrary("planted.go", yamlParser+"/plugin/loaderlimits")),
			Entry("another internal package", "internal/planted/planted.go", importing("planted", yamlParser), notInStandardLibrary("internal/planted/planted.go", yamlParser)),
			Entry("a package below the one that wraps it", "internal/yamlblock/more/planted.go", importing("more", yamlParser), notInStandardLibrary("internal/yamlblock/more/planted.go", yamlParser)),
			Entry("osfs", "osfs/planted.go", importing("osfs", yamlParser), notInStandardLibrary("osfs/planted.go", yamlParser)),
		)

		It("lets the package that wraps it import the parser", func() {
			expectGuardSilent("internal/yamlblock/planted.go", importing("yamlblock", yamlParser))
		})

		DescribeTable("reports a use of the parser that is not on the list, such as options that can read a file or the environment",
			func(imported, use, name string) {
				expectGuardReports("internal/yamlblock/planted.go", "package yamlblock\nimport "+imported+"\nvar _ = "+use+"\n", "internal/yamlblock/planted.go "+name)
			},
			Entry("OptsYAML", `"`+yamlParser+`"`, "yaml.OptsYAML", "uses "+yamlParser+".OptsYAML, which the library may not use"),
			Entry("OptsYAML, under another name", `y "`+yamlParser+`"`, "y.OptsYAML", "uses "+yamlParser+".OptsYAML, which the library may not use"),
			Entry("Unmarshal", `"`+yamlParser+`"`, "yaml.Unmarshal", "uses "+yamlParser+".Unmarshal, which the library may not use"),
			Entry("a dot import, which hides what is used", `. "`+yamlParser+`"`, "OptsYAML", `dot-imports "`+yamlParser+`", which would hide a banned use`),
		)

		DescribeTable("reports any other module, or any other part of the parser, there too", func(module string) {
			expectGuardReports("internal/yamlblock/planted.go", importing("yamlblock", module), notInStandardLibrary("internal/yamlblock/planted.go", module))
		},
			Entry(nil, "go.yaml.in/yaml/v3"), Entry(nil, "gopkg.in/yaml.v3"), Entry(nil, yamlParser+"/plugin/loaderlimits"), Entry(nil, yamlParser+"x"),
			Entry(nil, "github.com/onsi/gomega"),
		)

		It("holds the package that wraps it to the library's other rules", func() {
			expectGuardReports("internal/yamlblock/planted.go", importing("yamlblock", "os"), offAllowlist("internal/yamlblock/planted.go", "os"))
		})
	})

	When("osfs breaks a rule that holds for it too", func() {
		DescribeTable("reports it (AC-1.6, AC-9.5)", expectGuardReports,
			Entry("a module outside the standard library", "osfs/planted.go", importing("osfs", "github.com/onsi/gomega"), `osfs/planted.go imports "github.com/onsi/gomega", which is not in the standard library`),
			Entry("log", "osfs/planted.go", importing("osfs", "log"), offAllowlist("osfs/planted.go", "log")),
			Entry("time.Now, a clock osfs must not read", "osfs/planted.go", "package osfs\nimport \"time\"\nvar _ = time.Now()\n", "osfs/planted.go uses time.Now, which osfs may not use"),
			Entry("os/exec", "osfs/planted.go", importing("osfs", "os/exec"), offAllowlist("osfs/planted.go", "os/exec")),
			Entry("syscall", "osfs/planted.go", importing("osfs", "syscall"), offAllowlist("osfs/planted.go", "syscall")),
			Entry("unsafe", "osfs/planted.go", importing("osfs", "unsafe"), offAllowlist("osfs/planted.go", "unsafe")),
			Entry("net", "osfs/planted.go", importing("osfs", "net"), offAllowlist("osfs/planted.go", "net")),
			Entry("fmt", "osfs/planted.go", importing("osfs", "fmt"), offAllowlist("osfs/planted.go", "fmt")),
			Entry("os.Stderr", "osfs/planted.go", "package osfs\nimport \"os\"\nfunc f() { _, _ = os.Stderr.WriteString(\"\") }\n", "osfs/planted.go uses os.Stderr"),
			Entry("os.Stdout", "osfs/planted.go", "package osfs\nimport \"os\"\nvar _ = os.Stdout\n", "osfs/planted.go uses os.Stdout"),
			Entry("os.Getenv", "osfs/planted.go", "package osfs\nimport \"os\"\nvar _ = os.Getenv(\"HOME\")\n", "osfs/planted.go uses os.Getenv, which osfs may not use"),
			Entry("os.ReadFile", "osfs/planted.go", "package osfs\nimport \"os\"\nfunc hostRead(p string) ([]byte, error) { return os.ReadFile(p) }\n", "osfs/planted.go uses os.ReadFile, which osfs may not use"),
			Entry("os.Open", "osfs/planted.go", "package osfs\nimport \"os\"\nvar _ = os.Open\n", "osfs/planted.go uses os.Open, which osfs may not use"),
			Entry("os.Stat", "osfs/planted.go", "package osfs\nimport \"os\"\nvar _ = os.Stat\n", "osfs/planted.go uses os.Stat, which osfs may not use"),
			Entry("os.Lstat", "osfs/planted.go", "package osfs\nimport \"os\"\nvar _ = os.Lstat\n", "osfs/planted.go uses os.Lstat, which osfs may not use"),
			Entry("os.ReadDir", "osfs/planted.go", "package osfs\nimport \"os\"\nvar _ = os.ReadDir\n", "osfs/planted.go uses os.ReadDir, which osfs may not use"),
			Entry("os.DirFS", "osfs/planted.go", "package osfs\nimport \"os\"\nvar _ = os.DirFS\n", "osfs/planted.go uses os.DirFS, which osfs may not use"),
			Entry("io/fs.Sub, which osfs does not need", "osfs/planted.go", "package osfs\nimport \"io/fs\"\nvar _ = fs.Sub\n", "osfs/planted.go uses io/fs.Sub, which osfs may not use"),
			Entry("os.WriteFile", "osfs/planted.go", "package osfs\nimport \"os\"\nvar _ = os.WriteFile(\"x\", nil, 0)\n", "osfs/planted.go uses os.WriteFile, which osfs may not use"),
			Entry("os, from a package below osfs, which gets the library's allowlist", "osfs/disk/disk.go", importing("disk", "os"), offAllowlist("osfs/disk/disk.go", "os")),
		)
	})

	When("a file the guard's rules allow holds what they would refuse elsewhere", func() {
		DescribeTable("does not report it", expectGuardSilent,
			Entry("a test file imports os", "planted_test.go", importing("doctor_test", "os")),
			Entry("osfs imports os, which it exists to wrap", "osfs/planted.go", importing("osfs", "os")),
			Entry("osfs opens its caller's directory as a root", "osfs/planted.go", "package osfs\nimport \"os\"\nfunc Open(dir string) { _, _ = os.OpenRoot(dir) }\nvar _ *os.Root\n"),
			Entry("a file under testdata imports os", "testdata/planted.go", importing("fixture", "os")),
			Entry("assembly under testdata", "testdata/zz_amd64.s", "TEXT ·f(SB),0,$0\n"),
			Entry("a library file imports its own subpackage", "planted.go", importing("doctor", "github.com/lousy-agents/coach/pkg/doctor/rules")),
			Entry("a library file imports an allowed package", "planted.go", importing("doctor", "net/url")),
			Entry("a library file uses fmt.Errorf", "planted.go", "package doctor\nimport \"fmt\"\nvar _ = fmt.Errorf(\"x\")\n"),
		)
	})

	When("osfs opens a root anywhere but in Open, or on anything but Open's dir", func() {
		DescribeTable("reports it, because that root would not be the one the caller named (AC-5.7)", expectGuardReports,
			Entry("a second function opening /", "osfs/planted.go", "package osfs\nimport \"os\"\nfunc hostRoot() { _, _ = os.OpenRoot(\"/\") }\n", "osfs/planted.go calls os.OpenRoot outside func Open"),
			Entry("Open opening a fixed path", "osfs/planted.go", "package osfs\nimport \"os\"\nfunc Open(dir string) { _, _ = os.OpenRoot(\"/\") }\n", "osfs/planted.go calls os.OpenRoot on something other than Open's dir"),
		)

		It("does not report Open opening its dir", func() {
			expectGuardSilent("osfs/planted.go", "package osfs\nimport \"os\"\nfunc Open(dir string) { _, _ = os.OpenRoot(dir) }\n")
		})
	})

	When("a symbolic link sits under the scanned folder", func() {
		It("reports it, because the walk does not follow links and would miss what lies behind one", func() {
			dir := GinkgoT().TempDir()
			Expect(os.Symlink(GinkgoT().TempDir(), filepath.Join(dir, "linked"))).To(Succeed())

			Expect(scanLibraryCode(dir)).To(ContainElement("linked is a symbolic link, which the guard cannot follow"))
		})
	})

	When("a test file imports a module coach does not already require", func() {
		DescribeTable("reports it (AC-9.5)",
			func(path string) {
				dir := GinkgoT().TempDir()
				plantFile(dir, "planted_test.go", importing("doctor_test", path))

				Expect(scanTestImports(dir)).To(ConsistOf(`planted_test.go imports "` + path + `", which coach's tests do not already use`))
			},
			Entry(nil, "github.com/stretchr/testify/assert"),
			Entry("a path that only starts like Gomega's", "github.com/onsi/gomegax"),
		)
	})
})
