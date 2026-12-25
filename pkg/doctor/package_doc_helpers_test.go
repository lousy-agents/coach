package doctor_test

import (
	"go/ast"
	"go/doc"
	"go/parser"
	"go/printer"
	"go/token"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/gomega"
)

// packageDoc is the package's documentation, its Examples included, as go doc and pkg.go.dev build it from the
// sources and test files in this folder.
func packageDoc() (*doc.Package, *token.FileSet) {
	names, err := filepath.Glob("*.go")
	Expect(err).NotTo(HaveOccurred())
	fset := token.NewFileSet()
	files := make([]*ast.File, 0, len(names))
	for _, name := range names {
		file, err := parser.ParseFile(fset, name, nil, parser.ParseComments)
		Expect(err).NotTo(HaveOccurred())
		files = append(files, file)
	}
	pkg, err := doc.NewFromFiles(fset, files, "github.com/lousy-agents/coach/pkg/doctor")
	Expect(err).NotTo(HaveOccurred())
	return pkg, fset
}

// internalLabel matches how this project's plan and review records name a decision, which means nothing outside them.
const internalLabel = `\b(DR|OQ|AC)-[0-9]|consensus panel|review round`

// exportedDocs is the text go doc prints about each exported identifier, field comments included.
func exportedDocs(pkg *doc.Package, fset *token.FileSet) string {
	text := new(strings.Builder)
	show := func(comment string, declaration ast.Node) {
		text.WriteString(comment)
		Expect(printer.Fprint(text, fset, &printer.CommentedNode{Node: declaration})).To(Succeed())
	}
	values := slices.Concat(pkg.Consts, pkg.Vars)
	functions := pkg.Funcs
	for _, typ := range pkg.Types {
		show(typ.Doc, typ.Decl)
		values = slices.Concat(values, typ.Consts, typ.Vars)
		functions = slices.Concat(functions, typ.Funcs, typ.Methods)
	}
	for _, value := range values {
		show(value.Doc, value.Decl)
	}
	for _, fn := range functions {
		show(fn.Doc, fn.Decl)
	}
	return text.String()
}

// glossaryTerms are the "  - term: meaning" items below the doc's Glossary heading.
func glossaryTerms(text string) map[string]string {
	_, glossary, _ := strings.Cut(text, "\n# Glossary\n")
	glossary, _, _ = strings.Cut(glossary, "\n# ")
	terms := map[string]string{}
	for _, line := range strings.Split(glossary, "\n") {
		if item, found := strings.CutPrefix(line, "  - "); found {
			term, meaning, _ := strings.Cut(item, ": ")
			terms[term] = meaning
		}
	}
	return terms
}

// ruleItem is the item about a rule in the doc's list of rules, on one line.
func ruleItem(text, id string) string {
	_, item, _ := strings.Cut(text, "\n  - ["+id+"]: ")
	item, _, _ = strings.Cut(item, "\n  - ")
	item, _, _ = strings.Cut(item, "\n\n")
	return strings.Join(strings.Fields(item), " ")
}

var (
	builtinRuleID = regexp.MustCompile(`\bdoctor/[a-z][a-z-]*[a-z]\b`)
	webAddress    = regexp.MustCompile(`https://\S+`)
)

// ruleIDsIn are the built-in rule ids text names outside its web addresses, each once.
func ruleIDsIn(text string) []string {
	ids := builtinRuleID.FindAllString(webAddress.ReplaceAllString(text, ""), -1)
	slices.Sort(ids)
	return slices.Compact(ids)
}

func builtinRuleIDs() []string {
	var ids []string
	for _, rule := range builtinRules() {
		ids = append(ids, rule.ID)
	}
	return ids
}

func builtinRules() []doctor.SpecCriterion {
	spec, err := doctor.BuiltinSpec()
	Expect(err).NotTo(HaveOccurred())
	return spec.Criteria
}
