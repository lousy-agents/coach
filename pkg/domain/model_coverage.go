package domain

import (
	"sort"
)

// Coverage reports how completely a Model's facts were collected for a
// Snapshot, separate from and never referencing pkg/codesignal's own
// coverage/diagnostic types -- this is a project-model-native contract.
//
// Counts and Budgets are Go maps, but encoding/json sorts map keys
// alphabetically on marshal, so their JSON key order is deterministic
// regardless of insertion order; see acceptance_test.go for the test that
// pins this behavior.
type Coverage struct {
	Phase       string         `json:"phase"`
	Complete    bool           `json:"complete"`
	Counts      map[string]int `json:"counts,omitempty"`
	Budgets     map[string]int `json:"budgets,omitempty"`
	Diagnostics []Diagnostic   `json:"diagnostics,omitempty"`
}

// Diagnostic is a single project-analysis failure or limitation
// encountered while building a Model (e.g. an unresolved import).
type Diagnostic struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Path    string `json:"path,omitempty"`
}

// DiagBackendUnavailable must stay byte-identical to the
// "project_backend_unavailable" string embedded in
// internal/codesignalcli.ProjectBackendUnavailableError's message.
const DiagBackendUnavailable = "project_backend_unavailable"

// DiagRootScopeIncomplete marks a TypeScript root whose analyzed set does
// not cover every candidate file.
const DiagRootScopeIncomplete = "project_root_scope_incomplete"

// DiagRootSourcesUnlisted marks a TypeScript root with first-party sources that no tsconfig read in the scan lists. The
// model that carries it is incomplete.
const DiagRootSourcesUnlisted = "project_root_sources_unlisted"

// DiagSourcesListedNotAnalysed marks a TypeScript root whose projects list JavaScript-family files. Coach analyses
// TypeScript only, so each is a first-party source that no rule read, and the model that carries the cause is
// incomplete. Coverage.Counts holds one listed_<extension>_files key per extension, such as listed_js_files.
const DiagSourcesListedNotAnalysed = "project_sources_listed_not_analysed"

// ListedJavaScriptRemedy is the sentence that ends the message of DiagSourcesListedNotAnalysed. It starts with narrowing
// the policy's roots, which helps only where a tsconfig.json under the narrowed root does not list the files; the
// tsconfig.json that lists them is the build's, and an edit there can change the build. A policy's layers play no part in
// the cause.
const ListedJavaScriptRemedy = "To clear it, narrow the policy's roots to a directory with its own tsconfig.json that does not list them. Otherwise, stop your build's tsconfig from listing them, by an include of the TypeScript files, an exclude of the JavaScript ones, or allowJs off if the JavaScript does not need checking. Check first whether that file is used by your build (for example by tsc -b or your bundler), because an edit there can change or break the build: with allowJs off, a TypeScript file that imports the JavaScript can fail to compile. Without --worktree, Coach reads tsconfig files from the committed HEAD, so an uncommitted tsconfig edit leaves this cause unchanged: commit the change and rerun, or rerun with --worktree, which reads uncommitted edits. A directory whose tsconfig.json must keep listing JavaScript has no other route to complete coverage today except scanning without --fail-on-incomplete-coverage."

// ImportedJavaScriptRemedy ends the message of DiagSourcesListedNotAnalysed for a root that holds JavaScript an import reached.
// An include or an exclude in a tsconfig.json changes what it lists, and a file an import reaches stays in the program, so the
// routes here are the ones that take the file out of what Coach claims to cover.
const ImportedJavaScriptRemedy = "To clear it, narrow the policy's roots to the directories you want covered, or convert the file to TypeScript. Narrowing clears this cause only where a tsconfig.json sits under the narrowed root; without one the scan reports ts_no_project_config instead. Files outside the roots are not analysed, and where a layer policy applies, imports that leave the roots are reported as not evaluated: narrowing does not make Coach check that code. Turning allowJs off in the tsconfig.json that reaches the file (and checkJs with it, if it is set: checkJs with allowJs false is an error (TS5052), and checkJs with allowJs absent turns allowJs on, so the file stays in the program) is a change to your build: a TypeScript file that imports the JavaScript then fails to compile under noImplicitAny (TS7016) unless you add a declaration file for it, and tsc stops copying the JavaScript into outDir, so the build output loses it unless something else copies it. Check first whether that tsconfig.json drives your build (for example tsc -b or your bundler). An include or an exclude changes what a tsconfig.json lists, not what the program holds, so it does not clear this cause for a file that a TypeScript file imports. Without --worktree, Coach reads tsconfig files from the committed HEAD, so commit the change and rerun, or rerun with --worktree."

// DiagTestSourcesListedNotAnalysed is informational: under --scope production, JavaScript test files that a project
// lists are outside the scan, and --scope all would count them as DiagSourcesListedNotAnalysed. It never changes
// `complete`. The count is the CountTestSourcesListedNotAnalysed key of Coverage.Counts.
const (
	DiagTestSourcesListedNotAnalysed  = "project_test_sources_listed_not_analysed"
	CountTestSourcesListedNotAnalysed = "test_sources_listed_not_analysed"
)

// DiagLayerSourcesUnlisted marks a policy layer that contains TypeScript sources that no tsconfig read in the scan
// lists, so the layer rules did not read them.
const DiagLayerSourcesUnlisted = "project_layer_sources_unlisted"

// DiagTSConfigSymlinkNotFollowed: a tsconfig's extends resolves through a path the revision records as a symbolic link,
// which Coach does not follow, so the configuration it extends was not read.
const DiagTSConfigSymlinkNotFollowed = "ts_config_symlink_not_followed"

// DiagTestSourcesUnlisted is informational: under --scope production, test files that no source resolver lists are
// outside the scan, and --scope all would count them. It never changes `complete`. The counts are the
// CountTestSourcesSeen and CountTestSourcesUnlisted keys of Coverage.Counts. Neither names a resolver.
const DiagTestSourcesUnlisted = "project_test_sources_unlisted"

// CountTestSourcesSeen is the test files under the declared roots; CountTestSourcesUnlisted is those among them that no
// source resolver lists.
const (
	CountTestSourcesSeen     = "test_sources_seen"
	CountTestSourcesUnlisted = "test_sources_unlisted"
)

func CanonicalCoverage(in Coverage) Coverage {
	if len(in.Diagnostics) == 0 {
		return in
	}
	out := in
	diagnostics := append([]Diagnostic(nil), in.Diagnostics...)
	for i := range diagnostics {
		if diagnostics[i].Message == "" {
			diagnostics[i].Message = DefaultDiagnosticMessage(diagnostics[i].Code)
		}
	}
	sort.SliceStable(diagnostics, func(i, j int) bool {
		if diagnostics[i].Code != diagnostics[j].Code {
			return diagnostics[i].Code < diagnostics[j].Code
		}
		if diagnostics[i].Path != diagnostics[j].Path {
			return diagnostics[i].Path < diagnostics[j].Path
		}
		return diagnostics[i].Message < diagnostics[j].Message
	})
	out.Diagnostics = diagnostics
	return out
}
