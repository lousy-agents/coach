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
	// across the configs of the row. Where a row exists to name a refused shape, or the analysis lists more than the command
	// line on purpose, the row is named below and the table asserts that it still does.
	DescribeTable("a committed project lists no file under the project analysis that the command line does not, unless its row names why",
		func(repository parityRepository) {
			repo, head := commitParityRepository(repository)
			installRealTypescriptCompilerAt(repo)
			configs := tsconfigPaths(repository.files)

			listed := sidecarListedProductionFiles(repo, head, repository.roots)
			commandLine := map[string]bool{}
			refused := []string{}
			for _, config := range configs {
				if tscFindsNoInputs(repo, config) {
					refused = append(refused, config)
				}
				for _, file := range tscListedFiles(repo, config) {
					commandLine[file] = true
				}
			}
			extra := slices.DeleteFunc(slices.Clone(listed), func(file string) bool { return commandLine[file] })

			if _, named := tscRefusedRows[repository.name]; named {
				Expect(refused).NotTo(BeEmpty(), "this row is listed as a refused shape and no config of it is")
				return
			}
			if _, named := tscOverListedRows[repository.name]; named {
				Expect(extra).NotTo(BeEmpty(), "this row is listed as one the project analysis lists more of than the command line, and it no longer does")
				return
			}
			Expect(refused).To(BeEmpty(), "tsc -p reports TS18003 for these configs; if the shape is meant, add the row to tscRefusedRows with why")
			Expect(extra).To(BeEmpty(), "the project analysis lists files the command line does not; if that is meant, add the row to tscOverListedRows with why")
		}, parityEntriesOf(parityRowsAtTheRepositoryRoot()))
})

// tscRefusedRows are the parity rows whose tsconfig the command line refuses, and whose point is the project analysis
// reading it.
var tscRefusedRows = map[string]string{
	fixtureRowName("a dot-leading wildcard also selects the files and directories whose name starts as it does (#1137)"):                     "include [\".c?\"], which tsc -p finds no inputs for; [\".c?.ts\"] and [\".*.ts\"] build, and the project analysis lists more than tsc -p there",
	fixtureRowName("a wildcard in a dot-leading component selects the files and the directories it matches (#1137)"):                         "include [\".c?\"], which tsc -p finds no inputs for",
	fixtureRowName(`a config in a dot directory that includes its parent, or its own directory by ${configDir}, selects those files (#628)`): "include [\"..\"] and ${configDir} resolve to the dot directory, whose name holds a dot",
	fixtureRowName(`a config that includes its own dot directory selects the files directly in it (#628)`):                                   "include [\".\"] in a directory whose name holds a dot",
	fixtureRowName(`a directory whose name has an extension is read as a file by include "." and "./", and lists nothing (#628)`):            "include [\".\"] and [\"./\"] in pkg.v2 and pkg.v3",
	fixtureRowName(`a dot directory named in include is a directory whatever follows its leading dot (#1122)`):                               "include [\".config.d\"], [\".config.ts\"], [\".a.b\"] and [\"x/.config.d\"]",
	fixtureRowName(`a dot directory named in include is a directory, as a leading dot is not an extension (#628)`):                           "include [\".config\"] and [\"./.config/\"]",
}

func fixtureRowName(name string) string { return "#281 row: " + name }

// tscOverListedRows are the parity rows whose configs the command line accepts but lists fewer files of than the project
// analysis does.
var tscOverListedRows = map[string]string{
	fixtureRowName("a reference that leaves the repository, or names no config, selects nothing, and a cycle is not an error (#628)"):                                             "tsc -p reports a reference it cannot resolve as an error and lists nothing; the project analysis skips it and lists the rest",
	fixtureRowName("an extends target the project analysis is not sent, because its name does not start with tsconfig, is unresolved, so the config's own patterns apply (#628)"): "the project analysis is not sent a base not named tsconfig*.json (#1095), so it lists by the config's own include; tsc -p reads the base",
}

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
