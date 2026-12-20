package doctor_test

import (
	"go/ast"
	"go/build"
	"go/build/constraint"
	"io/fs"
	"path"
	"path/filepath"

	. "github.com/onsi/gomega"
)

// buildTargets span the operating systems and architectures a file name suffix such as _windows.go could select.
var buildTargets = [][2]string{{"linux", "amd64"}, {"darwin", "arm64"}, {"windows", "amd64"}, {"js", "wasm"}}

// buildViolations returns one line per thing under root that would stop the library building everywhere coach's
// go.mod builds: a nested go.mod, a build constraint line, or a file name that selects platforms (AC-1.8, DR-16).
func buildViolations(root string) []string {
	violations := nestedModules(root)
	for _, source := range goSources(root, false) {
		violations = append(violations, constraintViolations(root, source)...)
	}
	return violations
}

func nestedModules(root string) []string {
	var modules []string
	Expect(filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.Name() == "go.mod" {
			rel, relErr := filepath.Rel(root, p)
			modules = append(modules, filepath.ToSlash(rel)+" makes a separate module")
			return relErr
		}
		return err
	})).To(Succeed())
	return modules
}

func constraintViolations(root string, source goSource) []string {
	var violations []string
	if hasConstraintLine(source.file) {
		violations = append(violations, source.rel+" carries a build constraint")
	}
	if excludedOnSomeTarget(filepath.Join(root, filepath.FromSlash(packageDir(source))), path.Base(source.rel)) {
		violations = append(violations, source.rel+" builds only on some platforms")
	}
	return violations
}

func hasConstraintLine(file *ast.File) bool {
	for _, group := range file.Comments {
		if group.Pos() < file.Package && groupHasConstraint(group) {
			return true
		}
	}
	return false
}

func groupHasConstraint(group *ast.CommentGroup) bool {
	for _, comment := range group.List {
		if constraint.IsGoBuild(comment.Text) || constraint.IsPlusBuild(comment.Text) {
			return true
		}
	}
	return false
}

func excludedOnSomeTarget(dir, name string) bool {
	for _, target := range buildTargets {
		ctxt := build.Default
		ctxt.GOOS, ctxt.GOARCH = target[0], target[1]
		match, err := ctxt.MatchFile(dir, name)
		Expect(err).NotTo(HaveOccurred())
		if !match {
			return true
		}
	}
	return false
}
