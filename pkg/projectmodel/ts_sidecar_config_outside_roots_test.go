package projectmodel

import (
	"context"
	"errors"
	"io/fs"
	"testing"
	"testing/fstest"
	"time"

	"github.com/lousy-agents/coach/internal/projectbridge"
)

type stubTSAnalyzer struct{ diagnostics []projectbridge.Diagnostic }

func (s stubTSAnalyzer) Analyze(context.Context, projectbridge.Request) (projectbridge.Response, error) {
	return projectbridge.Response{Coverage: projectbridge.Coverage{Phase: tsSidecarPhase, Diagnostics: s.diagnostics}}, nil
}

const noConfigDenial = "no tsconfig.json was discovered while .ts/.tsx sources were provided"

type noConfigCase struct {
	files fs.FS
	roots []string
	want  string
}

func TestNameTSConfigOutsideRootsChangesTheMessageOfTheNoConfigCauseOnly(t *testing.T) {
	for name, tc := range noConfigCases() {
		t.Run(name, func(t *testing.T) { checkNoConfigCause(t, tc) })
	}
}

func checkNoConfigCause(t *testing.T, tc noConfigCase) {
	other := projectbridge.Diagnostic{Code: "ts_file_budget", Message: "kept as it is"}
	analyzer := stubTSAnalyzer{diagnostics: []projectbridge.Diagnostic{{Code: diagTSNoProjectConfig, Message: noConfigDenial}, other}}

	model, err := buildTypeScriptModel(context.Background(), analyzer, tc.files, SnapshotMeta{}, TSSidecarOptions{Roots: tc.roots, Timeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}

	messages := messagesByCode(model.Coverage.Diagnostics)
	if messages[diagTSNoProjectConfig] != tc.want {
		t.Errorf("the no-config cause says %q, want %q", messages[diagTSNoProjectConfig], tc.want)
	}
	if messages["ts_file_budget"] != other.Message {
		t.Errorf("another cause says %q, want it unchanged", messages["ts_file_budget"])
	}
	if model.Coverage.Complete {
		t.Error("the verdict became complete")
	}
}

func noConfigCases() map[string]noConfigCase {
	return map[string]noConfigCase{
		"a tsconfig above the root": {
			files: fstest.MapFS{"tsconfig.json": {Data: []byte("{}")}},
			roots: []string{"src"},
			want:  "no tsconfig.json was discovered under the policy's roots (src), but a tsconfig.json exists outside them (tsconfig.json): add its directory (\".\") to the roots, or put a tsconfig.json under a root",
		},
		"the nearest and the farthest above a nested root": {
			files: fstest.MapFS{"tsconfig.json": {Data: []byte("{}")}, "a/tsconfig.json": {Data: []byte("{}")}},
			roots: []string{"a/b/c"},
			want:  "no tsconfig.json was discovered under the policy's roots (a/b/c), but tsconfig.json files exist outside them (a/tsconfig.json, tsconfig.json): add their directories (\"a\", \".\") to the roots, or put a tsconfig.json under a root",
		},
		"two roots sharing one tsconfig above them name it once": {
			files: fstest.MapFS{"tsconfig.json": {Data: []byte("{}")}},
			roots: []string{"b", "a"},
			want:  "no tsconfig.json was discovered under the policy's roots (a, b), but a tsconfig.json exists outside them (tsconfig.json): add its directory (\".\") to the roots, or put a tsconfig.json under a root",
		},
		"tsconfig files above separate roots are named once each, in path order": {
			files: fstest.MapFS{"tsconfig.json": {Data: []byte("{}")}, "a/tsconfig.json": {Data: []byte("{}")}, "z/tsconfig.json": {Data: []byte("{}")}},
			roots: []string{"z/q", "a/q"},
			want:  "no tsconfig.json was discovered under the policy's roots (a/q, z/q), but tsconfig.json files exist outside them (a/tsconfig.json, tsconfig.json, z/tsconfig.json): add their directories (\"a\", \".\", \"z\") to the roots, or put a tsconfig.json under a root",
		},
		"a directory named tsconfig.json is not a tsconfig": {
			files: fstest.MapFS{"tsconfig.json/inner.json": {Data: []byte("{}")}},
			roots: []string{"src"},
			want:  noConfigDenial,
		},
		"a tsconfig beside the root, not above it": {
			files: fstest.MapFS{"lib/tsconfig.json": {Data: []byte("{}")}},
			roots: []string{"src"},
			want:  "no tsconfig.json was discovered under the policy's roots (src), but a tsconfig.json exists outside them (lib/tsconfig.json): add its directory (\"lib\") to the roots, or put a tsconfig.json under a root",
		},
		"a tsconfig in a directory whose name starts like the root's is outside it": {
			files: fstest.MapFS{"src2/tsconfig.json": {Data: []byte("{}")}},
			roots: []string{"src"},
			want:  "no tsconfig.json was discovered under the policy's roots (src), but a tsconfig.json exists outside them (src2/tsconfig.json): add its directory (\"src2\") to the roots, or put a tsconfig.json under a root",
		},
		"a tsconfig under node_modules or .git is not the repository's": {
			files: fstest.MapFS{"node_modules/pkg/tsconfig.json": {Data: []byte("{}")}, ".git/x/tsconfig.json": {Data: []byte("{}")}},
			roots: []string{"src"},
			want:  noConfigDenial,
		},
		"a symlink named tsconfig.json is not a tsconfig": {
			files: fstest.MapFS{"lib/tsconfig.json": {Data: []byte("../x.json"), Mode: fs.ModeSymlink}},
			roots: []string{"src"},
			want:  noConfigDenial,
		},
		"tsconfig files are named in string order of their paths, not in the order of their directories": {
			files: fstest.MapFS{"a/tsconfig.json": {Data: []byte("{}")}, "a.b/tsconfig.json": {Data: []byte("{}")}},
			roots: []string{"src"},
			want:  "no tsconfig.json was discovered under the policy's roots (src), but tsconfig.json files exist outside them (a.b/tsconfig.json, a/tsconfig.json): add their directories (\"a.b\", \"a\") to the roots, or put a tsconfig.json under a root",
		},
		"a directory that cannot be read does not stop the search": {
			files: unreadableDirectory{fstest.MapFS{"bad/x.txt": {Data: []byte("x")}, "zz/tsconfig.json": {Data: []byte("{}")}}},
			roots: []string{"src"},
			want:  "no tsconfig.json was discovered under the policy's roots (src), but a tsconfig.json exists outside them (zz/tsconfig.json): add its directory (\"zz\") to the roots, or put a tsconfig.json under a root",
		},
		"six tsconfig files outside the roots are named five and one more": {
			files: fstest.MapFS{"d1/tsconfig.json": {Data: []byte("{}")}, "d2/tsconfig.json": {Data: []byte("{}")}, "d3/tsconfig.json": {Data: []byte("{}")}, "d4/tsconfig.json": {Data: []byte("{}")}, "d5/tsconfig.json": {Data: []byte("{}")}, "d6/tsconfig.json": {Data: []byte("{}")}},
			roots: []string{"src"},
			want:  "no tsconfig.json was discovered under the policy's roots (src), but tsconfig.json files exist outside them (d1/tsconfig.json, d2/tsconfig.json, d3/tsconfig.json, d4/tsconfig.json, d5/tsconfig.json and 1 more): add their directories (\"d1\", \"d2\", \"d3\", \"d4\", \"d5\" and 1 more) to the roots, or put a tsconfig.json under a root",
		},
		"seven tsconfig files outside the roots are named five and counted": {
			files: sevenTSConfigs(),
			roots: []string{"src"},
			want:  "no tsconfig.json was discovered under the policy's roots (src), but tsconfig.json files exist outside them (d1/tsconfig.json, d2/tsconfig.json, d3/tsconfig.json, d4/tsconfig.json, d5/tsconfig.json and 2 more): add their directories (\"d1\", \"d2\", \"d3\", \"d4\", \"d5\" and 2 more) to the roots, or put a tsconfig.json under a root",
		},
		"a tsconfig below the root is the sidecar's to find": {
			files: fstest.MapFS{"src/tsconfig.json": {Data: []byte("{}")}},
			roots: []string{"src"},
			want:  noConfigDenial,
		},
		"the roots are the whole repository": {
			files: fstest.MapFS{"tsconfig.json": {Data: []byte("{}")}},
			roots: nil,
			want:  noConfigDenial,
		},
		"the root is the repository root": {
			files: fstest.MapFS{"tsconfig.json": {Data: []byte("{}")}},
			roots: []string{"."},
			want:  noConfigDenial,
		},
	}
}

type unreadableDirectory struct{ fstest.MapFS }

func (u unreadableDirectory) ReadDir(name string) ([]fs.DirEntry, error) {
	if name == "bad" {
		return nil, errors.New("permission denied")
	}
	return u.MapFS.ReadDir(name)
}

func sevenTSConfigs() fstest.MapFS {
	files := fstest.MapFS{}
	for _, dir := range []string{"d1", "d2", "d3", "d4", "d5", "d6", "d7"} {
		files[dir+"/tsconfig.json"] = &fstest.MapFile{Data: []byte("{}")}
	}
	return files
}

func messagesByCode(diagnostics []Diagnostic) map[string]string {
	messages := map[string]string{}
	for _, diagnostic := range diagnostics {
		messages[diagnostic.Code] = diagnostic.Message
	}
	return messages
}

// unreadableSnapshot fails the test on the first read of the repository.
type unreadableSnapshot struct{ t *testing.T }

func (u unreadableSnapshot) Open(name string) (fs.File, error) {
	u.t.Helper()
	u.t.Errorf("the snapshot was read (%q) though the model holds no cause to rename", name)
	return nil, fs.ErrNotExist
}

func TestNameTSConfigOutsideRootsReadsNothingWhenThereIsNoNoConfigCause(t *testing.T) {
	for name, diagnostics := range noCauseModels() {
		t.Run(name, func(t *testing.T) { checkNothingRead(t, diagnostics) })
	}
}

func noCauseModels() map[string][]Diagnostic {
	return map[string][]Diagnostic{
		"no diagnostic":             nil,
		"only another diagnostic":   {{Code: "ts_file_budget", Message: "kept as it is"}},
		"a project with no sources": {{Code: "project_roots_empty", Message: "kept as it is"}},
	}
}

func checkNothingRead(t *testing.T, diagnostics []Diagnostic) {
	model := Model{Coverage: Coverage{Diagnostics: diagnostics}}

	got := nameTSConfigOutsideRoots(model, unreadableSnapshot{t}, []string{"src"})

	if len(got.Coverage.Diagnostics) != len(diagnostics) {
		t.Errorf("the model changed: %+v", got.Coverage.Diagnostics)
	}
}
