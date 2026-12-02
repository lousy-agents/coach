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

func scanSymlinkShape(shape symlinkShape, extra map[string]string, mode ...string) (*codesignal.Report, int) {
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

// A config whose resolution goes through a committed symlink is not read, by the project analysis or by source scope.
// Under a policy the report names that once, as the cause, and says nothing that is only a consequence of it (#1193).
var _ = Describe("coach codesignal names a tsconfig it did not read because it is reached through a symbolic link (#1193)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	DescribeTable("gives exactly one named cause and none of its consequences, and exits 3",
		func(shape symlinkShape, config, specifier, reached string) {
			report, exitCode := scanSymlinkShape(shape, nil)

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
		report, exitCode := scanSymlinkShape(symlinkShapeExplicitLinkedDirectory, nil, "--worktree")

		Expect(exitCode).To(Equal(3))
		found := projectDiagnosticsByCode(report)
		Expect(found[tsConfigSymlinkNotFollowedCode]).To(Equal([]string{"pkg/tsconfig.json: " + symlinkRefusalMessage("pkg/tsconfig.json", "./linkdir/tsconfig.json", "pkg/linkdir")}))
		Expect(found).NotTo(HaveKey("ts_config_diagnostic"))
	})

	It("names a tsconfig that is itself a symbolic link, which no other config reaches, once", func() {
		report, exitCode := scanSymlinkShape(symlinkShape{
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
		report, exitCode := scanSymlinkShape(symlinkShape{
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
		report, exitCode := scanSymlinkShape(symlinkShape{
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
		report, exitCode := scanSymlinkShape(symlinkShape{
			files:    map[string]string{"tsconfig.json": `{"include":["src"]}`, "src/real.ts": "export const real = 1;\n"},
			symlinks: map[string]string{"src/linked.ts": "real.ts"},
		}, nil)

		Expect(exitCode).To(Equal(0))
		Expect(report.ProjectCoverage.Complete).To(BeTrue(), "%+v", report.ProjectCoverage)
		Expect(report.ProjectCoverage.Counts["files_analyzed"]).To(Equal(2))
		Expect(projectDiagnosticsByCode(report)).NotTo(HaveKey(tsConfigSymlinkNotFollowedCode))
	})

	It("still reports a genuine extends cycle and a genuine parse error on other configs in the same repository", func() {
		report, _ := scanSymlinkShape(symlinkShapeExplicitLinkedDirectory, map[string]string{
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
// Without a policy there is no project analysis to report on, so no diagnostic is raised (#1193's ruling: the refusal is
// named only in project mode). Source scope refuses the same configs the analysis does, and a file only a refused config
// would have selected reads unknown, as a file under a config that could not be read does (#1189); a file another config
// selects stays production, and a test file stays test_only.
var _ = Describe("coach codesignal without a policy labels files under a symlinked tsconfig unknown (#1193)", func() {
	DescribeTable("raises nothing, analyses every file, labels the refused config's files unknown and exits 0",
		func(shape symlinkShape, want map[string]string) {
			repo := newTempGitRepo()
			commitSymlinkShape(repo, shape, nil)
			stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--format=json", "--no-interactive")
			Expect(stdout).NotTo(BeEmpty(), "stderr: %s", stderr)
			report := decodeCoachReport(stdout)

			labels := map[string]string{}
			for _, signal := range report.Signals {
				labels[signal.Path] = signal.SourceScope
			}
			Expect(labels).To(Equal(want), "each file is analysed and its finding shown")
			for _, diagnostic := range report.Diagnostics {
				Expect(diagnostic.Kind).NotTo(Equal(tsConfigSymlinkNotFollowedCode))
			}
			Expect(exitCode).To(Equal(0))
		},
		Entry("D1: an explicit extends through a symlinked directory", symlinkShapeExplicitLinkedDirectory,
			map[string]string{"pkg/src/a.ts": "production", "pkg/other/b.ts": "unknown"}),
		Entry("D2b: an explicit extends of a parent tsconfig.json that is a symlink", symlinkShapeExplicitParent,
			map[string]string{"pkg/app/src/a.ts": "production", "pkg/app/other/b.ts": "unknown"}),
		Entry("F2: a package.json tsconfig field whose target is a symlink",
			symlinkFieldShape("./tsconfig.base.json", map[string]string{"pkg/tsconfig.base.json": "../real/tsconfig.base.json"}),
			map[string]string{"pkg/src/a.ts": "unknown", "pkg/other/b.ts": "unknown"}),
		Entry("a tsconfig.json that is itself a symbolic link", symlinkShape{
			files:    map[string]string{"real/tsconfig.json": `{"include":["../pkg/src"]}`, "real/README.txt": "real\n"},
			symlinks: map[string]string{"pkg/tsconfig.json": "../real/tsconfig.json"},
			labelled: []string{"pkg/src/a.ts", "pkg/other/b.ts"},
		}, map[string]string{"pkg/src/a.ts": "production", "pkg/other/b.ts": "unknown"}),
		Entry("a test file under the refused config, which its path marks test_only", symlinkShape{
			files:    map[string]string{"pkg/tsconfig.json": `{"extends":"./linkdir/tsconfig.json"}`, "real/tsconfig.json": `{"compilerOptions":{"strict":true}}`},
			symlinks: map[string]string{"pkg/linkdir": "../real"},
			labelled: []string{"pkg/src/a.ts", "pkg/src/a.test.ts"},
		}, map[string]string{"pkg/src/a.ts": "unknown", "pkg/src/a.test.ts": "test_only"}),
	)
})

// Source scope and the project analysis refuse the same configs: a config the policy run names is one whose files the
// no-policy run cannot label production, and a config it does not name is one whose files it can.
var _ = Describe("source scope and the project analysis refuse the same symlinked configs (#1193)", Label("ts-project-backend"), func() {
	BeforeEach(func() {
		skipWithoutRealTypeScriptCompiler()
	})

	DescribeTable("the policy run names the config exactly when the no-policy run labels its file unknown",
		func(shape symlinkShape, file string, refused bool) {
			withPolicy, _ := scanSymlinkShape(shape, nil)
			repo := newTempGitRepo()
			commitSymlinkShape(repo, shape, nil)
			stdout, stderr, _ := runCoachCodesignalBaselineRaw(repo, "--format=json", "--no-interactive")
			Expect(stdout).NotTo(BeEmpty(), "stderr: %s", stderr)
			label := ""
			for _, signal := range decodeCoachReport(stdout).Signals {
				if signal.Path == file {
					label = signal.SourceScope
				}
			}

			Expect(projectDiagnosticsByCode(withPolicy)[tsConfigSymlinkNotFollowedCode] != nil).To(Equal(refused))
			Expect(label == "unknown").To(Equal(refused), "label %q", label)
		},
		Entry("an extends through a linked directory is refused by both", symlinkShape{
			files:    map[string]string{"pkg/tsconfig.json": `{"extends":"./linkdir/tsconfig.json"}`, "real/tsconfig.json": `{"compilerOptions":{"strict":true}}`},
			symlinks: map[string]string{"pkg/linkdir": "../real"},
			labelled: []string{"pkg/src/a.ts"},
		}, "pkg/src/a.ts", true),
		Entry("a linked candidate before a base that is read is refused by neither", symlinkShape{
			files:    map[string]string{"pkg/tsconfig.json": `{"extends":"./base"}`, "pkg/base.json": `{"include":["src"]}`, "shared/notes.txt": "x\n"},
			symlinks: map[string]string{"pkg/base": "../shared"},
			labelled: []string{"pkg/src/a.ts"},
		}, "pkg/src/a.ts", false),
		Entry("extends \".\" through a linked package.json is refused by both",
			symlinkFieldShape("./tsconfig.base.json", map[string]string{"pkg/package.json": "../real/package.json"}), "pkg/other/b.ts", true),
	)
})
