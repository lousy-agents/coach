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
	"github.com/lousy-agents/coach/pkg/codesignal"
)

const scaffoldRoot = "testdata/scaffolds"

var viteScaffolds = []viteScaffold{
	{"react-ts", 3, []string{"src/App.tsx", "src/main.tsx", "vite.config.ts"}, 1, nil},
	{"react-compiler-ts", 3, []string{"src/App.tsx", "src/main.tsx", "vite.config.ts"}, 1, nil},
	{"vanilla-ts", 2, []string{"src/counter.ts", "src/main.ts"}, 0, []string{"state.hidden_input_mutation src/counter.ts"}},
}

const viteRootsPolicy = `{"schema_version":"1","roots":["."]}` + "\n"

const viteAppLayerPolicy = `{"schema_version":"1","language":"typescript","roots":["."],"layers":[{"name":"app","prefixes":["src"]}]}` + "\n"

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

type viteScaffold struct {
	template string
	sources  int
	listed   []string
	// outsideLayers is the sources that the layer "app" (prefix src) does not contain, by hand: vite.config.ts in the React
	// scaffolds, none in vanilla-ts.
	outsideLayers int
	// findings are the file-local findings the scaffold draws by itself, as "rule path": none for the React scaffolds, and for
	// vanilla-ts the one its src/counter.ts draws, because setupCounter(element) writes element.innerHTML (#1080). It is
	// real, and the first finding a user of the stock template sees, so it stays visible here and is not suppressed.
	findings []string
}

func scaffoldEntries() []TableEntry {
	entries := make([]TableEntry, 0, len(viteScaffolds))
	for _, scaffold := range viteScaffolds {
		entries = append(entries, Entry(scaffold.template, scaffold))
	}
	return entries
}

// requireSupportedTypeScript skips when the repository has no compiler, and fails when the compiler it has is outside the
// range the scaffold declares.
func requireSupportedTypeScript(scaffold viteScaffold) {
	skipWithoutRealTypeScriptCompiler()
	_, manifest := readScaffoldManifest(scaffold.template)
	ExpectWithOffset(1, satisfiesTilde(tstestutil.TypeScriptVersion(), manifest.TypeScriptRange)).To(BeTrue(),
		"the repository's pinned TypeScript %s is outside the %s this scaffold declares: refresh the scaffold, or the pin",
		tstestutil.TypeScriptVersion(), manifest.TypeScriptRange)
}

func expectDeclaredSources(scaffold viteScaffold) {
	directory, _ := readScaffoldManifest(scaffold.template)
	var sources []string
	for name := range scaffoldFiles(directory) {
		if isTypeScriptSourceName(name) {
			sources = append(sources, name)
		}
	}
	slices.Sort(sources)
	ExpectWithOffset(1, sources).To(Equal(scaffold.listed))
	ExpectWithOffset(1, sources).To(HaveLen(scaffold.sources))
}

func isTypeScriptSourceName(name string) bool {
	return (strings.HasSuffix(name, ".ts") || strings.HasSuffix(name, ".tsx")) && !strings.HasSuffix(name, ".d.ts")
}

func expectCompleteUnderDefaultScope(scaffold viteScaffold) {
	repo := scaffoldRepo(scaffold.template, viteRootsPolicy, nil)

	stdout, stderr, exitCode := tsBaselineWithFlag(repo)

	report := decodeCoachReport(stdout)
	ExpectWithOffset(1, report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
	ExpectWithOffset(1, report.ProjectCoverage.Counts["files_analyzed"]).To(Equal(scaffold.sources), "%+v", report.ProjectCoverage)
	ExpectWithOffset(1, report.ProjectCoverage.Complete).To(BeTrue(), "%+v", report.ProjectCoverage)
	ExpectWithOffset(1, exitCode).To(Equal(0), "stderr: %s", stderr)
}

func expectOneLayerViolationUnderBase(scaffold viteScaffold) {
	repo := scaffoldRepo(scaffold.template, viteLayersPolicy, map[string]string{
		"src/domain/model.ts": "export const model = 1;\n",
		"src/ui/view.ts":      "import { model } from \"../domain/model\";\n\nexport const view = model + 1;\n",
	})
	base := runGitInRepo(repo, "rev-parse", "HEAD")
	commitFile(repo, "src/domain/model.ts", "import { view } from \"../ui/view\";\n\nexport const model = view;\n")

	stdout, stderr, exitCode := runCoachCodesignalRaw(repo, base, "--project-language", "typescript", "--no-interactive", "--format=json", "--fail-on-incomplete-coverage")

	report := decodeCoachReport(stdout)
	ExpectWithOffset(1, report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
	ExpectWithOffset(1, report.ProjectCoverage.Complete).To(BeTrue(), "%+v", report.ProjectCoverage)
	ExpectWithOffset(1, layerViolationCount(report)).To(Equal(1), "project changes: %+v", report.ProjectChanges)
	ExpectWithOffset(1, exitCode).To(Equal(0), "stderr: %s", stderr)
}

func scaffoldDirectoryNames() []string {
	entries, err := os.ReadDir(scaffoldRoot)
	Expect(err).NotTo(HaveOccurred())
	var found []string
	for _, entry := range entries {
		if entry.IsDir() {
			found = append(found, strings.TrimPrefix(entry.Name(), "create-vite-"))
		}
	}
	slices.Sort(found)
	return found
}

func expectedScaffoldDirectoryNames() []string {
	var expected []string
	for _, scaffold := range viteScaffolds {
		_, manifest := readScaffoldManifest(scaffold.template)
		ExpectWithOffset(1, manifest.Generator).To(Equal("create-vite"))
		ExpectWithOffset(1, manifest.Template).To(Equal(scaffold.template))
		ExpectWithOffset(1, manifest.Command).To(ContainSubstring("--template "+scaffold.template), "the manifest records the command")
		ExpectWithOffset(1, manifest.GeneratedOn).To(MatchRegexp(`^\d{4}-\d{2}-\d{2}$`))
		expected = append(expected, manifest.Version+"-"+scaffold.template)
	}
	slices.Sort(expected)
	return expected
}

// expectOneConsistentReading is what #1079 and the chief's by-hand expectations ask of one scan of a scaffold: every
// TypeScript source parses (no syntax_errors diagnostic, none unanalyzable); the three files_analyzed counts agree, at
// the scaffold's source count; and the layer "app" (prefix src) is matched, with the two src files in it and no
// unmatched-layer cause.
func expectOneConsistentReading(scaffold viteScaffold) {
	repo := scaffoldRepo(scaffold.template, viteAppLayerPolicy, nil)

	stdout, stderr, exitCode := tsBaselineWithFlag(repo)

	report := decodeCoachReport(stdout)
	for _, diagnostic := range report.Diagnostics {
		ExpectWithOffset(1, diagnostic.Kind).NotTo(Equal("syntax_errors"), "%s has a syntax error", diagnostic.Path)
	}
	ExpectWithOffset(1, codesignal.Count(report.Coverage.FilesUnanalyzable)).To(Equal(0), "no source is unanalyzable: %+v", report.Coverage)
	ExpectWithOffset(1, report.Summary.FilesAnalyzed).To(Equal(scaffold.sources), "summary.files_analyzed")
	ExpectWithOffset(1, codesignal.Count(report.Coverage.FilesAnalyzed)).To(Equal(scaffold.sources), "coverage.files_analyzed")
	ExpectWithOffset(1, report.ProjectCoverage).NotTo(BeNil(), "stdout: %.400s", stdout)
	ExpectWithOffset(1, report.ProjectCoverage.Counts["files_analyzed"]).To(Equal(scaffold.sources), "project_coverage.counts.files_analyzed")
	ExpectWithOffset(1, report.ProjectScope).NotTo(BeNil(), "stdout: %.400s", stdout)
	ExpectWithOffset(1, report.ProjectScope.Head.MatchedLayers).To(ConsistOf("app"), "%+v", report.ProjectScope.Head)
	ExpectWithOffset(1, report.ProjectScope.Head.UnmatchedLayers).To(BeEmpty(), "%+v", report.ProjectScope.Head)
	membership, present := decodeLayerMembership(stdout, "head")
	ExpectWithOffset(1, present).To(BeTrue(), "layer_membership is computed: %.400s", stdout)
	ExpectWithOffset(1, membership.analyzedFiles).To(Equal(float64(scaffold.sources)))
	ExpectWithOffset(1, membership.filesOutsideLayer).To(Equal(float64(scaffold.outsideLayers)), "the src layer holds the other %d", scaffold.sources-scaffold.outsideLayers)
	for _, diagnostic := range report.ProjectCoverage.Diagnostics {
		ExpectWithOffset(1, diagnostic.Code).NotTo(ContainSubstring("unmatched"), "no unmatched-layer cause: %+v", diagnostic)
	}
	ExpectWithOffset(1, exitCode).To(Equal(0), "stderr: %s", stderr)
}

// expectTheFindingsTheScaffoldDrawsByItself is the file-local reading of the stock template, with no project policy: the
// findings a new user sees first.
func expectTheFindingsTheScaffoldDrawsByItself(scaffold viteScaffold) {
	repo := scaffoldRepo(scaffold.template, viteRootsPolicy, nil)

	stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo, "--format=json", "--no-interactive")

	report := decodeCoachReport(stdout)
	var found []string
	for _, signal := range report.Signals {
		found = append(found, signal.RuleID+" "+signal.Path)
	}
	slices.Sort(found)
	ExpectWithOffset(1, found).To(Equal(scaffold.findings), "stderr: %s", stderr)
	ExpectWithOffset(1, exitCode).To(Equal(0))
}
