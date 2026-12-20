package doctor_test

import (
	"go/ast"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/gomega"
)

func criteriaUsing(spec *doctor.SpecData, method string) []string {
	var ids []string
	for _, criterion := range spec.Criteria {
		if criterion.CheckMethod == method {
			ids = append(ids, criterion.ID)
		}
	}
	return ids
}

func blockingRuleIDs(ids []string) []string {
	spec, err := doctor.BuiltinSpec()
	Expect(err).NotTo(HaveOccurred())
	var blocking []string
	for _, criterion := range spec.Criteria {
		if slices.Contains(ids, criterion.ID) && *criterion.Blocking {
			blocking = append(blocking, criterion.ID)
		}
	}
	return blocking
}

func listedCheckMethods(spec *doctor.SpecData) []string {
	names := make([]string, 0, len(spec.CheckMethods))
	for _, method := range spec.CheckMethods {
		names = append(names, method.Name)
	}
	return names
}

func usedCheckMethods(spec *doctor.SpecData) []string {
	var names []string
	for _, criterion := range spec.Criteria {
		if !slices.Contains(names, criterion.CheckMethod) {
			names = append(names, criterion.CheckMethod)
		}
	}
	return names
}

// embedDirectives returns every //go:embed comment in the package files under root.
func embedDirectives(root string) []string {
	var comments []string
	for _, source := range goSources(root, false) {
		for _, group := range source.file.Comments {
			comments = append(comments, commentTexts(group.List)...)
		}
	}
	return slices.DeleteFunc(comments, func(text string) bool { return !strings.HasPrefix(text, "//go:embed") })
}

func commentTexts(list []*ast.Comment) []string {
	texts := make([]string, 0, len(list))
	for _, comment := range list {
		texts = append(texts, comment.Text)
	}
	return texts
}
