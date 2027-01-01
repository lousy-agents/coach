package main

import (
	"regexp"
	"slices"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/internal/tstestutil"
)

// Gate 6 (#282): a person who clones a create-vite scaffold has no node_modules. The scaffold declares typescript ~7.0.2,
// which a compiler Coach supports satisfies, so the only thing missing is the install, and the scan says to run it. Once the
// compiler is in node_modules, the rerun the scan printed reads the scaffold complete. The compiler is copied from
// js/semantics, as every real-compiler spec does: nothing is fetched into the scaffold.
var _ = Describe("A create-vite scaffold with no install tells the person to run the install, then reads complete on the rerun (gate 6, #282)", Label("ts-project-backend"), func() {
	const rerun = "coach codesignal --baseline --project-language typescript"
	installLine := "coach codesignal: Coach cannot install TypeScript for this project. Run your package manager's install (npm, pnpm, or Bun), then rerun: " + rerun
	scanArgs := []string{"codesignal", "--baseline", "--project-language", "typescript"}

	expectInstallLineAlone := func(stderr []byte, line string) {
		GinkgoHelper()
		Expect(string(stderr)).To(MatchRegexp(`(?m)^`+regexp.QuoteMeta(line)+`$`), "the install line is printed whole, on its own line: %s", stderr)
	}

	DescribeTable("without a terminal, with Node not from mise, prints the install line and exits 2",
		func(scaffold viteScaffold) {
			requireSupportedTypeScript(scaffold)
			repo := uninstalledScaffoldRepo(scaffold.template, viteRootsPolicy, nil)

			_, stderr, exitCode := runCoachBinary(commandPath, repo, newTSToolchain(false).env, append(scanArgs, "--no-interactive")...)

			Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
			expectInstallLineAlone(stderr, installLine)
			Expect(string(stderr)).NotTo(ContainSubstring("mise exec"), "this Node is not from mise: %s", stderr)
		}, scaffoldEntries())

	DescribeTable("at a terminal, with Node not from mise, prints the same install line and exits 2",
		func(scaffold viteScaffold) {
			requireSupportedTypeScript(scaffold)
			repo := uninstalledScaffoldRepo(scaffold.template, viteRootsPolicy, nil)

			_, stderr, _, exitCode := runCoachBinaryWithControllingTerminal(commandPath, repo, newTSToolchain(false).env, "", scanArgs...)

			Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
			expectInstallLineAlone(stderr, installLine)
		}, scaffoldEntries())

	DescribeTable("with Node from mise, prints the install through mise exec and the rerun through mise exec, and exits 2",
		func(scaffold viteScaffold) {
			requireSupportedTypeScript(scaffold)
			repo := uninstalledScaffoldRepo(scaffold.template, viteRootsPolicy, nil)
			path, dataDir := stubNodeUnderMiseData()
			env := append(stubToolchainEnv(path), "MISE_DATA_DIR="+dataDir)

			_, stderr, exitCode := runCoachBinary(commandPath, repo, env, append(scanArgs, "--no-interactive")...)

			Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
			expectInstallLineAlone(stderr, "coach codesignal: Coach cannot install TypeScript for this project. Run your package manager's install (npm, pnpm, or Bun); "+miseInstallClause+", then rerun: mise exec -- "+rerun)
			expectEveryMiseExecIsACommand(string(stderr))
		}, scaffoldEntries())

	DescribeTable("after the compiler is installed, the printed rerun reads complete, exits 0 under --fail-on-incomplete-coverage, and draws only the scaffold's own findings",
		func(scaffold viteScaffold) {
			requireSupportedTypeScript(scaffold)
			repo := uninstalledScaffoldRepo(scaffold.template, viteRootsPolicy, nil)
			toolchain := newTSToolchain(false)
			_, stderr, exitCode := runCoachBinary(commandPath, repo, toolchain.env, append(scanArgs, "--no-interactive")...)
			Expect(exitCode).To(Equal(2), "the scan before the install is the one this row follows: %s", stderr)
			expectInstallLineAlone(stderr, installLine)

			tstestutil.InstallTypeScriptCompilerVersion(repo, scaffoldTypescriptVersion)
			printed := strings.Fields(strings.TrimPrefix(rerun, "coach "))
			stdout, stderr, exitCode := runCoachBinary(commandPath, repo, toolchain.env, append(printed, "--no-interactive", "--fail-on-incomplete-coverage", "--format=json")...)

			report := decodeCoachReport(stdout)
			Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s stderr: %s", stdout, stderr)
			Expect(report.ProjectCoverage.Complete).To(BeTrue(), "%+v", report.ProjectCoverage)
			Expect(report.ProjectCoverage.Counts["files_analyzed"]).To(Equal(scaffold.sources), "%+v", report.ProjectCoverage)
			var found []string
			for _, signal := range report.Signals {
				found = append(found, signal.RuleID+" "+signal.Path)
			}
			slices.Sort(found)
			Expect(found).To(Equal(scaffold.findings), "none for the React scaffolds; vanilla-ts's own src/counter.ts finding (#1080)")
			Expect(report.ProjectChanges).To(BeEmpty(), "the policy declares no layers, so no project rule has a finding")
			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		}, scaffoldEntries())
})
