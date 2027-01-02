package main

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const aliasedTSConfig = `{"compilerOptions":{"module":"esnext","moduleResolution":"bundler","noEmit":true,"paths":{"@app/*":["./src/*"]}},"include":["src"]}` + "\n"

func forbiddenPairs(report initLanguagesReport) []string {
	if report.Policy == nil {
		return nil
	}
	var pairs []string
	for _, rule := range report.Policy.ForbiddenImports {
		pairs = append(pairs, strings.TrimPrefix(rule.From, "src-")+">"+strings.TrimPrefix(rule.To, "src-"))
	}
	return pairs
}

var _ = Describe("the imports coach codesignal --init reads in a TypeScript project (TRUE-0)", Label("ts-project-backend"), func() {
	DescribeTable("TRUE-0, IMP-1: proposes no rule that a committed import contradicts",
		func(contents string) {
			repo := newTypeScriptShopRepo()
			commitFile(repo, "src/db/audit.ts", contents)

			report, _ := runCoachInitLanguages(repo, nil)

			Expect(report.Status).To(Equal("proposed"), "rules: %+v", report.Rules)
			Expect(forbiddenPairs(report)).To(ContainElement("db>services"))
			Expect(forbiddenPairs(report)).NotTo(ContainElement("db>routes"))
		},
		Entry("a static import", "import { orders } from '../routes/orders'\n\nexport const audit = () => orders()\n"),
		Entry("a side-effect import", "import '../routes/orders'\n"),
		Entry("a re-export", "export * from '../routes/orders'\n"),
		Entry("a type-only import", "import type { orders } from '../routes/orders'\n\nexport type Audit = typeof orders\n"),
		Entry("IMP-1: import = require()", "import routes = require('../routes/orders')\n\nexport const audit = () => routes.orders()\n"),
		Entry("IMP-1: export import = require()", "export import routes = require('../routes/orders')\n"),
		Entry("IMP-1: an import() type", "export type Audit = typeof import('../routes/orders')\n"),
		Entry("IMP-1: an import() type with a qualifier", "export type Audit = import('../routes/orders').Order\n"),
		Entry("require", "declare const require: (name: string) => any\n\nexport const audit = () => require('../routes/orders')\n"),
		Entry("a literal dynamic import", "export const audit = () => import('../routes/orders')\n"),
	)

	DescribeTable("SHIM-1: reads an import that an ambient module declaration also names as if the declaration were absent",
		func(declared string) {
			repo := newTypeScriptShopRepo()
			commitFile(repo, "tsconfig.json", aliasedTSConfig)
			commitFile(repo, "src/shims.d.ts", "declare module '"+declared+"' {\n  export const orders: () => number\n}\n")
			commitFile(repo, "src/db/audit.ts", "import { orders } from '@app/routes/orders'\n\nexport const audit = () => orders()\n")

			report, _ := runCoachInitLanguages(repo, nil)

			Expect(report.Status).To(Equal("proposed"), "rules: %+v", report.Rules)
			Expect(forbiddenPairs(report)).NotTo(ContainElement("db>routes"))
		},
		Entry("by its exact name", "@app/routes/orders"),
		Entry("by a wildcard", "@app/*"),
	)
})

var _ = Describe("what coach codesignal --init says where it could not follow a TypeScript project's imports (TRUE-1)", Label("ts-project-backend"), func() {
	DescribeTable("TRUE-1: proposes no rule, and names what leaves the direction unknown",
		func(files map[string]string, named []string) {
			repo := newTypeScriptShopRepo()
			for file, contents := range files {
				commitFile(repo, file, contents)
			}

			report, _ := runCoachInitLanguages(repo, nil)

			Expect(report.Status).To(Equal("no_rules"), "pairs: %v", forbiddenPairs(report))
			Expect(report.Rules[0].Reason).To(ContainSubstring("cannot say how the parts depend on each other"))
			for _, name := range named {
				Expect(report.Rules[0].Reason).To(ContainSubstring(name))
			}
			Expect(report.NextAction.Kind).To(Equal("scan"))
		},
		Entry("a computed import()", map[string]string{
			"src/db/audit.ts": "export const load = (name: string) => import(name)\n",
		}, []string{"import(name)", "src/db/audit.ts"}),
		Entry("a computed require", map[string]string{
			"src/db/audit.ts": "declare const require: (name: string) => any\n\nexport const load = (name: string) => require(`../${name}`)\n",
		}, []string{"src/db/audit.ts"}),
		Entry("a JavaScript file that re-exports another part", map[string]string{
			"src/db/legacy.js": "export * from '../routes/orders'\n",
			"src/db/audit.ts":  "export * from './legacy.js'\n",
		}, []string{"src/db/legacy.js"}),
		Entry("a JavaScript file under a part that nothing imports", map[string]string{
			"src/db/seed.mjs": "import '../routes/orders.js'\n",
		}, []string{"src/db/seed.mjs"}),
		Entry("a JavaScript file outside every part that a part imports", map[string]string{
			"legacy.js":       "export * from './src/routes/orders'\n",
			"src/db/audit.ts": "export * from '../../legacy.js'\n",
		}, []string{"legacy.js"}),
		Entry("a folder of .vue files", map[string]string{
			"src/views/App.vue": "<template/>\n",
		}, []string{"src/views/App.vue"}),
		Entry("a .svelte file under a part", map[string]string{
			"src/db/Row.svelte": "<div/>\n",
		}, []string{"src/db/Row.svelte"}),
		Entry("a # import that reaches no file", map[string]string{
			"src/db/audit.ts": "import '#routes/orders'\n",
		}, []string{"#routes/orders", "src/db/audit.ts"}),
		Entry("a computed import in a file outside every part that a part imports", map[string]string{
			"src/loader.ts":   "export const load = (name: string) => import(name)\n",
			"src/db/audit.ts": "export * from '../loader'\n",
		}, []string{"import(name)", "src/loader.ts"}),
	)

	DescribeTable("TRUE-1: still proposes where nothing under or reached by a part is unread",
		func(file, contents string) {
			repo := newTypeScriptShopRepo()
			commitFile(repo, file, contents)

			report, _ := runCoachInitLanguages(repo, nil)

			Expect(report.Status).To(Equal("proposed"), "rules: %+v", report.Rules)
			Expect(forbiddenPairs(report)).To(ContainElements("db>routes", "db>services"))
		},
		Entry("a JavaScript configuration at the root", "eslint.config.js", "export default []\n"),
		Entry("a script outside src", "scripts/build.mjs", "export {}\n"),
		Entry("a JavaScript test file under a part", "src/db/client.test.js", "import './client'\n"),
		Entry("a computed import in a test file", "src/db/client.test.ts", "export const load = (name: string) => import(name)\n"),
		Entry("a computed import outside every part that nothing imports", "src/loader.ts", "export const load = (name: string) => import(name)\n"),
	)
})
