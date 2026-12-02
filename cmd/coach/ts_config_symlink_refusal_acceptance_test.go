package main

import (
	"fmt"
	"maps"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

const tsConfigSymlinkNotFollowedCode = "ts_config_symlink_not_followed"

// symlinkRefusalMessage names the link the extends ran into: the first element of the path that is a symbolic link, which
// for an extends through a linked directory is the directory, not the file under it.
func symlinkRefusalMessage(config, specifier, link string) string {
	return config + ` reaches "` + specifier + `" through the symbolic link ` + link + ", which Coach does not follow; this configuration was not read"
}

type symlinkShape struct {
	files    map[string]string
	symlinks map[string]string
	labelled []string
}

func commitSymlinkShape(repo string, shape symlinkShape, extra map[string]string) {
	GinkgoHelper()
	all := maps.Clone(shape.files)
	maps.Copy(all, extra)
	for index, path := range shape.labelled {
		all[path] = fmt.Sprintf(sourceScopeFileBody, index+1)
	}
	for path := range shape.symlinks {
		if _, exists := all[path]; !exists {
			all[path] = "placeholder, replaced by a symlink\n"
		}
	}
	commitFiles(repo, all)
	for path, target := range shape.symlinks {
		typechangeFileToSymlink(repo, path, target)
	}
}

func symlinkFieldShape(field string, symlinks map[string]string) symlinkShape {
	return symlinkShape{
		files: map[string]string{
			"pkg/tsconfig.json":       `{"extends":"."}`,
			"pkg/tsconfig.base.json":  `{"include":["src"]}`,
			"pkg/package.json":        `{"tsconfig":"` + field + `"}`,
			"real/package.json":       `{"tsconfig":"./tsconfig.base.json"}`,
			"real/tsconfig.base.json": `{"include":["src"]}`,
		},
		symlinks: symlinks,
		labelled: []string{"pkg/src/a.ts", "pkg/other/b.ts"},
	}
}

var (
	symlinkShapeParentFallback = symlinkShape{
		files:    map[string]string{"pkg/app/tsconfig.json": `{"extends":".."}`, "pkg/tsconfig.json": "{}", "real/tsconfig.json": `{"include":["../pkg/app/src"]}`},
		symlinks: map[string]string{"pkg/tsconfig.json": "../real/tsconfig.json"},
		labelled: []string{"pkg/app/src/a.ts", "pkg/app/other/b.ts"},
	}
	symlinkShapeExplicitLinkedDirectory = symlinkShape{
		files:    map[string]string{"pkg/tsconfig.json": `{"extends":"./linkdir/tsconfig.json"}`, "real/tsconfig.json": `{"include":["../pkg/src"]}`},
		symlinks: map[string]string{"pkg/linkdir": "../real"},
		labelled: []string{"pkg/src/a.ts", "pkg/other/b.ts"},
	}
	symlinkShapeExplicitParent = symlinkShape{
		files:    map[string]string{"pkg/app/tsconfig.json": `{"extends":"../tsconfig.json"}`, "pkg/tsconfig.json": "{}", "real/tsconfig.json": `{"include":["../pkg/app/src"]}`},
		symlinks: map[string]string{"pkg/tsconfig.json": "../real/tsconfig.json"},
		labelled: []string{"pkg/app/src/a.ts", "pkg/app/other/b.ts"},
	}
)

const symlinkPolicyJSON = `{"schema_version":"1","language":"typescript","roots":["."]}`

func projectDiagnosticsByCode(report *codesignal.Report) map[string][]string {
	found := map[string][]string{}
	for _, diagnostic := range report.ProjectCoverage.Diagnostics {
		found[diagnostic.Code] = append(found[diagnostic.Code], diagnostic.Path+": "+diagnostic.Message)
	}
	return found
}

// A config whose resolution goes through a committed symlink is not read, by the project analysis or by source scope.
// Under a policy the report names that once, as the cause, and says nothing that is only a consequence of it (#1193).
var _ = Describe("coach codesignal names a tsconfig it did not read because it is reached through a symbolic link (#1193)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	scanWithPolicy := func(shape symlinkShape, extra map[string]string, mode ...string) (*codesignal.Report, int) {
		GinkgoHelper()
		repo := newTempGitRepo()
		commitSymlinkShape(repo, shape, maps.Clone(map[string]string{
			"package.json": tsRealCompilerPackageJSON(realTypescriptVersion()),
			"policy.json":  symlinkPolicyJSON,
		}))
		if extra != nil {
			commitFiles(repo, extra)
		}
		installRealTypescriptCompiler(repo, true)
		args := append([]string{"codesignal", "--baseline"}, mode...)
		args = append(args, "--format=json", "--no-interactive", "--project-config", "policy.json", "--project-language", "typescript", "--fail-on-incomplete-coverage")
		stdout, stderr, exitCode := runCoachBinary(commandPath, repo, nil, args...)
		Expect(stdout).NotTo(BeEmpty(), "stderr: %s", stderr)
		return decodeCoachReport(stdout), exitCode
	}

	DescribeTable("gives exactly one named cause and none of its consequences, and exits 3",
		func(shape symlinkShape, config, specifier, reached string) {
			report, exitCode := scanWithPolicy(shape, nil)

			Expect(exitCode).To(Equal(3))
			Expect(report.ProjectCoverage.Complete).To(BeFalse())
			found := projectDiagnosticsByCode(report)
			Expect(found[tsConfigSymlinkNotFollowedCode]).To(Equal([]string{config + ": " + symlinkRefusalMessage(config, specifier, reached)}))
			Expect(found).NotTo(HaveKey("ts_extends_cycle"), "the config extends no cycle")
			Expect(found).NotTo(HaveKey("ts_config_diagnostic"), "the link text is not a config to parse or read")
		},
		Entry("F1: a package.json that is a symlink, read for extends \".\"",
			symlinkFieldShape("./tsconfig.base.json", map[string]string{"pkg/package.json": "../real/package.json"}),
			"pkg/tsconfig.json", ".", "pkg/package.json"),
		Entry("F2: a package.json tsconfig field whose target is a symlink",
			symlinkFieldShape("./tsconfig.base.json", map[string]string{"pkg/tsconfig.base.json": "../real/tsconfig.base.json"}),
			"pkg/tsconfig.json", ".", "pkg/tsconfig.base.json"),
		Entry("F3: a package.json tsconfig field through a symlinked directory",
			symlinkFieldShape("./linkdir/tsconfig.base.json", map[string]string{"pkg/linkdir": "../real"}),
			"pkg/tsconfig.json", ".", "pkg/linkdir"),
		Entry("F4: extends \"..\" whose tsconfig.json is a symlink", symlinkShapeParentFallback, "pkg/app/tsconfig.json", "..", "pkg/tsconfig.json"),
		Entry("D1: an explicit extends through a symlinked directory", symlinkShapeExplicitLinkedDirectory, "pkg/tsconfig.json", "./linkdir/tsconfig.json", "pkg/linkdir"),
		Entry("D2b: an explicit extends of a parent tsconfig.json that is a symlink", symlinkShapeExplicitParent, "pkg/app/tsconfig.json", "../tsconfig.json", "pkg/tsconfig.json"),
	)

	It("names the link the same way when the scan reads the working tree", func() {
		report, exitCode := scanWithPolicy(symlinkShapeExplicitLinkedDirectory, nil, "--worktree")

		Expect(exitCode).To(Equal(3))
		found := projectDiagnosticsByCode(report)
		Expect(found[tsConfigSymlinkNotFollowedCode]).To(Equal([]string{"pkg/tsconfig.json: " + symlinkRefusalMessage("pkg/tsconfig.json", "./linkdir/tsconfig.json", "pkg/linkdir")}))
		Expect(found).NotTo(HaveKey("ts_config_diagnostic"))
	})

	It("names a tsconfig that is itself a symbolic link, which no other config reaches, once", func() {
		report, exitCode := scanWithPolicy(symlinkShape{
			files:    map[string]string{"real/tsconfig.json": `{"include":["../pkg/src"]}`},
			symlinks: map[string]string{"pkg/tsconfig.json": "../real/tsconfig.json"},
			labelled: []string{"pkg/src/a.ts"},
		}, nil)

		Expect(exitCode).To(Equal(3))
		found := projectDiagnosticsByCode(report)
		Expect(found[tsConfigSymlinkNotFollowedCode]).To(Equal([]string{"pkg/tsconfig.json: pkg/tsconfig.json is a symbolic link Coach does not follow; this configuration was not read"}))
		Expect(found).NotTo(HaveKey("ts_config_diagnostic"))
	})

	It("names a symbolic link to a tsconfig in a directory that holds no source file, and leaves the coverage complete", func() {
		report, exitCode := scanWithPolicy(symlinkShape{
			files:    map[string]string{"tsconfig.json": `{"include":["src"]}`, "shared/base.json": `{"compilerOptions":{"strict":true}}`},
			symlinks: map[string]string{"empty/tsconfig.json": "../shared/base.json"},
			labelled: []string{"src/a.ts"},
		}, nil)

		Expect(exitCode).To(Equal(0))
		Expect(report.ProjectCoverage.Complete).To(BeTrue(), "the unread config governs no file under the roots: %+v", report.ProjectCoverage)
		Expect(projectDiagnosticsByCode(report)[tsConfigSymlinkNotFollowedCode]).To(Equal([]string{
			"empty/tsconfig.json: empty/tsconfig.json is a symbolic link Coach does not follow; this configuration was not read",
		}))
	})

	It("reports both the link and a syntax error of the config's own", func() {
		report, exitCode := scanWithPolicy(symlinkShape{
			files:    map[string]string{"pkg/tsconfig.json": `{"extends":"./linkdir/tsconfig.json",, "include":["src"]}`, "real/tsconfig.json": `{"include":["../pkg/src"]}`},
			symlinks: map[string]string{"pkg/linkdir": "../real"},
			labelled: []string{"pkg/src/a.ts"},
		}, nil)

		Expect(exitCode).To(Equal(3))
		found := projectDiagnosticsByCode(report)
		Expect(found[tsConfigSymlinkNotFollowedCode]).To(Equal([]string{"pkg/tsconfig.json: " + symlinkRefusalMessage("pkg/tsconfig.json", "./linkdir/tsconfig.json", "pkg/linkdir")}))
		Expect(found["ts_config_diagnostic"]).NotTo(BeEmpty(), "the config's own syntax error is genuine: %v", found)
		for _, message := range found["ts_config_diagnostic"] {
			Expect(message).NotTo(ContainSubstring("pkg/linkdir/tsconfig.json"), "nothing about the unread base")
		}
	})

	It("reads a symbolic link to a TypeScript source as it does today: analysed, complete, and nothing named", func() {
		report, exitCode := scanWithPolicy(symlinkShape{
			files:    map[string]string{"tsconfig.json": `{"include":["src"]}`, "src/real.ts": "export const real = 1;\n"},
			symlinks: map[string]string{"src/linked.ts": "real.ts"},
		}, nil)

		Expect(exitCode).To(Equal(0))
		Expect(report.ProjectCoverage.Complete).To(BeTrue(), "%+v", report.ProjectCoverage)
		Expect(report.ProjectCoverage.Counts["files_analyzed"]).To(Equal(2))
		Expect(projectDiagnosticsByCode(report)).NotTo(HaveKey(tsConfigSymlinkNotFollowedCode))
	})

	It("B3: names every base of an extends array that it refused, not only the first", func() {
		report, exitCode := scanWithPolicy(symlinkShape{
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
		report, exitCode := scanWithPolicy(symlinkShape{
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
		report, _ := scanWithPolicy(symlinkShape{
			files:    map[string]string{"pkg/tsconfig.json": `{"include":["src"]}`, "real/package.json": `{"name":"real"}`},
			symlinks: map[string]string{"pkg/package.json": "../real/package.json"},
			labelled: []string{"pkg/src/a.ts"},
		}, nil)

		Expect(projectDiagnosticsByCode(report)).NotTo(HaveKey(tsConfigSymlinkNotFollowedCode))
	})

	It("names no package.json whose extends key runs through a link, since only a tsconfig's extends is a config's", func() {
		report, _ := scanWithPolicy(symlinkShape{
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
		report, _ := scanWithPolicy(symlinkShapeExplicitLinkedDirectory, map[string]string{
			"self/tsconfig.json": `{"extends":"./tsconfig.json"}`,
			"self/src/c.ts":      "export const c = 1;\n",
		})

		Expect(projectDiagnosticsByCode(report)["ts_extends_cycle"]).To(ContainElement(HavePrefix("self/tsconfig.json: ")))
	})

	It("lists the link's cause among the other diagnostics in code order, ahead of a cycle the analyzer reported first", func() {
		report, _ := scanWithPolicy(symlinkShapeExplicitLinkedDirectory, map[string]string{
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

	It("still reports a genuine extends cycle and a genuine parse error on other configs in the same repository", func() {
		report, _ := scanWithPolicy(symlinkShapeExplicitLinkedDirectory, map[string]string{
			"cyc/tsconfig.json":    `{"extends":"./other.json"}`,
			"cyc/other.json":       `{"extends":"./tsconfig.json"}`,
			"cyc/src/c.ts":         "export const c = 1;\n",
			"broken/tsconfig.json": `{"compilerOptions": {`,
			"broken/src/d.ts":      "export const d = 1;\n",
		})

		found := projectDiagnosticsByCode(report)
		Expect(found[tsConfigSymlinkNotFollowedCode]).To(HaveLen(1))
		Expect(found["ts_extends_cycle"]).To(ContainElement(HavePrefix("cyc/")), "%v", found)
		Expect(found["ts_config_diagnostic"]).To(ContainElement(HavePrefix("broken/tsconfig.json: ")), "%v", found)
	})
})

// Without a policy there is no project analysis to report on, so no diagnostic is raised: the only trace of a refused
// link is how source scope labels the files, pinned here as a known difference from tsc, which follows the link.
var _ = Describe("coach codesignal without a policy labels files as if a symlinked tsconfig were not there (#1193)", func() {
	DescribeTable("raises nothing and labels the files the unread config would have left out as production",
		func(shape symlinkShape) {
			repo := newTempGitRepo()
			commitSymlinkShape(repo, shape, nil)
			report, _ := runCoachCodesignalBaseline(repo)

			labels := map[string]string{}
			for _, signal := range report.Signals {
				labels[signal.Path] = signal.SourceScope
			}
			want := map[string]string{}
			for _, path := range shape.labelled {
				want[path] = "production"
			}
			Expect(labels).To(Equal(want))
			for _, diagnostic := range report.Diagnostics {
				Expect(diagnostic.Kind).NotTo(Equal(tsConfigSymlinkNotFollowedCode))
			}
		},
		Entry("D1: an explicit extends through a symlinked directory", symlinkShapeExplicitLinkedDirectory),
		Entry("D2b: an explicit extends of a parent tsconfig.json that is a symlink", symlinkShapeExplicitParent),
		Entry("F2: a package.json tsconfig field whose target is a symlink",
			symlinkFieldShape("./tsconfig.base.json", map[string]string{"pkg/tsconfig.base.json": "../real/tsconfig.base.json"})),
	)
})
