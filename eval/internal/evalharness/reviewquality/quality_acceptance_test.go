package reviewquality_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewquality"
)

// tree writes files into a new directory.
func tree(files map[string]string) string {
	GinkgoHelper()
	dir := GinkgoT().TempDir()
	for path, content := range files {
		target := filepath.Join(dir, filepath.FromSlash(path))
		Expect(os.MkdirAll(filepath.Dir(target), 0o755)).To(Succeed())
		Expect(os.WriteFile(target, []byte(content), 0o600)).To(Succeed())
	}
	return dir
}

// typeScriptTools installs the pinned packages when they are not there.
func typeScriptTools() reviewquality.TypeScriptTools {
	GinkgoHelper()
	tools := reviewquality.TypeScriptTools{Dir: filepath.Join("..", "..", "..", "model-study", "quality")}
	if _, err := os.Stat(filepath.Join(tools.Dir, "node_modules")); err != nil {
		install := exec.Command("npm", "ci", "--ignore-scripts", "--no-audit", "--no-fund")
		install.Dir = tools.Dir
		output, err := install.CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), string(output))
	}
	return tools
}

const (
	goStart = "package shop\n\nfunc Same(a int) int {\n\tif a > 0 {\n\t\treturn a\n\t}\n\treturn 0\n}\n\nfunc Edited(a int) int { return a }\n"
	goEnd   = "package shop\n\nfunc Same(a int) int {\n\tif a > 0 {\n\t\treturn a\n\t}\n\treturn 0\n}\n\n" +
		"func Edited(a int) int {\n\tfor a > 0 {\n\t\tif a == 3 {\n\t\t\treturn 3\n\t\t}\n\t\ta--\n\t}\n\treturn a\n}\n\n" +
		"func (s *Store) New() {}\n\ntype Store struct{}\n"
	goTest = "package shop\n\nfunc helper(a int) int {\n\tif a > 0 {\n\t\treturn 1\n\t}\n\treturn 0\n}\n"
)

var _ = Describe("The complexity of what a change edits", func() {
	It("counts the Go functions that are new or differ from the start, and no tests or test data (R66)", func() {
		start := tree(map[string]string{"shop/a.go": goStart})
		end := tree(map[string]string{"shop/a.go": goEnd, "shop/a_test.go": goTest, "testdata/x.go": goTest, "test/gen/x.go": goTest})

		got, err := reviewquality.Change(GinkgoT().Context(), "go", start, end, reviewquality.TypeScriptTools{})

		Expect(err).NotTo(HaveOccurred())
		// Edited has a loop (1) and a condition in it (2); cyclomatic complexity counts the function itself too.
		Expect(got).To(Equal(reviewquality.Quality{Functions: 2, Cognitive: 3, HighestCognitive: 3, Cyclomatic: 4, Lines: 10}))
	})

	It("counts functions above a cognitive complexity of 15 (R66)", func() {
		deep := "package shop\n\nfunc Deep(a int) {\n" + strings.Repeat("if a > 0 {\n", 6) + strings.Repeat("}\n", 6) + "}\n"

		got, err := reviewquality.Change(GinkgoT().Context(), "go", tree(nil), tree(map[string]string{"a.go": deep}), reviewquality.TypeScriptTools{})

		Expect(err).NotTo(HaveOccurred())
		Expect(got.Cognitive).To(Equal(21))
		Expect(got.Above15).To(Equal(1))
	})

	It("says that code which cannot be read has no number (R66)", func() {
		_, err := reviewquality.Change(GinkgoT().Context(), "go", tree(nil), tree(map[string]string{"a.go": "package shop\n\nfunc {"}), reviewquality.TypeScriptTools{})

		Expect(err).To(MatchError(reviewquality.ErrUnreadable))
	})

	It("counts Go functions that a package variable holds (R74)", func() {
		held := "package shop\n\nvar commands = map[string]func(int) int{\n\t\"a\": func(a int) int {\n\t\tif a > 0 {\n\t\t\treturn 1\n\t\t}\n\t\treturn 0\n\t},\n}\n"

		got, err := reviewquality.Change(GinkgoT().Context(), "go", tree(nil), tree(map[string]string{"a.go": held}), reviewquality.TypeScriptTools{})

		Expect(err).NotTo(HaveOccurred())
		Expect(got).To(Equal(reviewquality.Quality{Functions: 1, Cognitive: 1, HighestCognitive: 1, Cyclomatic: 2, Lines: 6}))
	})

	It("counts TypeScript functions that a property or a class field holds (R74)", func() {
		body := "{ if (x > 1) { return 1; } return 0; }"

		got, err := reviewquality.Change(GinkgoT().Context(), "typescript", tree(nil), tree(map[string]string{
			"a.ts": "export const table = {\n  f: (x: number) => " + body + ",\n  g: function (x: number) " + body + ",\n};\nexport class C {\n  h = (x: number) => " + body + ";\n}\n",
		}), typeScriptTools())

		Expect(err).NotTo(HaveOccurred())
		Expect(got.Functions).To(Equal(3))
		Expect(got.Cognitive).To(Equal(3))
		Expect(got.Cyclomatic).To(Equal(6))
	})

	It("counts TypeScript functions in parentheses (R74)", func() {
		got, err := reviewquality.Change(GinkgoT().Context(), "typescript", tree(nil), tree(map[string]string{
			"a.ts": "export const table = { f: ((x: number) => (x ? 1 : 2)), g: ((function (x: number) { return x ? 1 : 2; })) };\nexport class C {\n  h = ((x: number) => (x ? 1 : 2));\n}\n",
		}), typeScriptTools())

		Expect(err).NotTo(HaveOccurred())
		Expect(got.Functions).To(Equal(3))
		Expect(got.Cyclomatic).To(Equal(6))
	})

	It("does not count a function without a name again because another one was put above it (R74)", func() {
		first := "run((x: number) => (x > 1 ? 1 : 0));\n"

		got, err := reviewquality.Change(GinkgoT().Context(), "typescript", tree(map[string]string{"a.ts": first}), tree(map[string]string{"a.ts": "run((y: number) => y);\n" + first}), typeScriptTools())

		Expect(err).NotTo(HaveOccurred())
		Expect(got.Functions).To(Equal(1))
		Expect(got.Cognitive).To(BeZero())
	})

	It("counts a nested TypeScript function inside the one that holds it (R66)", func() {
		tools := typeScriptTools()
		start := tree(map[string]string{"src/a.ts": "export function same(a: number) { return a > 0 ? 1 : 0; }\n"})
		end := tree(map[string]string{
			"src/a.ts": "export function same(a: number) { return a > 0 ? 1 : 0; }\n" +
				"export const added = (list: number[]) => {\n  if (list.length > 3) {\n    return list.filter((item) => {\n      if (item > 1) { return true; }\n      return false;\n    });\n  }\n  return [];\n};\n",
			"src/a.test.ts": "export function helper(a: number) { return a > 0 ? 1 : 0; }\n",
		})

		got, err := reviewquality.Change(GinkgoT().Context(), "typescript", start, end, tools)

		Expect(err).NotTo(HaveOccurred())
		Expect(got.Functions).To(Equal(1))
		Expect(got.Lines).To(Equal(9))
		Expect(got.Cognitive).To(Equal(2), "one condition in each of the two functions")
		Expect(got.Cyclomatic).To(Equal(3))
	})
})
