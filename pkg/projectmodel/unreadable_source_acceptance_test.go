package projectmodel_test

import (
	"context"
	"io/fs"
	"testing/fstest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/projectmodel"
)

// unreadableSource is a snapshot whose one file cannot be read, as a file whose permission was removed, or whose
// object is missing from the store, cannot be read from a snapshot of a working tree or of a revision.
type unreadableSource struct {
	fs.FS
	path string
}

func (s unreadableSource) ReadFile(name string) ([]byte, error) {
	if name == s.path {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrPermission}
	}
	return fs.ReadFile(s.FS, name)
}

func unavailableDiagnosticFor(coverage projectmodel.Coverage, path string) (projectmodel.Diagnostic, bool) {
	for _, diagnostic := range coverage.Diagnostics {
		if diagnostic.Code == projectmodel.DiagFileUnavailable && diagnostic.Path == path {
			return diagnostic, true
		}
	}
	return projectmodel.Diagnostic{}, false
}

var _ = Describe("A source file under a declared root that cannot be read is named, and coverage is incomplete (#1032)", func() {
	goSnapshot := func() fstest.MapFS {
		return fstest.MapFS{
			"go.mod":       &fstest.MapFile{Data: []byte("module example.com/app\n\ngo 1.24\n")},
			"pkg/a/a.go":   &fstest.MapFile{Data: []byte("package a\n\nimport \"example.com/app/pkg/b\"\n\nvar X = b.Y\n")},
			"pkg/b/b.go":   &fstest.MapFile{Data: []byte("package b\n\nvar Y = 1\n")},
			"pkg/b/b_2.go": &fstest.MapFile{Data: []byte("package b\n\nvar Z = 1\n")},
		}
	}

	When("a Go file cannot be read", func() {
		It("names the file and the cause, and reports the model incomplete", func() {
			model, err := projectmodel.BuildGoModel(unreadableSource{FS: goSnapshot(), path: "pkg/b/b.go"}, testMeta(), projectmodel.GoBuildOptions{})
			Expect(err).NotTo(HaveOccurred())

			diagnostic, named := unavailableDiagnosticFor(model.Coverage, "pkg/b/b.go")
			Expect(named).To(BeTrue(), "a coverage diagnostic names the file: %+v", model.Coverage.Diagnostics)
			Expect(diagnostic.Message).To(ContainSubstring("permission denied"), "and the cause")
			Expect(model.Coverage.Complete).To(BeFalse(), "a file whose imports were not read is not covered: %+v", model.Coverage)
		})

		It("names no other file, and keeps the file it could read", func() {
			model, err := projectmodel.BuildGoModel(unreadableSource{FS: goSnapshot(), path: "pkg/b/b.go"}, testMeta(), projectmodel.GoBuildOptions{})
			Expect(err).NotTo(HaveOccurred())

			_, namesReadable := unavailableDiagnosticFor(model.Coverage, "pkg/b/b_2.go")
			Expect(namesReadable).To(BeFalse())
			Expect(model.Files).To(ContainElement(projectmodel.File{ID: "file:pkg/a/a.go", Path: "pkg/a/a.go", Language: "go"}))
		})
	})

	When("every Go file can be read", func() {
		It("reports the model complete and names none (control)", func() {
			model, err := projectmodel.BuildGoModel(goSnapshot(), testMeta(), projectmodel.GoBuildOptions{})
			Expect(err).NotTo(HaveOccurred())

			Expect(model.Coverage.Complete).To(BeTrue(), "%+v", model.Coverage)
			Expect(model.Coverage.Diagnostics).To(BeEmpty())
		})
	})

	When("a TypeScript file cannot be read", func() {
		It("names the file and the cause, and reports the model incomplete", func() {
			model, err := projectmodel.BuildTypeScriptModelViaSidecar(context.Background(), unreadableSource{FS: tsSidecarSnapshot(), path: "src/b.ts"}, testMeta(), sidecarOptsWithMode("happy"))
			Expect(err).NotTo(HaveOccurred())

			diagnostic, named := unavailableDiagnosticFor(model.Coverage, "src/b.ts")
			Expect(named).To(BeTrue(), "a coverage diagnostic names the file: %+v", model.Coverage.Diagnostics)
			Expect(diagnostic.Message).To(ContainSubstring("permission denied"), "and the cause")
			Expect(model.Coverage.Complete).To(BeFalse(), "a file the sidecar never saw is not covered: %+v", model.Coverage)
		})
	})

	When("every TypeScript file can be read", func() {
		It("names none (control)", func() {
			model, err := projectmodel.BuildTypeScriptModelViaSidecar(context.Background(), tsSidecarSnapshot(), testMeta(), sidecarOptsWithMode("happy"))
			Expect(err).NotTo(HaveOccurred())

			Expect(model.Coverage.Diagnostics).To(BeEmpty(), "%+v", model.Coverage.Diagnostics)
		})
	})
})
