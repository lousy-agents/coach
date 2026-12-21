package conformance

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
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
	return runnerOptions{linksSupported: true, nonUTF8Names: nonUTF8NamesHere(), posixNames: posixNamesHere(), tempDir: GinkgoT().TempDir}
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

// uncheckedTreeReport is the report, as the runner encodes it, of a tree holding only CLAUDE.md, an agent file that
// this version of the library cannot check yet.
const uncheckedTreeReport = `{
  "spec_version": "0.5.0",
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
      "path": "CLAUDE.md",
      "incomplete": true,
      "detail": {
        "reason": "checks_not_implemented"
      }
    }
  ],
  "facts": {
    "agent_files": [
      "CLAUDE.md"
    ],
    "file_count": 1,
    "apply_to": []
  },
  "inputs": {
    "ignore_sources": [
      "gitignore_files"
    ],
    "limits": {
      "max_depth": 10,
      "max_entries": 200000,
      "max_link_copies": 5000,
      "max_file_bytes": 1048576,
      "max_edges": 256,
      "max_ignore_bytes": 4194304,
      "max_apply_to_bytes": 1048576
    },
    "link_facts": true,
    "overlay": false
  }
}
`

// emptyTreeReport is the report, as the runner encodes it, of an empty tree.
const emptyTreeReport = `{
  "spec_version": "0.5.0",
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
    "agent_files": [],
    "file_count": 0,
    "apply_to": []
  },
  "inputs": {
    "ignore_sources": [
      "gitignore_files"
    ],
    "limits": {
      "max_depth": 10,
      "max_entries": 200000,
      "max_link_copies": 5000,
      "max_file_bytes": 1048576,
      "max_edges": 256,
      "max_ignore_bytes": 4194304,
      "max_apply_to_bytes": 1048576
    },
    "link_facts": true,
    "overlay": false
  }
}
`

// walkedTreeReport is the report, as the runner encodes it, of a tree whose walk admitted files and met notices, in
// that order, under the default limits, without the list of files. The planted trees' only agent files are named
// CLAUDE.md or AGENTS.md. Specs build it while Ginkgo builds its tree, before any assertion may run,
// so an encoding error panics.
func walkedTreeReport(files []string, notices ...doctor.Notice) string {
	causes := incompleteCauses(notices)
	report := doctor.Report{
		SpecVersion: "0.5.0", Tool: doctor.Tool{Name: "doctor", Version: "0.1.0"},
		Complete: len(causes) == 0, IncompleteCauses: causes,
		Scope:    doctor.Scope{Mode: doctor.ScopeFull, Paths: []string{}, RulesSkipped: []string{}},
		Findings: []doctor.Finding{}, Notices: append([]doctor.Notice{}, notices...), Facts: doctor.Facts{AgentFiles: plantedAgentFiles(files), FileCount: len(files), ApplyTo: []doctor.ApplyToFact{}},
		Inputs: doctor.Inputs{
			IgnoreSources: []string{"gitignore_files"},
			Limits:        doctor.Limits{MaxDepth: 10, MaxEntries: 200000, MaxLinkCopies: 5000, MaxFileBytes: 1048576, MaxEdges: 256, MaxIgnoreBytes: 4194304, MaxApplyToBytes: 1048576},
			LinkFacts:     true,
		},
	}
	body, err := encodeReport(report)
	if err != nil {
		panic(err)
	}
	return string(body)
}

func plantedAgentFiles(files []string) []string {
	agentFiles := []string{}
	for _, file := range files {
		if name := path.Base(file); name == "CLAUDE.md" || name == "AGENTS.md" {
			agentFiles = append(agentFiles, file)
		}
	}
	return agentFiles
}

// incompleteCauses counts the notices that mark a run incomplete, per code, sorted by code.
func incompleteCauses(notices []doctor.Notice) []doctor.IncompleteCause {
	counts := map[doctor.NoticeCode]int{}
	for _, notice := range notices {
		if notice.Incomplete {
			counts[notice.Code]++
		}
	}
	causes := []doctor.IncompleteCause{}
	for _, code := range slices.Sorted(maps.Keys(counts)) {
		causes = append(causes, doctor.IncompleteCause{Code: code, Count: counts[code]})
	}
	return causes
}

func uncheckedAt(file string) doctor.Notice {
	return doctor.Notice{Code: doctor.NoticeCheckFailed, Path: file, Incomplete: true,
		Detail: doctor.NoticeDetail{Reason: doctor.ReasonChecksNotImplemented}}
}

func outsideAt(link string) doctor.Notice {
	return doctor.Notice{Code: doctor.NoticeSymlinkOutsideRoot, Path: link,
		Detail: doctor.NoticeDetail{Reason: doctor.ReasonAboveRoot}}
}

// linkedTreeReport is the report of CLAUDE.md with an AGENTS.md link to it: the walk admits both, and each is an agent
// file no check reads yet.
var linkedTreeReport = walkedTreeReport([]string{"AGENTS.md", "CLAUDE.md"}, uncheckedAt("AGENTS.md"), uncheckedAt("CLAUDE.md"))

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
