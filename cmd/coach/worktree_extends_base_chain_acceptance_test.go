package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	wtMidPath     = "configs/mid.json"
	wtMidConfig   = `{"extends":"./base.json"}` + "\n"
	wtUnusedPath  = "configs/unused.json"
	wtUnusedStart = `{"compilerOptions":{"strict":false}}` + "\n"
	wtUnusedEdit  = `{"compilerOptions":{"strict":true}}` + "\n"
)

var _ = Describe("coach codesignal --worktree overlays exactly the extends bases the sidecar is sent (#1095)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	When("the uncommitted base is two extends away from the tsconfig.json", func() {
		It("reads the edit and lists the base as configuration it read", func() {
			repo := wtFillRepo(newTempGitRepo(), map[string]string{
				"tsconfig.json":     `{"extends":"./configs/mid.json"}` + "\n",
				wtMidPath:           wtMidConfig,
				wtBasePath:          wtBaseWithoutAlias,
				"pkg/handlers/h.ts": wtHandlersAliasedDB,
			})
			overwriteOnDisk(repo, wtBasePath, wtBaseWithAlias)

			stdout := wtScanWorktree(repo)

			files, _ := worktreeConfigFiles(stdout)
			Expect(files).To(ContainElement(wtBasePath), "stdout: %.600s", stdout)
			Expect(layerViolationCount(decodeCoachReport(stdout))).To(Equal(1), "the alias the edited base adds is read: %.600s", stdout)
		})
	})

	When("an uncommitted edit makes a committed base extend a base that is untracked", func() {
		It("reads both, because the second base is only reached through the first one's edit", func() {
			repo := wtFillRepo(newTempGitRepo(), map[string]string{
				"tsconfig.json":     `{"extends":"./configs/mid.json"}` + "\n",
				wtMidPath:           `{"compilerOptions":{"module":"commonjs","moduleResolution":"node10"},"include":["../pkg"]}` + "\n",
				"pkg/handlers/h.ts": wtHandlersAliasedDB,
			})
			overwriteOnDisk(repo, wtMidPath, wtMidConfig)
			wtWriteUntracked(repo, wtBasePath, wtBaseWithAlias)

			stdout := wtScanWorktree(repo)

			files, _ := worktreeConfigFiles(stdout)
			Expect(files).To(ContainElements(wtMidPath, wtBasePath), "stdout: %.600s", stdout)
			Expect(layerViolationCount(decodeCoachReport(stdout))).To(Equal(1), "stdout: %.600s", stdout)
		})
	})

	When("the uncommitted base is a JSON file nothing extends", func() {
		It("does not list it as configuration the scan read", func() {
			repo := wtFillRepo(newTempGitRepo(), map[string]string{
				"tsconfig.json":     wtExtendingConfig,
				wtBasePath:          wtBaseWithoutAlias,
				wtUnusedPath:        wtUnusedStart,
				"pkg/handlers/h.ts": wtHandlersPlaceholder,
			})
			overwriteOnDisk(repo, wtUnusedPath, wtUnusedEdit)

			files, _ := worktreeConfigFiles(wtScanWorktree(repo))

			Expect(files).NotTo(ContainElement(wtUnusedPath))
		})
	})

	When("the uncommitted base adds the alias and sits under node_modules", func() {
		It("is not overlaid, because the sidecar is sent nothing from node_modules", func() {
			repo := wtFillRepo(newTempGitRepo(), map[string]string{
				"tsconfig.json":     `{"extends":"./node_modules/shared/base.json"}` + "\n",
				"pkg/handlers/h.ts": wtHandlersPlaceholder,
			})
			wtWriteUntracked(repo, "node_modules/shared/base.json", wtBaseWithAlias)

			files, _ := worktreeConfigFiles(wtScanWorktree(repo))

			Expect(files).NotTo(ContainElement("node_modules/shared/base.json"))
		})
	})
})
