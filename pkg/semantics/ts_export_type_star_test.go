package semantics

import (
	"context"
	"testing"
)

// The recovery is a response to the upstream grammar rejecting valid TypeScript (GitHub issue #1198). This test fails
// when tree-sitter-typescript accepts the syntax and gotreesitter has been updated to it.
func TestUpstreamStillRejectsExportTypeStar(t *testing.T) {
	for _, language := range []Language{LanguageTypeScript, LanguageTSX} {
		for _, source := range []string{"export type * from \"./m\";\n", "export type * as ns from \"./m\";\n"} {
			tree, err := newSyntaxParser().parse(context.Background(), []byte(source), language)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			rejected := tree.RootNode().HasError()
			tree.Close()
			if !rejected {
				t.Fatalf("the upstream %s grammar now accepts %q: delete the recovery in ts_export_type_star.go and its call in parseSource, the rows that pin it, and its entry in the list of syntax recoveries in docs/cli-codesignal.md (GitHub issue #1198)", language, source)
			}
		}
	}
}

func TestOnlyTheExactRejectedShapeIsRecovered(t *testing.T) {
	cases := map[string]string{
		"a type-only export clause the grammar accepts": "export type { A } from \"./m\";\nconst broken = ;\n",
		"a misspelt keyword":                            "export typo * from \"./m\";\n",
		"no module":                                     "export type * from;\n",
		"no from clause":                                "export type *;\n",
		"the keyword twice":                             "export type type * from \"./m\";\n",
		"a name in place of the star":                   "export type Foo from \"./m\";\n",
		"a default export in place of the star":         "export type default from \"./m\";\n",
	}
	for name, source := range cases {
		t.Run(name, func(t *testing.T) {
			for _, language := range []Language{LanguageTypeScript, LanguageTSX} {
				tree, err := newSyntaxParser().parse(context.Background(), []byte(source), language)
				if err != nil {
					t.Fatalf("parse: %v", err)
				}
				blanked := withoutRejectedExportTypeKeywords(tree.RootNode(), []byte(source))
				tree.Close()
				if blanked != nil {
					t.Fatalf("%s: %q was taken as the rejected shape: %q", language, source, blanked)
				}
			}
		})
	}
}
