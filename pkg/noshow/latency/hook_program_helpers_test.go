package latency_test

import (
	"flag"
	"go/ast"
	"go/doc"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var hookOverlay = flag.String("hook-overlay", "", "the go command's overlay file for building the hooks; the check of a slowed build sets it")

// buildHook builds the program that one of the package's hook Examples describes, by following the Example's own words:
// its main function is replaced with the one in its comment. So what is tested is what a reader gets.
func buildHook(exampleFile string) string {
	GinkgoHelper()
	fset := token.NewFileSet()
	parsed, err := parser.ParseFile(fset, filepath.Join("..", exampleFile), nil, parser.ParseComments)
	Expect(err).NotTo(HaveOccurred())
	examples := doc.Examples(parsed)
	Expect(examples).To(HaveLen(1))
	program := examples[0].Play
	Expect(program).NotTo(BeNil(), "%s is a whole program", exampleFile)
	program.Decls = slices.DeleteFunc(program.Decls, func(d ast.Decl) bool {
		fn, isFunc := d.(*ast.FuncDecl)
		return isFunc && fn.Recv == nil && fn.Name.Name == "main"
	})

	dir := GinkgoT().TempDir()
	source := new(strings.Builder)
	Expect(format.Node(source, fset, program)).To(Succeed())
	source.WriteString("\n" + documentedMain(examples[0].Doc))
	Expect(os.WriteFile(filepath.Join(dir, "main.go"), []byte(source.String()), 0o644)).To(Succeed())
	binary := filepath.Join(dir, "hook")
	arguments := []string{"build", "-o", binary}
	if *hookOverlay != "" {
		arguments = append(arguments, "-overlay="+*hookOverlay)
	}
	built, err := exec.Command("go", append(arguments, filepath.Join(dir, "main.go"))...).CombinedOutput()
	Expect(err).NotTo(HaveOccurred(), "%s", built)
	return binary
}

// documentedMain is the main function in the indented code of an Example's comment.
func documentedMain(comment string) string {
	_, code, _ := strings.Cut(comment, "\tfunc main() {")
	body := new(strings.Builder)
	body.WriteString("func main() {")
	for line := range strings.Lines(code) {
		if body.Len() > len("func main() {") && !strings.HasPrefix(line, "\t") {
			break
		}
		body.WriteString(line)
	}
	return body.String()
}
