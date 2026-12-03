package main

import (
	"strconv"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// A call shaped like a route registration that the search never enters (a use call with a path, an element-access call of a
// registration method, a route chain) is counted among the registrations the all-clear must cover, so its presence beside a
// followed registration withholds the all-clear. It raises no gap, no finding and no exit change (#1230).

const scopedAllClearUnenteredApp = "interface App {\n  get(path: string, handler: (req: unknown, res: unknown) => void): void;\n" +
	"  use(path: string, handler: (req: unknown, res: unknown) => void): void;\n" +
	"  route(path: string): { get(handler: (req: unknown, res: unknown) => void): void };\n}\ndeclare const app: App;\n\n"

type unenteredShape struct {
	name string
	call string
}

func unenteredShapes() []unenteredShape {
	return []unenteredShape{
		{name: "use with a string path", call: "app.use(\"/x\", ok);\n"},
		{name: "use with a template path", call: "app.use(`/x`, ok);\n"},
		{name: "element access with a string-literal registration method", call: "app[\"get\"](\"/x\", ok);\n"},
		{name: "a route chain", call: "app.route(\"/x\").get(ok);\n"},
	}
}

func unenteredFiles(extra string) map[string]string {
	code := scopedAllClearUnenteredApp + scopedAllClearOk + "app.get(\"/ok\", ok);\n" + extra
	return map[string]string{"pkg/handlers/routes.ts": code}
}

var _ = Describe("a registration-shaped call the search never enters withholds the TypeScript layer-bypass all-clear (#1230)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	It("prints the all-clear for the one followed registration when nothing else is shaped like one (the control)", func() {
		text, _ := scopedAllClearScan(unenteredFiles(""), false)

		match := scopedAllClearCount.FindStringSubmatch(text)
		Expect(match).NotTo(BeNil(), "%s", text)
		Expect(match[1]).To(Equal("1"), "%s", text)
	})

	body := func(shape unenteredShape) {
		text, _ := scopedAllClearScan(unenteredFiles(shape.call), false)

		Expect(text).NotTo(ContainSubstring(scopedAllClearPhrase), "a registration-shaped call the search never enters is outside N, so no all-clear prints: %s", text)
	}
	args := []any{body}
	for _, shape := range unenteredShapes() {
		args = append(args, Entry(shape.name, shape))
	}
	DescribeTable("each shape beside one followed registration prints no all-clear", args...)

	exitBody := func(shape unenteredShape) {
		_, defaultExit := scopedAllClearScan(unenteredFiles(shape.call), false)
		_, strictExit := scopedAllClearScan(unenteredFiles(shape.call), true)

		Expect(strconv.Itoa(defaultExit)).To(Equal("0"), "the default exit code is unchanged")
		Expect(strconv.Itoa(strictExit)).To(Equal("0"), "the strict exit code is unchanged: the shape raises no gap")
	}
	exitArgs := []any{exitBody}
	for _, shape := range unenteredShapes() {
		exitArgs = append(exitArgs, Entry(shape.name, shape))
	}
	DescribeTable("each shape leaves the exit codes where they were", exitArgs...)
})
