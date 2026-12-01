package main

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/internal/tstestutil"
)

// A standard Vite and React repository is supported, and the proof is the project that create-vite itself generates (#628,
// the owner's ruling: "Standard vite and react repos need to be supported and we need to have fixtures that we use to
// prove that we support them"). cmd/coach/testdata/scaffolds holds each scaffold as generated, minus node_modules, with a
// manifest of how it was made. regenerate.mjs check proves the committed bytes are what the generator emits.
//
// The expectations below are written by hand from the scaffold's own files, before any run:
//   - react-ts and react-compiler-ts are solution-style: tsconfig.json has `files: []` and references tsconfig.app.json
//     (include ["src"]) and tsconfig.node.json (include ["vite.config.ts"]). TypeScript sources: src/main.tsx,
//     src/App.tsx and vite.config.ts, so 3. The .css, .svg and .png files are not TypeScript.
//   - vanilla-ts has one tsconfig.json with include ["src"] and no vite.config.ts. Sources: src/main.ts and
//     src/counter.ts, so 2.
const scaffoldRoot = "testdata/scaffolds"

var viteScaffolds = []struct {
	template string
	sources  int
	listed   []string
}{
	{"react-ts", 3, []string{"src/App.tsx", "src/main.tsx", "vite.config.ts"}},
	{"react-compiler-ts", 3, []string{"src/App.tsx", "src/main.tsx", "vite.config.ts"}},
	{"vanilla-ts", 2, []string{"src/counter.ts", "src/main.ts"}},
}

const viteRootsPolicy = `{"schema_version":"1","roots":["."]}` + "\n"

const viteLayersPolicy = `{"schema_version":"1","language":"typescript","roots":["."],"layers":[{"name":"domain","prefixes":["src/domain"]},{"name":"ui","prefixes":["src/ui"]}],"forbidden_imports":[{"from":"domain","to":"ui"}]}` + "\n"

type scaffoldManifest struct {
	Generator       string `json:"generator"`
	Version         string `json:"version"`
	Template        string `json:"template"`
	Command         string `json:"command"`
	GeneratedOn     string `json:"generated_on"`
	TypeScriptRange string `json:"typescript_range"`
}

func readScaffoldManifest(template string) (directory string, manifest scaffoldManifest) {
	matches, err := filepath.Glob(filepath.Join(scaffoldRoot, "create-vite-*-"+template))
	Expect(err).NotTo(HaveOccurred())
	Expect(matches).To(HaveLen(1), "exactly one committed scaffold for %s", template)
	data, err := os.ReadFile(filepath.Join(matches[0], "manifest.json"))
	Expect(err).NotTo(HaveOccurred())
	Expect(json.Unmarshal(data, &manifest)).To(Succeed())
	return matches[0], manifest
}

func scaffoldFiles(directory string) map[string]string {
	files := map[string]string{}
	root := filepath.Join(directory, "project")
	Expect(filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, readErr := os.ReadFile(path)
		Expect(readErr).NotTo(HaveOccurred())
		relative, relErr := filepath.Rel(root, path)
		Expect(relErr).NotTo(HaveOccurred())
		files[filepath.ToSlash(relative)] = string(data)
		return nil
	})).To(Succeed())
	return files
}

// satisfiesTilde is whether version satisfies a `~major.minor.patch` range: the same major and minor, a patch at or above.
func satisfiesTilde(version, rangeSpec string) bool {
	pattern := regexp.MustCompile(`^(\d+)\.(\d+)\.(\d+)`)
	have := pattern.FindStringSubmatch(version)
	want := pattern.FindStringSubmatch(strings.TrimPrefix(rangeSpec, "~"))
	if have == nil || want == nil || !strings.HasPrefix(rangeSpec, "~") {
		return false
	}
	patch, _ := strconv.Atoi(have[3])
	floor, _ := strconv.Atoi(want[3])
	return have[1] == want[1] && have[2] == want[2] && patch >= floor
}

// scaffoldRepo commits the scaffold, its policy, and the extra files, then installs the repository's own TypeScript compiler
// beside them, as the other real-compiler specs do. The scaffold's own package.json and tsconfig files are committed as
// generated.
func scaffoldRepo(template, policy string, extra map[string]string) string {
	directory, _ := readScaffoldManifest(template)
	files := scaffoldFiles(directory)
	files[coachConfigPath] = policy
	for name, contents := range extra {
		files[name] = contents
	}
	repo := newTempGitRepo()
	commitFiles(repo, files)
	installRealTypescriptCompiler(repo, true)
	return repo
}

var _ = Describe("The create-vite scaffolds are the committed proof that standard Vite and React repositories are supported (#628)", Label("ts-project-backend"), func() {
	It("holds exactly the scaffolds this spec has expectations for, each with its manifest", func() {
		entries, err := os.ReadDir(scaffoldRoot)
		Expect(err).NotTo(HaveOccurred())
		var found []string
		for _, entry := range entries {
			if entry.IsDir() {
				found = append(found, strings.TrimPrefix(entry.Name(), "create-vite-"))
			}
		}
		var expected []string
		for _, scaffold := range viteScaffolds {
			_, manifest := readScaffoldManifest(scaffold.template)
			Expect(manifest.Generator).To(Equal("create-vite"))
			Expect(manifest.Template).To(Equal(scaffold.template))
			Expect(manifest.Command).To(ContainSubstring("--template "+scaffold.template), "the manifest records the command")
			Expect(manifest.GeneratedOn).To(MatchRegexp(`^\d{4}-\d{2}-\d{2}$`))
			expected = append(expected, manifest.Version+"-"+scaffold.template)
		}
		slices.Sort(found)
		slices.Sort(expected)
		Expect(found).To(Equal(expected), "a scaffold without expectations proves nothing")
	})

	for _, scaffold := range viteScaffolds {
		scaffold := scaffold

		Describe("the "+scaffold.template+" scaffold", func() {
			BeforeEach(func() {
				skipWithoutRealTypeScriptCompiler()
				_, manifest := readScaffoldManifest(scaffold.template)
				Expect(satisfiesTilde(tstestutil.TypeScriptVersion(), manifest.TypeScriptRange)).To(BeTrue(),
					"the repository's pinned TypeScript %s is outside the %s this scaffold declares: refresh the scaffold, or the pin",
					tstestutil.TypeScriptVersion(), manifest.TypeScriptRange)
			})

			It("declares exactly the TypeScript sources the hand-written expectation names", func() {
				directory, _ := readScaffoldManifest(scaffold.template)
				var sources []string
				for name := range scaffoldFiles(directory) {
					if (strings.HasSuffix(name, ".ts") || strings.HasSuffix(name, ".tsx")) && !strings.HasSuffix(name, ".d.ts") {
						sources = append(sources, name)
					}
				}
				slices.Sort(sources)
				Expect(sources).To(Equal(scaffold.listed))
				Expect(sources).To(HaveLen(scaffold.sources))
			})

			It("reads complete under the default scope with roots [\".\"], analysing exactly its TypeScript sources, and exits 0", func() {
				repo := scaffoldRepo(scaffold.template, viteRootsPolicy, nil)

				stdout, stderr, exitCode := tsBaselineWithFlag(repo)

				report := decodeCoachReport(stdout)
				Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
				Expect(report.ProjectCoverage.Counts["files_analyzed"]).To(Equal(scaffold.sources), "%+v", report.ProjectCoverage)
				Expect(report.ProjectCoverage.Complete).To(BeTrue(), "%+v", report.ProjectCoverage)
				Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			})

			It("reports exactly one layer violation for the one forbidden import a second commit adds, under --base", func() {
				repo := scaffoldRepo(scaffold.template, viteLayersPolicy, map[string]string{
					"src/domain/model.ts": "export const model = 1;\n",
					"src/ui/view.ts":      "import { model } from \"../domain/model\";\n\nexport const view = model + 1;\n",
				})
				base := runGitInRepo(repo, "rev-parse", "HEAD")
				commitFile(repo, "src/domain/model.ts", "import { view } from \"../ui/view\";\n\nexport const model = view;\n")

				stdout, stderr, exitCode := runCoachCodesignalRaw(repo, base, "--project-language", "typescript", "--no-interactive", "--format=json", "--fail-on-incomplete-coverage")

				report := decodeCoachReport(stdout)
				Expect(report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
				Expect(report.ProjectCoverage.Complete).To(BeTrue(), "%+v", report.ProjectCoverage)
				Expect(layerViolationCount(report)).To(Equal(1), "project changes: %+v", report.ProjectChanges)
				Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			})
		})
	}
})
