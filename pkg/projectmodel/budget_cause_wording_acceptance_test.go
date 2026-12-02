package projectmodel_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/domain"
	"github.com/lousy-agents/coach/pkg/projectmodel"
)

// coldCacheRemedy is the remedy for a Go scan whose deadline passed while packages loaded, as the strategist ruled it.
const coldCacheRemedy = "In a Go project, warm the Go build cache first (`go build ./...` in each module the roots cover), which caches the standard library and dependencies; unless `GOFLAGS` includes `-trimpath` both for the warm-up and in the environment that runs coach, a Go project's own packages are compiled again on each scan. If it still exceeds the deadline, re-run on a quieter machine or narrow the roots."

// budgetCodes are the three causes a Go scan reports when its deadline passes.
var budgetCodes = []string{
	projectmodel.DiagCallGraphBudgetExceeded,
	projectmodel.DiagReachabilityBudgetExceeded,
	projectmodel.DiagLayerBypassBudgetExceeded,
}

// expectTrueBudgetAdvice holds what #1016's ruling asks of the advice for a scan whose deadline passed: it does not
// blame the machine's load, which Coach does not know; it says the deadline can pass while packages are loading; and
// it names the remedy, warming the build cache first, and the quieter machine or narrower roots when that is not enough. The layer-bypass
// code is shared with TypeScript, so the advice says it is about a Go project.
func expectTrueBudgetAdvice(message string) {
	GinkgoHelper()
	Expect(message).To(ContainSubstring("in a Go project the deadline can pass while Go packages are loading"), "what is known, and said of Go alone because the layer-bypass code is shared with TypeScript")
	Expect(message).To(ContainSubstring("cold Go build cache"))
	Expect(message).To(ContainSubstring(coldCacheRemedy), "the remedy, as ruled, warms the build cache and names the quieter machine or the narrower roots")
	Expect(message).NotTo(MatchRegexp(`because the machine`), "load is a remedy here, not a cause Coach knows")
}

func budgetAdvice(coverage domain.Coverage, code string) string {
	GinkgoHelper()
	for _, diagnostic := range domain.CanonicalCoverage(coverage).Diagnostics {
		if diagnostic.Code == code {
			return diagnostic.Message
		}
	}
	Fail("the run reports no " + code + " diagnostic")
	return ""
}

func writeBudgetLab() string {
	GinkgoHelper()
	dir := GinkgoT().TempDir()
	files := map[string]string{
		"go.mod":                  "module example.com/app\n\ngo 1.25\n",
		"pkg/service/service.go":  "package service\n\nimport \"database/sql\"\n\nfunc LoadUser() {\n\tvar db *sql.DB\n\tdb.Query(\"SELECT 1\")\n}\n",
		"pkg/handlers/handler.go": "package handlers\n\nimport (\n\t\"database/sql\"\n\t\"net/http\"\n\n\t\"example.com/app/pkg/service\"\n)\n\nfunc Handler(w http.ResponseWriter, r *http.Request) {\n\tservice.LoadUser()\n\tvar db *sql.DB\n\tdb.Query(\"SELECT 1\")\n}\n",
	}
	for name, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		Expect(os.MkdirAll(filepath.Dir(path), 0o755)).To(Succeed())
		Expect(os.WriteFile(path, []byte(content), 0o644)).To(Succeed())
	}
	return dir
}

func overrun(dir string, wall time.Duration) projectmodel.LayerBypassResult {
	GinkgoHelper()
	result, err := projectmodel.BuildGoLayerBypass(context.Background(), os.DirFS(dir), projectmodel.LayerBypassOptions{
		RequiredLayer: projectmodel.BypassLayer{Name: "service", Prefixes: []string{"pkg/service"}},
		Budgets:       projectmodel.GoBudgets{WallTime: wall},
	})
	Expect(err).NotTo(HaveOccurred())
	return result
}

var _ = Describe("the advice for a Go scan whose deadline passed is true about the cause (#1016)", func() {
	DescribeTable("the default advice for each budget cause",
		func(code string) {
			message := budgetAdvice(domain.Coverage{Diagnostics: []domain.Diagnostic{{Code: code}}}, code)

			expectTrueBudgetAdvice(message)
		},
		Entry("the call-graph build", projectmodel.DiagCallGraphBudgetExceeded),
		Entry("the reachability search", projectmodel.DiagReachabilityBudgetExceeded),
		Entry("the layer-bypass search", projectmodel.DiagLayerBypassBudgetExceeded),
	)

	It("keeps what each message already says about the result and the policy's roots", func() {
		Expect(budgetAdvice(domain.Coverage{Diagnostics: []domain.Diagnostic{{Code: projectmodel.DiagLayerBypassBudgetExceeded}}}, projectmodel.DiagLayerBypassBudgetExceeded)).
			To(And(ContainSubstring("does not mean there is no bypass"), ContainSubstring("narrow the roots")))
		Expect(budgetAdvice(domain.Coverage{Diagnostics: []domain.Diagnostic{{Code: projectmodel.DiagReachabilityBudgetExceeded}}}, projectmodel.DiagReachabilityBudgetExceeded)).
			To(And(ContainSubstring("does not mean there is none"), ContainSubstring("narrow the roots")))
		Expect(budgetAdvice(domain.Coverage{Diagnostics: []domain.Diagnostic{{Code: projectmodel.DiagCallGraphBudgetExceeded}}}, projectmodel.DiagCallGraphBudgetExceeded)).
			To(And(ContainSubstring("call facts are partial"), ContainSubstring("narrow the roots")))
	})

	It("gives the same true advice when a cold Go build cache used the deadline while packages were loading", func() {
		coldCache := GinkgoT().TempDir()
		previous, had := os.LookupEnv("GOCACHE")
		Expect(os.Setenv("GOCACHE", coldCache)).To(Succeed())
		DeferCleanup(func() {
			if had {
				Expect(os.Setenv("GOCACHE", previous)).To(Succeed())
			} else {
				Expect(os.Unsetenv("GOCACHE")).To(Succeed())
			}
		})

		result := overrun(writeBudgetLab(), time.Second)

		Expect(result.Coverage.Complete).To(BeFalse())
		expectTrueBudgetAdvice(budgetAdvice(result.Coverage, projectmodel.DiagCallGraphBudgetExceeded))
		expectTrueBudgetAdvice(budgetAdvice(result.Coverage, projectmodel.DiagLayerBypassBudgetExceeded))
	})

	It("gives the same true advice for a plain overrun with a warm cache", func() {
		result := overrun(writeBudgetLab(), time.Nanosecond)

		Expect(result.Coverage.Complete).To(BeFalse())
		expectTrueBudgetAdvice(budgetAdvice(result.Coverage, projectmodel.DiagLayerBypassBudgetExceeded))
	})

	It("completes the same scan once the printed command has warmed a fresh build cache (characterization: the printed route works)", func() {
		dir := writeBudgetLab()
		warmed := GinkgoT().TempDir()
		previous, had := os.LookupEnv("GOCACHE")
		Expect(os.Setenv("GOCACHE", warmed)).To(Succeed())
		DeferCleanup(func() {
			if had {
				Expect(os.Setenv("GOCACHE", previous)).To(Succeed())
			} else {
				Expect(os.Unsetenv("GOCACHE")).To(Succeed())
			}
		})

		build := exec.Command("go", "build", "./...")
		build.Dir = dir
		output, err := build.CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), "the printed command: %s", output)

		result := overrun(dir, 60*time.Second)
		Expect(result.Coverage.Complete).To(BeTrue(), "after the printed command, the scan finishes inside the deadline")
	})

	It("says a node or edge budget is cleared by narrowing the roots", func() {
		message := budgetAdvice(domain.Coverage{Diagnostics: []domain.Diagnostic{{Code: projectmodel.DiagCallGraphBudgetExceeded}}}, projectmodel.DiagCallGraphBudgetExceeded)

		Expect(message).To(ContainSubstring("to clear a node or edge budget, narrow the roots"))
	})

	It("does not state Go cache advice as fact for the layer-bypass cause that a TypeScript scan also prints", func() {
		message := defaultMessageOf(domain.DiagLayerBypassBudgetExceeded)

		Expect(message).To(ContainSubstring("In a Go project, warm the Go build cache first"))
		Expect(message).NotTo(MatchRegexp(`(^|[.;] )Warm the Go build cache`), "unscoped advice would be false on a TypeScript scan")
		Expect(message).NotTo(MatchRegexp(`(^|[.;] )The project's own packages are compiled`), "unscoped advice would be false on a TypeScript scan")
	})
})
