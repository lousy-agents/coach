package conformance

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing/fstest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// plantCase writes a case named name under casesRoot. files is keyed by case-relative, "/"-separated path, such as
// "case.json" or "repo/CLAUDE.md".
func plantCase(casesRoot, name string, files map[string]string) string {
	caseDir := filepath.Join(casesRoot, name)
	Expect(os.MkdirAll(caseDir, 0o755)).To(Succeed())
	for rel, content := range files {
		path := filepath.Join(caseDir, filepath.FromSlash(rel))
		Expect(os.MkdirAll(filepath.Dir(path), 0o755)).To(Succeed())
		Expect(os.WriteFile(path, []byte(content), 0o644)).To(Succeed())
	}
	return caseDir
}

func plantedOptions() runnerOptions {
	return runnerOptions{linksSupported: true, tempDir: GinkgoT().TempDir}
}

const oneFileCaseJSON = `{
  "description": "A tree with one file.",
  "min_spec_version": "0.1.0"
}
`

const emptyTreeCaseJSON = `{
  "description": "An empty tree.",
  "min_spec_version": "0.1.0",
  "empty_tree": true
}
`

// uncheckedTreeReport is the report, as the runner encodes it, of a tree with entries that this version of the
// library cannot check yet.
const uncheckedTreeReport = `{
  "spec_version": "0.2.0",
  "tool": {
    "name": "doctor",
    "version": "0.1.0"
  },
  "complete": false,
  "incomplete_causes": [
    {
      "code": "check-failed",
      "count": 1
    }
  ],
  "scope": {
    "mode": "full",
    "paths": [],
    "rules_skipped": []
  },
  "findings": [],
  "notices": [
    {
      "code": "check-failed",
      "path": ".",
      "incomplete": true,
      "detail": {
        "reason": "checks_not_implemented"
      }
    }
  ],
  "facts": {
    "files": []
  },
  "inputs": {
    "ignore_sources": [],
    "limits": {
      "max_depth": 10,
      "max_entries": 200000,
      "max_file_bytes": 1048576,
      "max_edges": 256
    },
    "link_facts": true,
    "overlay": false
  }
}
`

// emptyTreeReport is the report, as the runner encodes it, of an empty tree.
const emptyTreeReport = `{
  "spec_version": "0.2.0",
  "tool": {
    "name": "doctor",
    "version": "0.1.0"
  },
  "complete": true,
  "incomplete_causes": [],
  "scope": {
    "mode": "full",
    "paths": [],
    "rules_skipped": []
  },
  "findings": [],
  "notices": [],
  "facts": {
    "files": []
  },
  "inputs": {
    "ignore_sources": [],
    "limits": {
      "max_depth": 10,
      "max_entries": 200000,
      "max_file_bytes": 1048576,
      "max_edges": 256
    },
    "link_facts": true,
    "overlay": false
  }
}
`

func linkCaseJSON(links string) string {
	return `{
  "description": "A tree with a declared link.",
  "min_spec_version": "0.1.0",
  "requires": ["symlinks"],
  "links": ` + links + `
}
`
}

func outsideRootCaseJSON(links string) string {
	return `{
  "description": "A tree with a link to a sibling outside the scan root.",
  "min_spec_version": "0.1.0",
  "requires": ["symlinks"],
  "outside_root": true,
  "links": ` + links + `
}
`
}

// unlistableRoot is a staged tree whose root cannot be listed, so the library reports it differently while every
// declared link is still there.
type unlistableRoot struct{ fstest.MapFS }

func (u unlistableRoot) ReadDir(name string) ([]fs.DirEntry, error) {
	if name == "." {
		return nil, &fs.PathError{Op: "readdir", Path: name, Err: fs.ErrPermission}
	}
	return u.MapFS.ReadDir(name)
}

// openUnlistableTree stands in for a stage whose tree reports differently from the other stage's.
func openUnlistableTree(c loadedCase, _ runnerOptions) (fs.FS, func() error, error) {
	return unlistableRoot{stageMapFS(c)}, func() error { return nil }, nil
}

// openWithoutLinks stands in for a stage that dropped the case's links.
func openWithoutLinks(c loadedCase, _ runnerOptions) (fs.FS, func() error, error) {
	fsys := stageMapFS(c)
	for _, link := range c.spec.Links {
		delete(fsys, link.Path)
	}
	return fsys, func() error { return nil }, nil
}

// openFailingStage stands in for a stage that could not be built.
func openFailingStage(loadedCase, runnerOptions) (fs.FS, func() error, error) {
	return nil, nil, errors.New("the stage could not be built")
}
