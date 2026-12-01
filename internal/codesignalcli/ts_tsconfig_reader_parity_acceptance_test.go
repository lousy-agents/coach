package codesignalcli

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"
	"github.com/lousy-agents/coach/internal/codesignalcli/internal/gitfixture"
	"github.com/lousy-agents/coach/internal/codesignalcli/projectconfig"
	"github.com/lousy-agents/coach/internal/codesignalcli/revisionfs"
	"github.com/lousy-agents/coach/internal/codesignalcli/sourcescope"
	"github.com/lousy-agents/coach/internal/tstestutil"
	"github.com/lousy-agents/coach/pkg/projectmodel"
	"github.com/lousy-agents/coach/pkg/semantics"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// Two readers of tsconfig decide what a repository's TypeScript production code is: the project backend's sidecar lists
// the files its programs hold, and the file-local scan's source scope labels each file production, test_only or unknown.
// They are separate code, so they are held to one answer: for every repository below, the non-test files the sidecar
// lists are exactly the files source scope labels production (#628). The model holds every source it read; the roots'
// unlisted paths are the ones no opened project lists.
var _ = Describe("the project backend and source scope read tsconfig to the same answer (#628)", Label("ts-project-backend"), func() {
	BeforeEach(skipWithoutRealTypeScriptCompiler)

	DescribeTable("the non-test files the sidecar lists are the files source scope labels production",
		func(repository parityRepository) {
			repo, head := commitParityRepository(repository)
			installRealTypescriptCompilerAt(repo)

			listed := sidecarListedProductionFiles(repo, head)
			labelled := sourceScopeProductionFiles(repo, head, repository.files)

			Expect(listed).To(Equal(labelled), "the two readers of tsconfig disagree about which files are production")
			Expect(listed).To(Equal(repository.production), "and both differ from the hand-written expectation")
		}, parityEntries())
})

type parityRepository struct {
	name       string
	files      map[string]string
	production []string
}

func parityEntries() []TableEntry {
	var entries []TableEntry
	for _, fixture := range tstestutil.SourceScopeFixtures() {
		files := map[string]string{}
		for path, content := range fixture.Tsconfig {
			files[path] = content
		}
		production := []string{}
		for path, label := range fixture.Labels {
			files[path] = "export const value = 1;\n"
			if label == "P" {
				production = append(production, path)
			}
		}
		sort.Strings(production)
		entries = append(entries, Entry("#281 row: "+fixture.Name, parityRepository{fixture.Name, files, production}))
	}
	for _, scaffold := range parityScaffolds {
		entries = append(entries, Entry("create-vite "+scaffold.template, parityRepository{scaffold.template, scaffoldProject(scaffold.template), scaffold.production}))
	}
	return entries
}

var parityScaffolds = []struct {
	template   string
	production []string
}{
	{"react-ts", []string{"src/App.tsx", "src/main.tsx", "vite.config.ts"}},
	{"react-compiler-ts", []string{"src/App.tsx", "src/main.tsx", "vite.config.ts"}},
	{"vanilla-ts", []string{"src/counter.ts", "src/main.ts"}},
}

func scaffoldProject(template string) map[string]string {
	_, thisFile, _, _ := runtime.Caller(0)
	pattern := filepath.Join(filepath.Dir(thisFile), "..", "..", "cmd", "coach", "testdata", "scaffolds", "create-vite-*-"+template)
	matches, err := filepath.Glob(pattern)
	Expect(err).NotTo(HaveOccurred())
	Expect(matches).To(HaveLen(1), "exactly one committed scaffold for %s", template)
	root := filepath.Join(matches[0], "project")
	files := map[string]string{}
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

func commitParityRepository(repository parityRepository) (repo, head string) {
	repo = gitfixture.Init(GinkgoT())
	if _, declared := repository.files["package.json"]; !declared {
		head = gitfixture.CommitFile(GinkgoT(), repo, "package.json", fmt.Sprintf(`{"devDependencies":{"typescript":%q}}`, tsAcceptanceRealTypescriptVersion()))
	}
	paths := make([]string, 0, len(repository.files))
	for path := range repository.files {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	for _, path := range paths {
		head = gitfixture.CommitFile(GinkgoT(), repo, path, repository.files[path])
	}
	return repo, head
}

func sidecarListedProductionFiles(repo, head string) []string {
	roots := []string{"."}
	runtime, cleanup, err := PrepareTSRuntime(context.Background(), repo, roots)
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(cleanup)
	snapshot, err := revisionfs.New(repo, head)
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(func() { revisionfs.Release(snapshot) })

	configJSON, err := json.Marshal(map[string]any{"schema_version": "1", "roots": roots})
	Expect(err).NotTo(HaveOccurred())
	model, err := projectmodel.BuildTypeScriptModelViaSidecar(context.Background(), snapshot, projectmodel.SnapshotMeta{
		Revision:     head,
		ConfigDigest: projectconfig.Digest(configJSON),
	}, projectmodel.TSSidecarOptions{
		BinaryPath: runtime.ExecPath,
		Args:       runtime.ExecArgs,
		Dir:        runtime.AnalyzerDir,
		Path:       filepath.Dir(runtime.ExecPath),
		Roots:      roots,
		Timeout:    2 * time.Minute,
		Budgets:    tsProjectBudgets,
	})
	Expect(err).NotTo(HaveOccurred())

	unlisted := map[string]bool{}
	for _, scope := range model.RootScopes {
		for _, path := range scope.UnlistedPaths {
			unlisted[path] = true
		}
	}
	listed := []string{}
	for _, file := range model.Files {
		if isTypeScriptSource(file.Path) && !unlisted[file.Path] && !sourcescope.IsTestOnlyPath(file.Path) {
			listed = append(listed, file.Path)
		}
	}
	sort.Strings(listed)
	return listed
}

func isTypeScriptSource(path string) bool {
	return (strings.HasSuffix(path, ".ts") && !strings.HasSuffix(path, ".d.ts")) || strings.HasSuffix(path, ".tsx")
}

func sourceScopeProductionFiles(repo, head string, files map[string]string) []string {
	var selected []gitrepo.SelectedFile
	for path := range files {
		switch {
		case !isTypeScriptSource(path):
		case strings.HasSuffix(path, ".tsx"):
			selected = append(selected, gitrepo.SelectedFile{Path: path, Status: "modified", Language: semantics.LanguageTSX})
		default:
			selected = append(selected, gitrepo.SelectedFile{Path: path, Status: "modified", Language: semantics.LanguageTypeScript})
		}
	}
	classified, _, err := sourcescope.Apply(repo, head, "", "production", selected)
	Expect(err).NotTo(HaveOccurred())

	production := []string{}
	for _, file := range classified {
		if file.SourceScope == sourcescope.Production {
			production = append(production, file.Path)
		}
	}
	sort.Strings(production)
	return production
}
