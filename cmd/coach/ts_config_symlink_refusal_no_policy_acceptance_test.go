package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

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
		Entry("a refusal one hop down, in a base the tsconfig extends", symlinkShape{
			files: map[string]string{
				"pkg/tsconfig.json":  `{"extends":"./base.json","include":["src"]}`,
				"pkg/base.json":      `{"extends":"./linkdir/tsconfig.json"}`,
				"real/tsconfig.json": `{"files":[]}`,
			},
			symlinks: map[string]string{"pkg/linkdir": "../real"},
			labelled: []string{"pkg/src/a.ts"},
		}, map[string]string{"pkg/src/a.ts": "unknown"}),
		Entry("a base that does not exist, which is no link, so the config's own include still selects", symlinkShape{
			files:    map[string]string{"pkg/tsconfig.json": `{"extends":"./missing.json","include":["src"]}`},
			labelled: []string{"pkg/src/a.ts"},
		}, map[string]string{"pkg/src/a.ts": "production"}),
		Entry("a tsconfig.json that is itself a symbolic link", symlinkShape{
			files:    map[string]string{"real/tsconfig.json": `{"include":["../pkg/src"]}`, "real/README.txt": "real\n"},
			symlinks: map[string]string{"pkg/tsconfig.json": "../real/tsconfig.json"},
			labelled: []string{"pkg/src/a.ts", "pkg/other/b.ts"},
		}, map[string]string{"pkg/src/a.ts": "production", "pkg/other/b.ts": "unknown"}),
	)
})

var _ = Describe("coach codesignal without a policy keeps a test file under a symlinked tsconfig test_only (#1193)", func() {
	It("labels the test file test_only under --scope all, as its path marks it, whatever config governs it", func() {
		repo := newTempGitRepo()
		commitSymlinkShape(repo, symlinkShape{
			files:    map[string]string{"pkg/tsconfig.json": `{"extends":"./linkdir/tsconfig.json"}`, "real/tsconfig.json": `{"compilerOptions":{"strict":true}}`},
			symlinks: map[string]string{"pkg/linkdir": "../real"},
			labelled: []string{"pkg/src/a.ts", "pkg/src/a.test.ts"},
		}, nil)
		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--format=json", "--no-interactive", "--scope", "all")
		Expect(stdout).NotTo(BeEmpty(), "stderr: %s", stderr)

		labels := map[string]string{}
		for _, signal := range decodeCoachReport(stdout).Signals {
			labels[signal.Path] = signal.SourceScope
		}
		Expect(labels).To(HaveKeyWithValue("pkg/src/a.test.ts", "test_only"))
		Expect(labels).To(HaveKeyWithValue("pkg/src/a.ts", "unknown"))
		Expect(exitCode).To(Equal(0))
	})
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
		Entry("a refusal one hop down, in a base the tsconfig extends, is refused by both", symlinkShape{
			files: map[string]string{
				"pkg/tsconfig.json":  `{"extends":"./base.json","include":["src"]}`,
				"pkg/base.json":      `{"extends":"./linkdir/tsconfig.json"}`,
				"real/tsconfig.json": `{"files":[]}`,
			},
			symlinks: map[string]string{"pkg/linkdir": "../real"},
			labelled: []string{"pkg/src/a.ts"},
		}, "pkg/src/a.ts", true),
		Entry("extends \".\" through a linked package.json is refused by both",
			symlinkFieldShape("./tsconfig.base.json", map[string]string{"pkg/package.json": "../real/package.json"}), "pkg/other/b.ts", true),
	)
})
