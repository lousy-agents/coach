package main

import (
	"fmt"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

var _ = Describe("coach codesignal --project-language typescript: an extends base not named tsconfig*.json that the sidecar cannot be given (#1095)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	scanCommitted := func(repo string) *codesignal.Report {
		stdout, stderr, _ := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--project-language", "typescript", "--format=json")
		ExpectWithOffset(1, stdout).NotTo(BeEmpty(), "stderr: %s", stderr)
		return decodeCoachReport(stdout)
	}

	expectIncompleteWithCause := func(report *codesignal.Report) {
		ExpectWithOffset(1, report.ProjectCoverage).NotTo(BeNil())
		ExpectWithOffset(1, report.ProjectCoverage.Complete).To(BeFalse(), "a base the collector does not forward leaves the read incomplete")
		ExpectWithOffset(1, report.IncompleteCauses).NotTo(BeEmpty(), "the incomplete read names its cause")
	}

	When("the base the committed tsconfig.json extends is a committed alias that the sidecar reads", func() {
		It("reports the forbidden import the alias resolves to, and the scan is complete", func() {
			repo := wtBaseRepo(wtExtendingConfig, wtBaseWithAlias, wtHandlersAliasedDB)

			report := scanCommitted(repo)
			Expect(report.ProjectCoverage.Complete).To(BeTrue(), "the committed chain reads completely")
			Expect(layerViolationCount(report)).To(Equal(1))
		})
	})

	When("the base is larger than the byte cap and has no extends of its own", func() {
		It("is read in full, so the read is complete and lists tsc's two files", func() {
			oversized := `{"include":["../pkg"]}` + "\n" + strings.Repeat(" ", 1<<20)
			repo := wtBaseRepo(wtExtendingConfig, oversized, wtHandlersPlaceholder)

			report := scanCommitted(repo)
			Expect(report.ProjectCoverage.Complete).To(BeTrue(), "the cap bounds only the reads of configs for their extends: %+v", report.ProjectCoverage)
			Expect(report.ProjectCoverage.Counts["files_analyzed"]).To(Equal(2), "tsc lists pkg/db/d.ts and pkg/handlers/h.ts")
		})
	})

	When("the base is larger than the byte cap and its own extends is past the cap", func() {
		It("either lists tsc's two files, or reads incomplete naming the target the cap did not follow", func() {
			oversized := `{"extends":"./shared.json"}` + "\n" + strings.Repeat(" ", 1<<20)
			repo := wtFillRepo(newTempGitRepo(), map[string]string{
				"tsconfig.json":       wtExtendingConfig,
				wtBasePath:            oversized,
				"configs/shared.json": `{"include":["../pkg"]}` + "\n",
				"pkg/handlers/h.ts":   wtHandlersPlaceholder,
			})

			report := scanCommitted(repo)
			if report.ProjectCoverage.Complete {
				Expect(report.ProjectCoverage.Counts["files_analyzed"]).To(Equal(2), "a complete read must list tsc's files")
				return
			}
			Expect(wtCoverageNames(report, "configs/shared.json")).To(BeTrue(), "the cut-off target must be named: %+v", report.IncompleteCauses)
		})
	})

	When("the extends chain runs past the cap on forwarded targets", func() {
		It("reads incomplete with a cause once the cap stops the chain", func() {
			files := map[string]string{
				"tsconfig.json":     `{"extends":"./chain/c0.json"}` + "\n",
				"pkg/handlers/h.ts": wtHandlersPlaceholder,
			}
			for i := 0; i < 300; i++ {
				files[fmt.Sprintf("chain/c%d.json", i)] = fmt.Sprintf(`{"extends":"./c%d.json"}`+"\n", i+1)
			}
			repo := wtFillRepo(newTempGitRepo(), files)

			expectIncompleteWithCause(scanCommitted(repo))
		})
	})

	When("the extends target is outside the repository", func() {
		It("reads incomplete with a cause that names the outside file", func() {
			repo := wtFillRepo(newTempGitRepo(), map[string]string{
				"tsconfig.json":     `{"extends":"../outside.json"}` + "\n",
				"pkg/handlers/h.ts": wtHandlersPlaceholder,
			})

			report := scanCommitted(repo)
			expectIncompleteWithCause(report)
			Expect(wtCoverageNames(report, "outside.json")).To(BeTrue(), "the cause names outside.json")
		})
	})

	When("the extends target is a committed file under node_modules", func() {
		It("reads incomplete with a cause that names the node_modules file", func() {
			repo := newTempGitRepo()
			commitFile(repo, "node_modules/pkg/base.json", `{"include":["../pkg"]}`+"\n")
			repo = wtFillRepo(repo, map[string]string{
				"tsconfig.json":     `{"extends":"./node_modules/pkg/base.json"}` + "\n",
				"pkg/handlers/h.ts": wtHandlersPlaceholder,
			})

			report := scanCommitted(repo)
			expectIncompleteWithCause(report)
			Expect(wtCoverageNames(report, "node_modules/pkg/base.json")).To(BeTrue(), "the cause names the node_modules file")
		})
	})

	When("the base is malformed JSON", func() {
		It("reads incomplete with a cause", func() {
			repo := wtBaseRepo(wtExtendingConfig, `{"include":[`+"\n", wtHandlersPlaceholder)

			expectIncompleteWithCause(scanCommitted(repo))
		})
	})
})
