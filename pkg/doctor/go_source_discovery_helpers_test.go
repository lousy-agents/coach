package doctor_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	. "github.com/onsi/gomega"
)

type goSource struct {
	rel  string
	file *ast.File
	// sentinels are its package's error sentinels: package variables named Err that errors.New makes and nothing
	// assigns again (packageSentinels).
	sentinels map[string]bool
}

// nonGoSourceExtensions are the files the go tool compiles or links into a package besides .go files. The guard
// cannot read them, so it refuses them.
var nonGoSourceExtensions = map[string]bool{
	".s": true, ".S": true, ".sx": true, ".syso": true, ".c": true, ".cc": true, ".cpp": true, ".cxx": true,
	".h": true, ".hh": true, ".hpp": true, ".hxx": true, ".m": true, ".f": true, ".F": true, ".for": true, ".f90": true,
	".swig": true, ".swigcxx": true,
}

// sourceWalk collects the package files under root, skipping testdata, which the go tool does not build.
type sourceWalk struct {
	root      string
	wantTests bool
	sources   []goSource
	foreign   []string
}

func (w *sourceWalk) visit(p string, d fs.DirEntry, err error) error {
	if err != nil || d.IsDir() {
		return skipTestdata(d, err)
	}
	rel, err := filepath.Rel(w.root, p)
	rel = filepath.ToSlash(rel)
	if d.Type()&fs.ModeSymlink != 0 {
		w.foreign = append(w.foreign, rel+" is a symbolic link, which the guard cannot follow")
		return err
	}
	if nonGoSourceExtensions[path.Ext(rel)] {
		w.foreign = append(w.foreign, rel+" is not Go source, so the guard cannot check it")
		return err
	}
	if strings.HasSuffix(rel, ".go") && strings.HasSuffix(rel, "_test.go") == w.wantTests {
		w.sources = append(w.sources, parseGoSource(p, rel))
	}
	return err
}

func skipTestdata(d fs.DirEntry, err error) error {
	if err == nil && d.Name() == "testdata" {
		return filepath.SkipDir
	}
	return err
}

func parseGoSource(p, rel string) goSource {
	file, err := parser.ParseFile(token.NewFileSet(), p, nil, parser.SkipObjectResolution|parser.ParseComments)
	Expect(err).NotTo(HaveOccurred())
	return goSource{rel: rel, file: file}
}

func walkSources(root string, wantTests bool) *sourceWalk {
	walk := &sourceWalk{root: root, wantTests: wantTests}
	Expect(filepath.WalkDir(root, walk.visit)).To(Succeed())
	return walk
}

func goSources(root string, wantTests bool) []goSource {
	return walkSources(root, wantTests).sources
}

func importPath(spec *ast.ImportSpec) string {
	p, err := strconv.Unquote(spec.Path.Value)
	Expect(err).NotTo(HaveOccurred())
	return p
}

// majorVersion is the last part of the import path of a module's second or later major version, which is not in its name.
var majorVersion = regexp.MustCompile(`^v[0-9]+$`)

// importLocalName is the name that a file uses an import by.
func importLocalName(spec *ast.ImportSpec, importPath string) string {
	if spec.Name != nil {
		return spec.Name.Name
	}
	if name := path.Base(importPath); !majorVersion.MatchString(name) {
		return name
	}
	return path.Base(path.Dir(importPath))
}

// packageDir is the repo-relative directory of a source, "." for the package at root.
func packageDir(source goSource) string {
	return path.Dir(source.rel)
}
