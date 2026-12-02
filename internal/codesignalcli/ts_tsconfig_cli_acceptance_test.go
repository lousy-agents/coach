package codesignalcli

import (
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// tsc -p, the TypeScript command line, reads every last include component that holds a "." as a file name and finds no
// inputs (TS18003): the project does not build under it. It decides on the resolved path, so include "." is a file name
// when the directory of the config has a dot in its name (".", in pkg.v2/). The project analysis lists the files
// of such an include, and source scope follows the project analysis because it may never label fewer files than it lists
// (#1122). So on these configs Coach reads more files than the command line does; that is a difference, not a wrong
// answer about a project that builds, and these rows record it so that it does not move unseen.
var _ = Describe("the tsc command line refuses some include specs the project analysis reads (#1122)", Label("ts-project-backend"), func() {
	BeforeEach(skipWithoutRealTypeScriptCompiler)

	const sourceFile = "export const value = 1;\n"
	DescribeTable("the command line reports no inputs where the project analysis lists the files",
		func(include string, files map[string]string, listed []string) {
			repository := parityRepository{files: map[string]string{"tsconfig.json": `{"include":[` + include + `]}`}, roots: []string{"."}}
			for path, content := range files {
				repository.files[path] = content
			}
			repo, head := commitParityRepository(repository)
			installRealTypescriptCompilerAt(repo)

			Expect(tscFindsNoInputs(repo, "tsconfig.json")).To(BeTrue(), "tsc -p is expected to report TS18003 for include [%s]", include)
			Expect(sidecarListedProductionFiles(repo, head, repository.roots)).To(Equal(listed))
		},
		Entry(`include [".config"]`, `".config"`, map[string]string{".config/c.ts": sourceFile, "z.ts": sourceFile}, []string{".config/c.ts"}),
		Entry(`include ["./.config/"]`, `"./.config/"`, map[string]string{".config/c.ts": sourceFile, "z.ts": sourceFile}, []string{".config/c.ts"}),
		Entry(`include [".config.d"]`, `".config.d"`, map[string]string{".config.d/c.ts": sourceFile, "z.ts": sourceFile}, []string{".config.d/c.ts"}),
		Entry(`include [".a.b"]`, `".a.b"`, map[string]string{".a.b/c.ts": sourceFile, "z.ts": sourceFile}, []string{".a.b/c.ts"}),
		Entry(`include ["x/.config.d"]`, `"x/.config.d"`, map[string]string{"x/.config.d/c.ts": sourceFile, "x/z.ts": sourceFile}, []string{"x/.config.d/c.ts"}),
		Entry(`include ["pkg.v2"]: both read it as a file name`, `"pkg.v2"`, map[string]string{"pkg.v2/c.ts": sourceFile}, []string{}),
	)

	// A scaffold or a fixture that gains such a shape tells us here, not a user. The committed scaffolds and the shared
	// parity fixtures are projects that build, so every file the project analysis lists is a file the command line lists,
	// across the building configs of the row. A row that names a refused shape, or where the analysis lists more than the
	// command line on purpose, is recorded in tscDifferences with exactly what the analysis lists beyond the command line,
	// so a change that grows the difference fails here.
	DescribeTable("a committed project lists no file under the project analysis that the command line does not, unless its row records the difference",
		func(repository parityRepository) {
			repo, head := commitParityRepository(repository)
			installRealTypescriptCompilerAt(repo)

			refused, extra := whereTheProjectAnalysisDiffersFromTheCommandLine(repo, head, repository)
			difference, recorded := tscDifferences[repository.name]
			if !recorded {
				Expect(refused).To(BeEmpty(), "tsc -p reports TS18003 for these configs; if the shape is meant, record the row in tscDifferences")
				Expect(extra).To(BeEmpty(), "the project analysis lists files the command line does not; if that is meant, record the row in tscDifferences")
				return
			}
			Expect(len(refused) > 0).To(Equal(difference.refused), "refused configs of the row: %v", refused)
			Expect(extra).To(ConsistOf(difference.extra), "what the project analysis lists beyond the command line")
		}, parityEntriesOf(parityRowsAtTheRepositoryRoot()))

	It("records differences only for rows that exist", func() {
		names := map[string]bool{}
		for _, row := range parityRowsAtTheRepositoryRoot() {
			names[row.name] = true
		}
		for name := range tscDifferences {
			Expect(names).To(HaveKey(name), "tscDifferences names a row that is not in the parity table: a renamed or removed row leaves a stale record")
		}
	})
})

// tscDifference is where the project analysis and the command line differ on a committed row: whether `tsc -p` refuses a
// config of it (TS18003), and exactly the files the project analysis lists that the command line does not list for the
// configs it builds.
type tscDifference struct {
	why     string
	refused bool
	extra   []string
}

// tscDifferences are keyed by the parity row's name.
var tscDifferences = map[string]tscDifference{
	fixtureRowName("a dot-leading wildcard also selects the files and directories whose name starts as it does (#1137)"):                                                          {why: "include [\".c?\"] finds no inputs under tsc -p; [\".c?.ts\"] and [\".*.ts\"] build, and the project analysis lists more than tsc -p there", refused: true, extra: []string{"a/.cd.d/h.ts", "a/.cdq/i.ts", "a/.cdx/e.ts", "a/.cxyz.ts", "b/.cf.ts.d/q.ts", "b/.cfx.ts", "c/.b/c.ts"}},
	fixtureRowName("a wildcard in a dot-leading component selects the files and the directories it matches (#1137)"):                                                              {why: "include [\".c?\"] finds no inputs; [\".c*\"] and [\"src/.h*\"] build, and the project analysis lists more than tsc -p there", refused: true, extra: []string{"a/.cd.ts", "a/.cx/f.ts", "b/.cfg/f.ts", "c/src/.hid/f.ts"}},
	fixtureRowName("a config in a dot directory that includes its parent, or its own directory by ${configDir}, selects those files (#628)"):                                      {why: "include [\"..\"] and ${configDir} resolve to the dot directory, whose name holds a dot", refused: true, extra: []string{".cd/w.ts", ".sb/x/z.ts", ".sb/y.ts"}},
	fixtureRowName("a config that includes its own dot directory selects the files directly in it (#628)"):                                                                        {why: "include [\".\"] in a directory whose name holds a dot", refused: true, extra: []string{".config/c.ts", "packages/.hidden/h.ts"}},
	fixtureRowName("a directory whose name has an extension is read as a file by include \".\" and \"./\", and lists nothing (#628)"):                                             {why: "include [\".\"] and [\"./\"] in pkg.v2 and pkg.v3", refused: true, extra: nil},
	fixtureRowName("a dot directory named in include is a directory whatever follows its leading dot (#1122)"):                                                                    {why: "include [\".config.d\"], [\".config.ts\"], [\".a.b\"] and [\"x/.config.d\"]", refused: true, extra: []string{"a/.config.d/c.ts", "b/.config.ts/c.ts", "c/.a.b/c.ts", "x/.config.d/c.ts"}},
	fixtureRowName("a dot directory named in include is a directory, as a leading dot is not an extension (#628)"):                                                                {why: "include [\".config\"] and [\"./.config/\"]", refused: true, extra: []string{"a/.config/c.ts", "b/.config/c.ts"}},
	fixtureRowName("a reference that leaves the repository, or names no config, selects nothing, and a cycle is not an error (#628)"):                                             {why: "tsc -p reports a reference it cannot resolve as an error and lists nothing; the project analysis skips it and lists the rest", refused: false, extra: []string{"a/a.ts", "b/b.ts"}},
	fixtureRowName("an extends target the project analysis is not sent, because its name does not start with tsconfig, is unresolved, so the config's own patterns apply (#628)"): {why: "the project analysis is not sent a base not named tsconfig*.json (#1095), so it lists by the config's own include; tsc -p reads the base", refused: false, extra: []string{"other/o.ts"}},
}

// whereTheProjectAnalysisDiffersFromTheCommandLine returns the configs of the row that `tsc -p` refuses and the files the
// project analysis lists that the command line lists for none of them.
func whereTheProjectAnalysisDiffersFromTheCommandLine(repo, head string, repository parityRepository) (refused, extra []string) {
	commandLine := map[string]bool{}
	for _, config := range testTsconfigPaths(repository.files) {
		if tscFindsNoInputs(repo, config) {
			refused = append(refused, config)
		}
		for _, file := range tscListedFiles(repo, config) {
			commandLine[file] = true
		}
	}
	listed := sidecarListedProductionFiles(repo, head, repository.roots)
	extra = slices.DeleteFunc(slices.Clone(listed), func(file string) bool { return commandLine[file] })
	return refused, extra
}

func fixtureRowName(name string) string { return "#281 row: " + name }

var tsconfigNamePattern = regexp.MustCompile(`(^|/)tsconfig[^/]*\.json$`)

func testTsconfigPaths(files map[string]string) []string {
	var paths []string
	for path := range files {
		if tsconfigNamePattern.MatchString(path) {
			paths = append(paths, path)
		}
	}
	sort.Strings(paths)
	return paths
}

// tscListedFiles are the files tsc -p lists for config that lie in the repository outside node_modules, relative to it.
func tscListedFiles(repo, config string) []string {
	command := exec.Command("node", filepath.Join(repo, "node_modules", "typescript", "bin", "tsc"), "-p", config, "--listFilesOnly")
	command.Dir = repo
	output, _ := command.CombinedOutput()
	var files []string
	for _, line := range strings.Split(string(output), "\n") {
		relative, err := filepath.Rel(repo, strings.TrimSpace(line))
		if err == nil && !strings.HasPrefix(relative, "..") && !strings.HasPrefix(relative, "node_modules/") {
			files = append(files, filepath.ToSlash(relative))
		}
	}
	return files
}

func tscFindsNoInputs(repo, config string) bool {
	command := exec.Command("node", filepath.Join(repo, "node_modules", "typescript", "bin", "tsc"), "-p", config, "--listFilesOnly")
	command.Dir = repo
	output, _ := command.CombinedOutput()
	return strings.Contains(string(output), "TS18003")
}
