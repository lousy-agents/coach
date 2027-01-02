package reviewquality

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/fzipp/gocyclo"
	"github.com/uudashr/gocognit"
)

// ErrUnreadable is code of which the measuring programs cannot give every number. It makes one session unmeasured.
var ErrUnreadable = errors.New("the code cannot be measured")

// mostMeasuring ends the parsing of code that an agent wrote and that no parser gets through.
const mostMeasuring = 2 * time.Minute

// function is one outermost function of a tree. Functions that have no name of their own share one.
type function struct {
	Path       string `json:"path"`
	Name       string `json:"name"`
	Text       string `json:"text"`
	Cognitive  int    `json:"cognitive"`
	Cyclomatic int    `json:"cyclomatic"`
}

// TypeScriptTools is the directory with measure.mjs and its installed packages.
type TypeScriptTools struct{ Dir string }

func (t TypeScriptTools) functions(ctx context.Context, root string) ([]function, error) {
	limited, cancel := context.WithTimeout(ctx, mostMeasuring)
	defer cancel()
	var stdout, stderr bytes.Buffer
	command := exec.CommandContext(limited, "node", filepath.Join(t.Dir, "measure.mjs"), root)
	command.Stdout, command.Stderr = &stdout, &stderr
	if err := command.Run(); err != nil {
		if limited.Err() != nil && ctx.Err() == nil {
			return nil, fmt.Errorf("%w in %s", ErrUnreadable, mostMeasuring)
		}
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() == 3 {
			return nil, fmt.Errorf("%w: %s", ErrUnreadable, strings.TrimSpace(stderr.String()))
		}
		return nil, fmt.Errorf("measure TypeScript: %w: %s", err, stderr.String())
	}
	var found []function
	return found, json.Unmarshal(stdout.Bytes(), &found)
}

func goFunctions(root string) ([]function, error) {
	var found []function
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && slices.Contains([]string{"test", "tests", "testdata", ".git"}, entry.Name()) {
			return filepath.SkipDir
		}
		if !entry.Type().IsRegular() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		inFile, err := goFileFunctions(root, path)
		found = append(found, inFile...)
		return err
	})
	return found, err
}

func goFileFunctions(root, path string) ([]function, error) {
	code, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	relative, err := filepath.Rel(root, path)
	if err != nil {
		return nil, err
	}
	files := token.NewFileSet()
	file, err := parser.ParseFile(files, relative, code, 0)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnreadable, err)
	}
	var found []function
	for _, declaration := range outermost(file) {
		found = append(found, function{
			Path: filepath.ToSlash(relative), Name: receiver(declaration) + declaration.Name.Name,
			Text:      string(code[files.Position(declaration.Pos()).Offset:files.Position(declaration.End()).Offset]),
			Cognitive: gocognit.Complexity(declaration), Cyclomatic: gocyclo.Complexity(declaration),
		})
	}
	return found, nil
}

// outermost are the declared functions, and those that the value of a package variable holds.
func outermost(file *ast.File) []*ast.FuncDecl {
	var found []*ast.FuncDecl
	ast.Inspect(file, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.FuncDecl:
			found = append(found, node)
			return false
		case *ast.FuncLit:
			found = append(found, &ast.FuncDecl{Name: ast.NewIdent("func literal"), Type: node.Type, Body: node.Body})
			return false
		}
		return true
	})
	return found
}

func receiver(declaration *ast.FuncDecl) string {
	if declaration.Recv == nil || len(declaration.Recv.List) == 0 {
		return ""
	}
	kind := declaration.Recv.List[0].Type
	if pointer, is := kind.(*ast.StarExpr); is {
		kind = pointer.X
	}
	switch generic := kind.(type) {
	case *ast.IndexExpr:
		kind = generic.X
	case *ast.IndexListExpr:
		kind = generic.X
	}
	if name, is := kind.(*ast.Ident); is {
		return name.Name + "."
	}
	return "?."
}
