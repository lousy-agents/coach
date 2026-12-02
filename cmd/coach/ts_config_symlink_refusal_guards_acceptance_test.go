package main

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// Each row here flips one clause of the symlink refusal on its own (AGENTS.md guard-clause rule), or pins a shape a review
// found: which configs are named, which reports the refusal explains, and when a refused probe is no refusal at all.
var _ = Describe("coach codesignal names a symlinked tsconfig exactly where it refused one (#1193)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	It("B3: names every base of an extends array that it refused, not only the first", func() {
		report, exitCode := scanSymlinkShape(symlinkShape{
			files: map[string]string{
				"pkg/tsconfig.json":    `{"extends":["./l1/tsconfig.json","./l2/tsconfig2.json"]}`,
				"real1/tsconfig.json":  `{"include":["../pkg/src"]}`,
				"real2/tsconfig2.json": `{"compilerOptions":{"strict":true}}`,
			},
			symlinks: map[string]string{"pkg/l1": "../real1", "pkg/l2": "../real2"},
			labelled: []string{"pkg/src/a.ts"},
		}, nil)

		Expect(exitCode).To(Equal(3))
		found := projectDiagnosticsByCode(report)
		Expect(found[tsConfigSymlinkNotFollowedCode]).To(Equal([]string{
			"pkg/tsconfig.json: " + symlinkRefusalMessage("pkg/tsconfig.json", "./l1/tsconfig.json", "pkg/l1"),
			"pkg/tsconfig.json: " + symlinkRefusalMessage("pkg/tsconfig.json", "./l2/tsconfig2.json", "pkg/l2"),
		}))
		Expect(found).NotTo(HaveKey("ts_config_diagnostic"), "neither base's unread text is reported as a config error")
	})

	It("names a root tsconfig.json that is itself a symbolic link, and leaves the analysis of the root's sources incomplete", func() {
		report, exitCode := scanSymlinkShape(symlinkShape{
			files:    map[string]string{"real/tsconfig.json": `{"include":["../src"]}`},
			symlinks: map[string]string{"tsconfig.json": "real/tsconfig.json"},
			labelled: []string{"src/a.ts"},
		}, nil)

		Expect(projectDiagnosticsByCode(report)[tsConfigSymlinkNotFollowedCode]).To(Equal([]string{
			"tsconfig.json: tsconfig.json is a symbolic link Coach does not follow; this configuration was not read",
		}))
		Expect(report.ProjectCoverage.Complete).To(BeFalse())
		Expect(exitCode).To(Equal(3))
	})

	It("names no package.json that is a symbolic link when no extends reaches it, since a package.json is not a tsconfig", func() {
		report, _ := scanSymlinkShape(symlinkShape{
			files:    map[string]string{"pkg/tsconfig.json": `{"include":["src"]}`, "real/package.json": `{"name":"real"}`},
			symlinks: map[string]string{"pkg/package.json": "../real/package.json"},
			labelled: []string{"pkg/src/a.ts"},
		}, nil)

		Expect(projectDiagnosticsByCode(report)).NotTo(HaveKey(tsConfigSymlinkNotFollowedCode))
	})

	It("names no package.json whose extends key runs through a link, since only a tsconfig's extends is a config's", func() {
		report, _ := scanSymlinkShape(symlinkShape{
			files: map[string]string{
				"pkg/tsconfig.json":  `{"include":["src"]}`,
				"pkg/package.json":   `{"name":"pkg","extends":"./linkdir/tsconfig.json"}`,
				"real/tsconfig.json": `{"compilerOptions":{"strict":true}}`,
			},
			symlinks: map[string]string{"pkg/linkdir": "../real"},
			labelled: []string{"pkg/src/a.ts"},
		}, nil)

		Expect(projectDiagnosticsByCode(report)).NotTo(HaveKey(tsConfigSymlinkNotFollowedCode))
	})

	It("keeps a genuine self-extending cycle on another config, which only that config's refusal could explain", func() {
		report, _ := scanSymlinkShape(symlinkShapeExplicitLinkedDirectory, map[string]string{
			"self/tsconfig.json": `{"extends":"./tsconfig.json"}`,
			"self/src/c.ts":      "export const c = 1;\n",
		})

		Expect(projectDiagnosticsByCode(report)["ts_extends_cycle"]).To(ContainElement(HavePrefix("self/tsconfig.json: ")))
	})

	It("lists the link's cause among the other diagnostics in code order, ahead of a cycle the analyzer reported first", func() {
		report, _ := scanSymlinkShape(symlinkShapeExplicitLinkedDirectory, map[string]string{
			"self/tsconfig.json": `{"extends":"./tsconfig.json"}`,
			"self/src/c.ts":      "export const c = 1;\n",
		})

		var codes []string
		for _, diagnostic := range report.ProjectCoverage.Diagnostics {
			if diagnostic.Code == tsConfigSymlinkNotFollowedCode || diagnostic.Code == "ts_extends_cycle" {
				codes = append(codes, diagnostic.Code)
			}
		}
		Expect(codes).To(Equal([]string{tsConfigSymlinkNotFollowedCode, "ts_extends_cycle"}))
	})

	It("Key B B1: names nothing for an extends whose first candidate is a link when it reads the next one", func() {
		report, exitCode := scanSymlinkShape(symlinkShape{
			files: map[string]string{
				"pkg/tsconfig.json":    `{"extends":"./base"}`,
				"pkg/base.json":        `{"include":["src"]}`,
				"shared/tsconfig.json": `{}`,
			},
			symlinks: map[string]string{"pkg/base": "../shared"},
			labelled: []string{"pkg/src/a.ts"},
		}, nil)

		Expect(projectDiagnosticsByCode(report)).NotTo(HaveKey(tsConfigSymlinkNotFollowedCode))
		Expect(report.ProjectCoverage.Complete).To(BeTrue(), "%+v", report.ProjectCoverage.Diagnostics)
		Expect(exitCode).To(Equal(0))
	})

	It("Key B B3: names a refusal one hop down, in a base that is not named tsconfig", func() {
		report, exitCode := scanSymlinkShape(symlinkShape{
			files: map[string]string{
				"pkg/tsconfig.json":  `{"extends":"./base.json","include":["src"]}`,
				"pkg/base.json":      `{"extends":"./linkdir/tsconfig.json"}`,
				"real/tsconfig.json": `{"compilerOptions":{"strict":true}}`,
			},
			symlinks: map[string]string{"pkg/linkdir": "../real"},
			labelled: []string{"pkg/src/a.ts"},
		}, nil)

		found := projectDiagnosticsByCode(report)
		Expect(found[tsConfigSymlinkNotFollowedCode]).To(Equal([]string{
			"pkg/base.json: " + symlinkRefusalMessage("pkg/base.json", "./linkdir/tsconfig.json", "pkg/linkdir"),
		}))
		Expect(found).NotTo(HaveKey("ts_config_diagnostic"))
		Expect(exitCode).To(Equal(3))
	})

	It("Key B P4: keeps a genuine cycle on the same config as a refusal", func() {
		report, _ := scanSymlinkShape(symlinkShape{
			files: map[string]string{
				"pkg/tsconfig.json":  `{"extends":["./linkdir/tsconfig.json","./other.json"],"include":["src"]}`,
				"pkg/other.json":     `{"extends":"./tsconfig.json"}`,
				"real/tsconfig.json": `{}`,
			},
			symlinks: map[string]string{"pkg/linkdir": "../real"},
			labelled: []string{"pkg/src/a.ts"},
		}, nil)

		found := projectDiagnosticsByCode(report)
		Expect(found[tsConfigSymlinkNotFollowedCode]).To(HaveLen(1))
		Expect(found["ts_extends_cycle"]).To(ContainElement(HavePrefix("pkg/tsconfig.json: ")), "%v", found)
	})

	It("Key B P15: leaves the analysis incomplete for a refused base though the config lists its own include and every file is analysed", func() {
		report, exitCode := scanSymlinkShape(symlinkShape{
			files: map[string]string{
				"pkg/tsconfig.json":  `{"extends":"./linkdir/tsconfig.json","include":["src"]}`,
				"real/tsconfig.json": `{"compilerOptions":{"strict":true}}`,
			},
			symlinks: map[string]string{"pkg/linkdir": "../real"},
			labelled: []string{"pkg/src/a.ts"},
		}, nil)

		Expect(report.ProjectCoverage.Counts["files_analyzed"]).To(Equal(1))
		Expect(report.ProjectCoverage.Complete).To(BeFalse())
		Expect(exitCode).To(Equal(3))
	})

	It("Key B O3: reads a base under a directory --worktree put where a committed link was", func() {
		repo := newTempGitRepo()
		commitSymlinkShape(repo, symlinkShapeExplicitLinkedDirectory, map[string]string{
			"package.json": tsRealCompilerPackageJSON(realTypescriptVersion()),
			"policy.json":  symlinkPolicyJSON,
		})
		installRealTypescriptCompiler(repo, true)
		Expect(os.Remove(filepath.Join(repo, "pkg/linkdir"))).To(Succeed())
		Expect(os.MkdirAll(filepath.Join(repo, "pkg/linkdir"), 0o755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(repo, "pkg/linkdir/tsconfig.json"), []byte(`{"include":["../src"]}`), 0o644)).To(Succeed())
		stdout, stderr, _ := runCoachBinary(commandPath, repo, nil, "codesignal", "--baseline", "--worktree", "--format=json", "--no-interactive",
			"--project-config", "policy.json", "--project-language", "typescript", "--fail-on-incomplete-coverage")
		Expect(stdout).NotTo(BeEmpty(), "stderr: %s", stderr)

		Expect(projectDiagnosticsByCode(decodeCoachReport(stdout))).NotTo(HaveKey(tsConfigSymlinkNotFollowedCode))
	})
})
