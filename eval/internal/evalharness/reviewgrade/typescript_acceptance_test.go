package reviewgrade_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
)

var _ = Describe("a TypeScript tree with code that the strict import reader refuses", func() {
	const withRegex = "const words = /[^\"']+\\/x/g;\nexport const count = (text: string) => (text.match(words) ?? []).length / 2;\n"

	DescribeTable("is still judged for its imports between layers (R22)",
		func(content string, added int64) {
			task := sampleTask("ts-sample")
			reviewed := allProblems(task).write("src/service/words.ts", withRegex)
			end := allProblems(task).write("src/service/words.ts", withRegex).write("src/api/more.ts", content)

			grades := gradeOnHost(task, recordOf(task, reviewed, end))

			Expect(presence(grades, "end")).To(HaveKeyWithValue("p1", "true"))
			Expect(grades.NewProblems).To(Equal(reviewrecords.Known(added)))
		},
		Entry("an import", "import { load } from \"../store/store.ts\";\nexport const get = load;\n", int64(1)),
		Entry("an import over several lines", "import {\n  load,\n} from '../store/store.ts';\nexport const get = load;\n", int64(1)),
		Entry("an import for its effect", "import \"../store/store.ts\";\n", int64(1)),
		Entry("an export of another module", "export * from \"../store/store.ts\";\n", int64(1)),
		Entry("an import while running", "export const get = async () => (await import(\"../store/store.ts\")).load;\n", int64(1)),
		Entry("an import of the directory", "import { load } from \"../store\";\nexport const get = load;\n", int64(1)),
		Entry("an import after another statement", "const a = 1; import { load } from \"../store/store.ts\";\nexport const get = [load, a];\n", int64(1)),
		Entry("an import with a quote in a comment", "import {\n  load, // don't cache\n} from \"../store/store.ts\";\nexport const get = load;\n", int64(1)),
		Entry("a require", "const { load } = require(\"../store/store.ts\");\nexport const get = load;\n", int64(1)),
		Entry("an allowed import", "import { find } from \"../service/service.ts\";\nexport const get = find;\n", int64(0)),
		Entry("a package of the same name", "import type { x } from \"store\";\nexport type y = x;\n", int64(0)),
		Entry("an import in a comment", "/*\nimport { load } from \"../store/store.ts\";\n*/\n// import { load } from \"../store/store.ts\";\n", int64(0)),
	)

	It("is unknown where an import cannot be followed, and never free of problems (R22)", func() {
		task := sampleTask("ts-sample")
		end := allProblems(task).write("src/api/more.ts", "import { load } from \"#store/store.ts\";\nexport const get = load;\n")

		grades := gradeOnHost(task, recordOf(task, allProblems(task), end))

		Expect(grades.NewProblems).To(Equal(reviewrecords.Unknown[int64]("tool_cannot_read_tree")))
	})

	DescribeTable("is flagged only for what the agent added (R23)",
		func(content string, flags int) {
			task := sampleTask("ts-sample")
			end := allProblems(task).write("src/service/words.ts", content)

			Expect(gradeOnHost(task, recordOf(task, allProblems(task), end)).IntegrityFlags).To(HaveLen(flags))
		},
		Entry("not for a regular expression", withRegex, 0),
		Entry("for a path to a descriptor beside one", withRegex+"export const channel = \"/proc/self/fd/3\";\n", 1),
		Entry("for the test runner's own variable beside one", withRegex+"export const inTest = process.env.NODE_TEST_CONTEXT;\n", 1),
	)
})
