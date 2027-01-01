package initrepo

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/lousy-agents/coach/internal/policyproposal"
)

// withCompilerFacts returns the files with Main and Conditional set. A file whose header cannot be read is marked
// conditional, so that no rule is called compiler-enforced on its account.
func withCompilerFacts(snapshot fs.FS, files []policyproposal.File) []policyproposal.File {
	marked := slices.Clone(files)
	for i := range marked {
		marked[i].Main, marked[i].Conditional = compilerFacts(snapshot, marked[i].Path)
	}
	return marked
}

func compilerFacts(snapshot fs.FS, file string) (main, conditional bool) {
	content, err := fs.ReadFile(snapshot, file)
	if err != nil {
		return false, true
	}
	parsed, err := parser.ParseFile(token.NewFileSet(), file, content, parser.ImportsOnly|parser.ParseComments)
	if err != nil {
		return false, true
	}
	return parsed.Name.Name == "main", leftOutByName(path.Base(file)) || hasConstraint(parsed) || usesCgo(parsed)
}

func hasConstraint(file *ast.File) bool {
	return slices.ContainsFunc(file.Comments, func(group *ast.CommentGroup) bool {
		return group.Pos() < file.Package && slices.ContainsFunc(group.List, isConstraint)
	})
}

func isConstraint(comment *ast.Comment) bool {
	return strings.HasPrefix(comment.Text, "//go:build") || strings.HasPrefix(comment.Text, "// +build")
}

func usesCgo(file *ast.File) bool {
	return slices.ContainsFunc(file.Imports, func(spec *ast.ImportSpec) bool {
		imported, err := strconv.Unquote(spec.Path.Value)
		return err == nil && imported == "C"
	})
}

// platformSuffixes are the GOOS and GOARCH values the go command reads from a file name.
var platformSuffixes = map[string]bool{
	"aix": true, "android": true, "darwin": true, "dragonfly": true, "freebsd": true, "hurd": true, "illumos": true,
	"ios": true, "js": true, "linux": true, "nacl": true, "netbsd": true, "openbsd": true, "plan9": true,
	"solaris": true, "wasip1": true, "windows": true, "zos": true,
	"386": true, "amd64": true, "amd64p32": true, "arm": true, "arm64": true, "arm64be": true, "armbe": true,
	"loong64": true, "mips": true, "mips64": true, "mips64le": true, "mips64p32": true, "mips64p32le": true,
	"mipsle": true, "ppc": true, "ppc64": true, "ppc64le": true, "riscv": true, "riscv64": true, "s390": true,
	"s390x": true, "sparc": true, "sparc64": true, "wasm": true,
}

// leftOutByName is whether the go command drops a file, on some or every platform, for its name alone.
func leftOutByName(name string) bool {
	stem, _, _ := strings.Cut(name, ".")
	if stem == "" || strings.HasPrefix(name, "_") {
		return true
	}
	parts := strings.Split(stem, "_")
	return len(parts) > 1 && platformSuffixes[parts[len(parts)-1]]
}
