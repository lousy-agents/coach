package main

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

const expressPrismaFixtureDirectory = "testdata/fixtures/express-prisma"

// An ordinary Express and Prisma project, as a fresh clone has it: express and @prisma/client are declared in package.json
// and never installed, so no framework type declaration is visible to the scan (#1185). The expectations are written by hand
// from the fixture's own files and its manifest.json, before any run:
//   - src/index.ts registers /users (an inline handler calling prisma directly) and /feed (requireAuth, then an inline handler
//     calling prisma directly): two bypasses of the required service layer.
//   - src/routes/posts.ts creates a router with express.Router() and registers /:id on it, calling prisma directly: one bypass.
//   - src/routes/admin.ts registers /users/:id on a router src/routes/router.ts creates: one bypass.
//   - /drafts reaches prisma through listDrafts, a helper the depth-1 search does not follow, and /people through the service
//     layer: neither is a finding, and the unfollowed helper calls make the search bounded.
var _ = Describe("The hand-written Express and Prisma fixture, with no node_modules, is searched for layer bypasses (#1185)", Label("real-mise"), Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	expressPrismaRepo := func() string {
		GinkgoHelper()
		repo := newTempGitRepo()
		commitFiles(repo, scaffoldFiles(expressPrismaFixtureDirectory))
		_, err := os.Stat(filepath.Join(repo, "node_modules"))
		Expect(os.IsNotExist(err)).To(BeTrue(), "the fixture has no node_modules anywhere")
		return repo
	}

	bypassCountsByPath := func(report *codesignal.Report) map[string]int {
		counts := map[string]int{}
		for _, change := range report.ProjectChanges {
			if change.RuleID == "architecture.layer_bypass" {
				counts[change.PrimaryAnchor.Path]++
			}
		}
		return counts
	}

	It("reports one bypass per handler that calls prisma directly, none through a helper or the service layer, and a bounded search", func() {
		repo := expressPrismaRepo()
		toolchain := newTSToolchain(true)

		stdout, stderr, exitCode := toolchain.run(repo, "--baseline", "--project-language", "typescript", "--no-interactive", "--format=json")

		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		report := decodeCoachReport(stdout)
		Expect(bypassCountsByPath(report)).To(Equal(map[string]int{
			"src/index.ts":        2,
			"src/routes/posts.ts": 1,
			"src/routes/admin.ts": 1,
		}), "stdout: %.2000s", stdout)
		Expect(report.ProjectProvenance).NotTo(BeNil())
		Expect(report.ProjectProvenance.Head.Coverage.Bypass).To(Equal("bounded"))
	})
})
