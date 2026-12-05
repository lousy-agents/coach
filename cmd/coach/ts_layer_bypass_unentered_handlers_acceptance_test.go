package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// A route whose handler is not a function declaration the search can enter is a registration the all-clear must cover, so
// it withholds the all-clear alone and beside a followed registration, until the search learns to enter that handler form
// (#1230).

type unenteredHandler struct {
	name  string
	files map[string]string
}

func unenteredHandlerFixtures() []unenteredHandler {
	sink := "const users = await prisma.user.findMany();\n  console.log(users, req, res);\n"
	followed := scopedAllClearApp + scopedAllClearOk + "app.get(\"/ok\", ok);\n"
	forms := []struct {
		name, declaration, registration string
		extra                           map[string]string
	}{
		{"an inline arrow function", "", "app.get(\"/users\", async (req: unknown, res: unknown) => {\n  " + sink + "});\n", nil},
		{"an inline function expression", "", "app.get(\"/users\", async function (req: unknown, res: unknown) {\n  " + sink + "});\n", nil},
		{"a function bound to a const", "const getUsers = async (req: unknown, res: unknown): Promise<void> => {\n  " + sink + "};\n", "app.get(\"/users\", getUsers);\n", nil},
		{"a function expression bound to a const", "const getUsers = async function (req: unknown, res: unknown): Promise<void> {\n  " + sink + "};\n", "app.get(\"/users\", getUsers);\n", nil},
		{"a function bound to a const in another file and imported", "import { getUsers } from \"./bound\";\n", "app.get(\"/users\", getUsers);\n",
			map[string]string{"pkg/handlers/bound.ts": scopedAllClearPrismaHead + "export const getUsers = async (req: unknown, res: unknown): Promise<void> => {\n  " + sink + "};\n"}},
	}
	var fixtures []unenteredHandler
	for _, form := range forms {
		alone := map[string]string{"pkg/handlers/routes.ts": scopedAllClearPrismaHead + scopedAllClearApp + form.declaration + form.registration}
		beside := map[string]string{"pkg/handlers/routes.ts": scopedAllClearPrismaHead + followed + form.declaration + form.registration}
		for name, contents := range form.extra {
			alone[name], beside[name] = contents, contents
		}
		fixtures = append(fixtures,
			unenteredHandler{name: form.name + ", alone", files: alone},
			unenteredHandler{name: form.name + ", beside one followed registration", files: beside},
		)
	}
	return fixtures
}

var _ = Describe("a route handler the search never enters withholds the TypeScript layer-bypass all-clear (#1230)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	body := func(fixture unenteredHandler) {
		text, _ := scopedAllClearScan(fixture.files, false)

		Expect(text).NotTo(MatchRegexp(scopedAllClearAnyPhrase.String()), "a handler the search never entered is no basis for an all-clear: %s", text)
	}
	args := []any{body}
	for _, fixture := range unenteredHandlerFixtures() {
		args = append(args, Entry(fixture.name, fixture))
	}
	DescribeTable("a handler form the search does not enter, alone and beside a followed registration, prints no all-clear", args...)
})
