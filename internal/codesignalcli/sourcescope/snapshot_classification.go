package sourcescope

import (
	"os"

	"github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"
	"github.com/lousy-agents/coach/pkg/semantics"
)

// classifySourceFiles labels each selected file's SourceScope without
// filtering any of them out, so Apply and
// ApplyBaseline can share the classification logic while
// applying different policies for what happens to test_only/excluded files.
func classifySourceFiles(dir, headSHA, buildTarget, scope string, files []gitrepo.SelectedFile, typeScriptTestPatterns []string) ([]gitrepo.SelectedFile, error) {
	if scope == "all" {
		classified := make([]gitrepo.SelectedFile, len(files))
		for i, file := range files {
			file.SourceScope = classifyFilename(file, typeScriptTestPatterns)
			classified[i] = file
		}
		return classified, nil
	}

	repositoryRoot, err := gitrepo.RepositoryRoot(dir)
	if err != nil {
		return nil, err
	}

	// Source scope is classified from the committed snapshot at headSHA, also
	// under --worktree, where the analysis itself reads working-tree bytes: a
	// file's production or test scope follows the committed layout, so an
	// uncommitted edit cannot move a finding between scopes.
	snapshotDir, err := gitrepo.ExtractRevision(repositoryRoot, headSHA)
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(snapshotDir)

	goProduction, err := goProductionFiles(snapshotDir, repositoryRoot, dir, buildTarget)
	if err != nil {
		return nil, err
	}
	configs, hasTSConfig, err := loadTSConfigSet(snapshotDir)
	if err != nil {
		return nil, err
	}

	classified := make([]gitrepo.SelectedFile, len(files))
	for i, file := range files {
		file.SourceScope = classifySourceFile(file, goProduction, buildTarget, configs, hasTSConfig, typeScriptTestPatterns)
		classified[i] = file
	}
	return classified, nil
}

func classifyFilename(file gitrepo.SelectedFile, typeScriptTestPatterns []string) string {
	if isTestPath(file, typeScriptTestPatterns) {
		return TestOnly
	}
	return Unknown
}

func isTestPath(file gitrepo.SelectedFile, typeScriptTestPatterns []string) bool {
	switch file.Language {
	case semantics.LanguageGo:
		return isGoTestOnlyPath(file.Path)
	case semantics.LanguageTypeScript, semantics.LanguageTSX:
		return isTypeScriptTest(file.Path, typeScriptTestPatterns)
	default:
		return false
	}
}
