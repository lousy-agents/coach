package codesignalcli

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

// processCallExemptions are the functions that start a program without setting both its working directory and its environment
// in the function itself, and why that is acceptable. Every other call that starts a program sets both, to values that are not empty.
var processCallExemptions = map[string]string{
	"internal/codesignalcli/subprocess/probe.go#ProbeAt":        "the shared probe: its callers pass the directory and the environment, and each call of it is checked here",
	"internal/codesignalcli/gitrepo/git_command.go#commandTold": "git is told the repository by -C, and its environment is built here",
}

type processCall struct {
	callee string
	call   *ast.CallExpr
	inside *ast.FuncDecl
}

func TestEveryCallThatStartsAProgramSetsItsDirectoryAndItsEnvironment(t *testing.T) {
	for _, file := range productionFilesMatching(t, processStart) {
		if isToolingFile(file) {
			continue
		}
		for _, problem := range processCallProblems(t, filepath.Join(moduleRoot(t), file), file) {
			t.Error(problem)
		}
	}
}

func TestEveryExemptedFunctionStillStartsAProgram(t *testing.T) {
	seen := map[string]bool{}
	for _, file := range productionFilesMatching(t, processStart) {
		for _, found := range processCallsIn(t, filepath.Join(moduleRoot(t), file)) {
			seen[file+"#"+found.inside.Name.Name] = true
		}
	}
	for key := range processCallExemptions {
		if !seen[key] {
			t.Errorf("%s is exempted from the inventory of process calls and starts no program", key)
		}
	}
}

func processCallProblems(t *testing.T, path, file string) []string {
	t.Helper()
	var problems []string
	for _, found := range processCallsIn(t, path) {
		if _, exempt := processCallExemptions[file+"#"+found.inside.Name.Name]; exempt {
			continue
		}
		problems = append(problems, problemsOf(found, file)...)
	}
	sort.Strings(problems)
	return problems
}

func processCallsIn(t *testing.T, path string) []processCall {
	t.Helper()
	source, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return processCallsOfSource(t, path, source)
}

func processCallsOfSource(t *testing.T, name string, source []byte) []processCall {
	t.Helper()
	parsed, err := parser.ParseFile(token.NewFileSet(), name, source, 0)
	if err != nil {
		t.Fatal(err)
	}
	var found []processCall
	for _, declaration := range parsed.Decls {
		if function, isFunction := declaration.(*ast.FuncDecl); isFunction && function.Body != nil {
			found = append(found, callsInFunction(function)...)
		}
	}
	return found
}

func callsInFunction(function *ast.FuncDecl) []processCall {
	var found []processCall
	ast.Inspect(function.Body, func(node ast.Node) bool {
		if call, isCall := node.(*ast.CallExpr); isCall {
			if callee := processCallee(call); callee != "" {
				found = append(found, processCall{callee: callee, call: call, inside: function})
			}
		}
		return true
	})
	return found
}

func processCallee(call *ast.CallExpr) string {
	selector, isSelector := call.Fun.(*ast.SelectorExpr)
	if !isSelector {
		return ""
	}
	pkg, isIdent := selector.X.(*ast.Ident)
	if !isIdent {
		return ""
	}
	switch name := pkg.Name + "." + selector.Sel.Name; name {
	case "exec.Command", "exec.CommandContext", "subprocess.Probe", "subprocess.ProbeAt":
		return name
	}
	return ""
}
