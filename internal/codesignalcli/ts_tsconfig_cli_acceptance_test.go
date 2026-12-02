package codesignalcli

import (
	"os/exec"
	"path/filepath"
	"regexp"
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

	// A scaffold or a fixture that gains such a shape tells us here, not a user: the committed scaffolds and the shared
	// parity fixtures are projects that build, except the rows that exist to name these shapes.
	DescribeTable("a committed project builds under the command line, unless its row exists to name a refused shape",
		func(repository parityRepository) {
			repo, _ := commitParityRepository(repository)
			installRealTypescriptCompilerAt(repo)

			refused := []string{}
			for _, path := range tsconfigPaths(repository.files) {
				if tscFindsNoInputs(repo, path) {
					refused = append(refused, path)
				}
			}

			if _, named := tscRefusedRows[repository.name]; named {
				Expect(refused).NotTo(BeEmpty(), "this row is listed as a refused shape and no config of it is")
				return
			}
			Expect(refused).To(BeEmpty(), "tsc -p reports TS18003 for these configs; if the shape is meant, add the row to tscRefusedRows with why")
		}, parityEntriesOf(parityRowsAtTheRepositoryRoot()))
})

// tscRefusedRows are the parity rows whose tsconfig the command line refuses, and whose point is the project analysis
// reading it.
var tscRefusedRows = map[string]string{
	fixtureRowName(`a config in a dot directory that includes its parent, or its own directory by ${configDir}, selects those files (#628)`): "include [\"..\"] and ${configDir} resolve to the dot directory, whose name holds a dot",
	fixtureRowName(`a config that includes its own dot directory selects the files directly in it (#628)`):                                   "include [\".\"] in a directory whose name holds a dot",
	fixtureRowName(`a directory whose name has an extension is read as a file by include "." and "./", and lists nothing (#628)`):            "include [\".\"] and [\"./\"] in pkg.v2 and pkg.v3",
	fixtureRowName(`a dot directory named in include is a directory whatever follows its leading dot (#1122)`):                               "include [\".config.d\"], [\".config.ts\"], [\".a.b\"] and [\"x/.config.d\"]",
	fixtureRowName(`a dot directory named in include is a directory, as a leading dot is not an extension (#628)`):                           "include [\".config\"] and [\"./.config/\"]",
}

func fixtureRowName(name string) string { return "#281 row: " + name }

var tsconfigNamePattern = regexp.MustCompile(`(^|/)tsconfig[^/]*\.json$`)

func tsconfigPaths(files map[string]string) []string {
	var paths []string
	for path := range files {
		if tsconfigNamePattern.MatchString(path) {
			paths = append(paths, path)
		}
	}
	sort.Strings(paths)
	return paths
}

func tscFindsNoInputs(repo, config string) bool {
	command := exec.Command("node", filepath.Join(repo, "node_modules", "typescript", "bin", "tsc"), "-p", config, "--listFilesOnly")
	command.Dir = repo
	output, _ := command.CombinedOutput()
	return strings.Contains(string(output), "TS18003")
}
