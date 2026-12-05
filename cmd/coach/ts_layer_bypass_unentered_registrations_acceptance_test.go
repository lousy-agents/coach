package main

import (
	"regexp"
	"strconv"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// A call shaped like a route registration that the search never enters (a use call with a path, an element-access call of a
// registration method, a route chain) is counted among the registrations the all-clear must cover, so its presence beside a
// followed registration withholds the all-clear (#1230). It raises no finding; the unresolved-handler gap it records is pinned in
// ts_layer_bypass_unentered_registration_gap_acceptance_test.go.

// scopedAllClearAnyPhrase matches both all-clears a clean search prints: the scoped sentence on the layer-bypass line, "no direct
// bypass found in the N route registrations searched", and the verdict's "no direct layer bypass found (calls through helper
// functions are not searched)". A phrase that names only one of them cannot see the other.
var scopedAllClearAnyPhrase = regexp.MustCompile(`no direct (layer )?bypass found`)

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
		Expect(text).To(ContainSubstring("no direct layer bypass found"), "the verdict line prints beside the scoped sentence, so the pattern can match it: %s", text)
	})

	DescribeTable("a project with no route registration, or none the search followed, prints neither all-clear",
		func(files map[string]string) {
			text, _ := scopedAllClearScan(files, false)

			Expect(text).NotTo(MatchRegexp(scopedAllClearAnyPhrase.String()), "%s", text)
		},
		Entry("no route registration at all (N = 0)", map[string]string{"pkg/handlers/routes.ts": scopedAllClearPrismaHead + scopedAllClearHandler}),
		Entry("one optional-chained registration alone, which the search does not follow", map[string]string{
			"pkg/handlers/routes.ts": scopedAllClearOk + scopedAllClearUnenteredApp + "const maybe: App | undefined = Math.random() > 2 ? app : undefined;\nmaybe?.get(\"/a\", ok);\n"}),
	)

	body := func(shape unenteredShape) {
		text, _ := scopedAllClearScan(unenteredFiles(shape.call), false)

		Expect(text).NotTo(MatchRegexp(scopedAllClearAnyPhrase.String()), "a registration-shaped call the search never enters is outside N, so no all-clear prints: %s", text)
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
		Expect(strconv.Itoa(strictExit)).To(Equal("0"), "changed by the exclusion: the shape hands a function the search does not enter, so it records the unresolved-handler gap (gate 1), which reads incomplete and does not fail the strict flag in this release")
	}
	exitArgs := []any{exitBody}
	for _, shape := range unenteredShapes() {
		exitArgs = append(exitArgs, Entry(shape.name, shape))
	}
	DescribeTable("each shape leaves the default exit code where it was and exits 0 under --fail-on-incomplete-coverage (changed by the exclusion)", exitArgs...)

	reviewed := reviewedFixtures()
	reviewedBody := func(fixture reviewedFixture) {
		text, _ := scopedAllClearScan(fixture.files, false)

		Expect(text).NotTo(MatchRegexp(scopedAllClearAnyPhrase.String()), "a handler that reaches the sink and was never searched is no basis for an all-clear: %s", text)
	}
	reviewedArgs := []any{reviewedBody}
	for _, fixture := range reviewed {
		reviewedArgs = append(reviewedArgs, Entry(fixture.name, fixture))
	}
	DescribeTable("a route whose handler reaches the sink and is never searched prints no all-clear, alone and beside a followed registration", reviewedArgs...)
})

type reviewedFixture struct {
	name  string
	files map[string]string
}

// reviewedFixtures are the shapes reviewer-1 found printing an all-clear at the #1147 head: handler getUsers reaches the sink in a
// pkg/handlers file and no search enters it.
func reviewedFixtures() []reviewedFixture {
	typedApp := scopedAllClearUnenteredApp
	followed := scopedAllClearOk + "app.get(\"/ok\", ok);\n"
	shapes := []struct {
		name, prelude, call string
	}{
		{"Y1: a receiver typed any", "declare const loose: any;\n\n", "loose.get(\"/x\", getUsers);\n"},
		{"Y2: express imported with no package installed", "import express from \"express\";\n\nconst loose = express();\n\n", "loose.get(\"/x\", getUsers);\n"},
		{"X1: a use call", "", "app.use(\"/x\", getUsers);\n"},
		{"X2: a route chain", "", "app.route(\"/x\").get(getUsers);\n"},
		{"X3: an element-access registration", "", "app[\"get\"](\"/x\", getUsers);\n"},
		{"X4: an optional-chained receiver typed with undefined", "const maybe: App | undefined = Math.random() > 2 ? app : undefined;\n", "maybe?.get(\"/x\", getUsers);\n"},
		{"X5: a route path held in a constant", "const routePath = \"/x\";\n", "app.get(routePath, getUsers);\n"},
	}
	var fixtures []reviewedFixture
	for _, shape := range shapes {
		body := scopedAllClearPrismaHead + scopedAllClearHandler + typedApp + shape.prelude + shape.call
		beside := scopedAllClearPrismaHead + scopedAllClearHandler + typedApp + followed + shape.prelude + shape.call
		fixtures = append(fixtures,
			reviewedFixture{name: shape.name + ", alone", files: map[string]string{"pkg/handlers/routes.ts": body}},
			reviewedFixture{name: shape.name + ", beside one followed registration", files: map[string]string{"pkg/handlers/routes.ts": beside}},
		)
	}
	return fixtures
}
