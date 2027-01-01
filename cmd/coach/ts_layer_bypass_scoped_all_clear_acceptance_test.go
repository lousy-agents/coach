package main

import (
	"regexp"
	"strconv"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// A TypeScript layer-bypass all-clear says what it searched: "no direct bypass found in the N route registrations searched".
// It prints only when every route registration is followed, and N then counts all of them. If any registration is unsearched,
// no all-clear prints and the unsearched-handler gap speaks instead. When N is 0 no all-clear prints (#1230). The issue names
// no JSON field for N, so only the text is pinned here.
// Each fixture's exit codes, default and strict, are pinned to the #1147 base head this change builds on: #1147 makes an
// unsearched handler a strict exit 3, and this change neither undoes nor extends that. The main exit codes are recorded beside each pin.

const (
	scopedAllClearPhrase     = "no direct bypass found"
	scopedAllClearGap        = "at least 1 route handler was not searched"
	scopedAllClearPrismaHead = "import { PrismaClient } from \"@prisma/client\";\n\nconst prisma = new PrismaClient();\n\n"
	scopedAllClearHandler    = "export async function getUsers(req: unknown, res: unknown): Promise<void> {\n  const users = await prisma.user.findMany();\n  console.log(users, req, res);\n}\n"
	scopedAllClearOk         = "export function ok(req: unknown, res: unknown): void {\n  console.log(req, res);\n}\n"
	scopedAllClearApp        = "interface App {\n  get(path: string, handler: (req: unknown, res: unknown) => void): void;\n}\ndeclare const app: App;\n\n"
	scopedAllClearHandlerFn  = "(req: unknown, res: unknown) => void"
)

var scopedAllClearCount = regexp.MustCompile(`no direct bypass found in the (\d+) route registrations? searched`)

type scopedAllClearFixture struct {
	name  string
	files map[string]string
}

func scopedAllClearRepo(files map[string]string) string {
	repo := newTempGitRepo()
	commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
	commitFile(repo, "tsconfig.json", tsProjectTSConfigJSON)
	commitFile(repo, "pkg/db/d.ts", tsRealDbFile)
	commitFile(repo, "pkg/service/svc.ts", tsServiceNoopFile)
	commitFile(repo, "vendor/prisma-client/package.json", tsPrismaClientPackageJSON)
	commitFile(repo, "vendor/prisma-client/index.ts", tsPrismaClientIndexTS)
	for name, contents := range files {
		commitFile(repo, name, contents)
	}
	commitFile(repo, "project.json", tsLayerBypassRequiredConfigJSON)
	installRealTypescriptCompiler(repo, true)
	return repo
}

func scopedAllClearScan(files map[string]string, strict bool) (string, int) {
	args := []string{"--project-config", "project.json", "--project-language", "typescript", "--format=text"}
	if strict {
		args = append(args, "--fail-on-incomplete-coverage")
	}
	stdout, _, exitCode := runCoachCodesignalBaselineRaw(scopedAllClearRepo(files), args...)
	return string(stdout), exitCode
}

// scopedAllClearFill puts the interface's options type into the fluent template.
func scopedAllClearFill(template, optionsType string) string {
	return strings.Replace(template, "%s", optionsType, 1)
}

// scopedAllClearShape puts one unsearched registration beside one followed registration, so the search is live and any
// all-clear it prints is in scope for the shape.
func scopedAllClearShape(code string) map[string]string {
	live := scopedAllClearApp + scopedAllClearOk + "app.get(\"/ok\", ok);\n"
	return map[string]string{"pkg/handlers/users.ts": scopedAllClearPrismaHead + scopedAllClearHandler + live + code}
}

// scopedAllClearAllFixtures is every fixture the exit-code rows cover: the four shapes, the unscoped cases, and the mixed case.
func scopedAllClearAllFixtures() []scopedAllClearFixture {
	fixtures := scopedAllClearShapes()
	fixtures = append(fixtures, scopedAllClearFixture{name: "zero registrations", files: map[string]string{"pkg/handlers/users.ts": scopedAllClearPrismaHead + scopedAllClearHandler, "pkg/handlers/health.ts": tsEnteredHealthRouteFile}})
	for _, count := range []int{1, 2, 3} {
		fixtures = append(fixtures, scopedAllClearFixture{name: strconv.Itoa(count) + " followed registration(s)", files: scopedAllClearCleanRegistrations(count)})
	}
	return append(fixtures, scopedAllClearFixture{name: "mixed: one followed, one unsearched", files: scopedAllClearMixed()})
}

// Pins are the #1147 base head's default and strict exit codes; the trailing comment records main's.
var scopedAllClearBaseExit = map[string][2]int{
	"shape 1: two-argument options typed Partial with a hook":               {0, 0}, // main: 0 default, 0 strict
	"shape 2a: hook-only options typed any":                                 {0, 0}, // main: 0 default, 0 strict
	"shape 2b: hook-only options typed object":                              {0, 0}, // main: 0 default, 0 strict
	"shape 2c: hook-only options typed {}":                                  {0, 0}, // main: 0 default, 0 strict
	"shape 2d: hook-only options typed Record of handlers":                  {0, 0}, // main: 0 default, 0 strict
	"shape 3a: lone spread into options typed as a handler index signature": {0, 0}, // main: 0 default, 0 strict
	"shape 3b: lone spread into options typed object":                       {0, 0}, // main: 0 default, 0 strict
	"shape 4a: route path built from a template":                            {0, 0}, // main: 0 default, 0 strict
	"shape 4b: optional-chained receiver":                                   {0, 0}, // main: 0 default, 0 strict; the unresolved-handler gap (gate 1) now reads incomplete, and the strict exclusion keeps it at 0
	"zero registrations":                                                    {0, 0}, // main: 0 default, 0 strict
	"1 followed registration(s)":                                            {0, 0}, // main: 0 default, 0 strict
	"2 followed registration(s)":                                            {0, 0}, // main: 0 default, 0 strict
	"3 followed registration(s)":                                            {0, 0}, // main: 0 default, 0 strict
	"mixed: one followed, one unsearched":                                   {0, 0}, // main: 0 default, 0 strict
}

func scopedAllClearShapes() []scopedAllClearFixture {
	// Each shape is a two-argument Fastify-style call, path and options, where the route handler getUsers reaches the sink.
	// Only the options parameter's type and what the options object carries vary.
	twoArg := "interface Fastify {\n  get(path: string, options: %s): void;\n}\ndeclare const fastify: Fastify;\n\n"
	hookOnly := "fastify.get(\"/users\", { preHandler: getUsers });\n"
	handlerInOptions := "fastify.get(\"/users\", { preHandler: auth, handler: getUsers });\n"
	spreadHandler := "const base = { handler: getUsers };\nfastify.get(\"/users\", { ...base });\n"
	auth := "export function auth(req: unknown, res: unknown): void {\n  console.log(req, res);\n}\n"
	return []scopedAllClearFixture{
		{name: "shape 1: two-argument options typed Partial with a hook",
			files: scopedAllClearShape(auth + scopedAllClearFill(twoArg, "Partial<{ preHandler: "+scopedAllClearHandlerFn+" }>") + handlerInOptions)},
		{name: "shape 2a: hook-only options typed any", files: scopedAllClearShape(scopedAllClearFill(twoArg, "any") + hookOnly)},
		{name: "shape 2b: hook-only options typed object", files: scopedAllClearShape(scopedAllClearFill(twoArg, "object") + hookOnly)},
		{name: "shape 2c: hook-only options typed {}", files: scopedAllClearShape(scopedAllClearFill(twoArg, "{}") + hookOnly)},
		{name: "shape 2d: hook-only options typed Record of handlers", files: scopedAllClearShape(scopedAllClearFill(twoArg, "Record<string, "+scopedAllClearHandlerFn+">") + hookOnly)},
		{name: "shape 3a: lone spread into options typed as a handler index signature",
			files: scopedAllClearShape(scopedAllClearFill(twoArg, "Record<string, "+scopedAllClearHandlerFn+">") + spreadHandler)},
		{name: "shape 3b: lone spread into options typed object",
			files: scopedAllClearShape(scopedAllClearFill(twoArg, "object") + spreadHandler)},
		{name: "shape 4a: route path built from a template",
			files: scopedAllClearShape(scopedAllClearApp + "app.get(`/users`, getUsers);\n")},
		{name: "shape 4b: optional-chained receiver",
			files: scopedAllClearShape(scopedAllClearApp + "declare const maybe: App | undefined;\n\nmaybe?.get(\"/users\", getUsers);\n")},
	}
}

func scopedAllClearCleanRegistrations(count int) map[string]string {
	code := scopedAllClearApp + scopedAllClearOk
	for i := 0; i < count; i++ {
		code += "app.get(\"/r" + strconv.Itoa(i) + "\", ok);\n"
	}
	return map[string]string{"pkg/handlers/routes.ts": code}
}

// scopedAllClearUnsearchedFile holds a registration the search cannot enter: a spread of a handler object into the options.
func scopedAllClearUnsearchedFile() string {
	return scopedAllClearPrismaHead + scopedAllClearHandler + "interface Fastify {\n  get(path: string, options: Record<string, " + scopedAllClearHandlerFn + ">): void;\n}\ndeclare const fastify: Fastify;\n\n" + "const base = { handler: getUsers };\nfastify.get(\"/users\", { ...base });\n"
}

func scopedAllClearMixed() map[string]string {
	// One registration the search enters (the clean handler) beside one it cannot enter.
	return map[string]string{
		"pkg/handlers/followed.ts":   scopedAllClearApp + scopedAllClearOk + "app.get(\"/a\", ok);\n",
		"pkg/handlers/unsearched.ts": scopedAllClearUnsearchedFile(),
	}
}

func scopedAllClearMixedWithFinding() map[string]string {
	// One followed registration whose handler calls the sink directly, beside the same unsearched registration.
	return map[string]string{
		"pkg/handlers/followed.ts":   scopedAllClearPrismaHead + scopedAllClearHandler + scopedAllClearApp + "app.get(\"/users\", getUsers);\n",
		"pkg/handlers/unsearched.ts": scopedAllClearUnsearchedFile(),
	}
}

var _ = Describe("the TypeScript layer-bypass all-clear names the route registrations it searched (#1230)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	shapeBody := func(shape scopedAllClearFixture) {
		text, _ := scopedAllClearScan(shape.files, false)

		Expect(text).NotTo(MatchRegexp(scopedAllClearAnyPhrase.String()), "a route shape that reaches the sink prints no all-clear: %s", text)
	}
	shapeArgs := []any{shapeBody}
	for _, shape := range scopedAllClearShapes() {
		shapeArgs = append(shapeArgs, Entry(shape.name, shape))
	}
	DescribeTable("each of the four route shapes prints no all-clear", shapeArgs...)

	It("prints no all-clear when no route registration was searched", func() {
		text, _ := scopedAllClearScan(map[string]string{"pkg/handlers/users.ts": scopedAllClearPrismaHead + scopedAllClearHandler}, false)

		Expect(text).NotTo(MatchRegexp(scopedAllClearAnyPhrase.String()), "N is 0, so no all-clear is printed: %s", text)
	})

	countBody := func(count int) {
		text, _ := scopedAllClearScan(scopedAllClearCleanRegistrations(count), false)

		match := scopedAllClearCount.FindStringSubmatch(text)
		Expect(match).NotTo(BeNil(), "an all-clear that says what it searched is expected: %s", text)
		Expect(match[1]).To(Equal(strconv.Itoa(count)), "N counts every followed registration: %s", text)
	}
	countArgs := []any{countBody}
	for _, count := range []int{1, 2, 3} {
		countArgs = append(countArgs, Entry(strconv.Itoa(count)+" followed registration(s)", count))
	}
	DescribeTable("when every registration is followed, N equals the registration count", countArgs...)

	It("prints no all-clear when one of two registrations is unsearched, and still reports the unsearched handler", func() {
		text, _ := scopedAllClearScan(scopedAllClearMixed(), false)

		Expect(text).NotTo(MatchRegexp(scopedAllClearAnyPhrase.String()), "an unsearched registration suppresses the all-clear: %s", text)
		Expect(text).To(ContainSubstring(scopedAllClearGap), "the unsearched handler is still reported: %s", text)
	})

	It("prints the bypass finding and the unsearched-handler gap, with no all-clear, when a followed registration has a finding", func() {
		text, _ := scopedAllClearScan(scopedAllClearMixedWithFinding(), false)

		Expect(text).To(ContainSubstring("rule_id: architecture.layer_bypass"), "the followed registration's bypass finding prints: %s", text)
		Expect(text).To(ContainSubstring(scopedAllClearGap), "the unsearched handler is still reported: %s", text)
		Expect(text).NotTo(MatchRegexp(scopedAllClearAnyPhrase.String()), "an unsearched registration suppresses the all-clear: %s", text)
	})

	exitBody := func(shape scopedAllClearFixture) {
		pinned, known := scopedAllClearBaseExit[shape.name]
		Expect(known).To(BeTrue(), "no base exit codes are pinned for %s", shape.name)
		_, defaultExit := scopedAllClearScan(shape.files, false)
		_, strictExit := scopedAllClearScan(shape.files, true)

		Expect(defaultExit).To(Equal(pinned[0]), "the default exit code on the #1147 base head")
		Expect(strictExit).To(Equal(pinned[1]), "the strict exit code on the #1147 base head")
	}
	exitArgs := []any{exitBody}
	for _, fixture := range scopedAllClearAllFixtures() {
		exitArgs = append(exitArgs, Entry(fixture.name, fixture))
	}
	DescribeTable("the default and strict exit codes match the #1147 base head for each fixture", exitArgs...)
})
