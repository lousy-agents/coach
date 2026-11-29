package projectmodel

import (
	"errors"
	"strings"
	"testing"
	"testing/fstest"
)

type goLayerCauseDiagnosticsCase struct {
	name         string
	cause        goLayerCause
	base         []Diagnostic
	unclassified bool
	want         []string
}

func (c goLayerCauseDiagnosticsCase) run(t *testing.T) {
	expectDiagnosticCodes(t, c.cause.diagnostics(c.base, serviceLayer, c.unclassified), c.want)
}

func TestGoLayerCauseDiagnostics(t *testing.T) {
	tests := []goLayerCauseDiagnosticsCase{
		{"an applied layer adds nothing", goLayerApplied, nil, false, nil},
		{"an applied layer with a node that has no source position is ambiguous", goLayerApplied, nil, true, []string{DiagLayerBypassAmbiguousLayer}},
		{"an applied layer does not repeat an ambiguous code already raised", goLayerApplied, []Diagnostic{{Code: DiagLayerBypassAmbiguousLayer}}, true, []string{DiagLayerBypassAmbiguousLayer}},
		{"an unmatched layer names the layer alone", goLayerUnmatched, nil, false, []string{DiagLayerBypassRequiredLayerUnmatched}},
		{"a layer without a function is ambiguous alone", goLayerWithoutFunction, nil, false, []string{DiagLayerBypassAmbiguousLayer}},
		{"a root that failed to load adds nothing, its own diagnostic says why", goLayerRootFailedToLoad, nil, false, nil},
		{"a root that failed to load keeps the diagnostics it was given", goLayerRootFailedToLoad, []Diagnostic{{Code: DiagLayerBypassSourceLoadFailed}}, false, []string{DiagLayerBypassSourceLoadFailed}},
	}
	for _, test := range tests {
		t.Run(test.name, test.run)
	}
}

type goLayerCauseOfCase struct {
	name          string
	opts          LayerBypassOptions
	nodes         map[string]bool
	anyRootFailed bool
	want          goLayerCause
}

func (c goLayerCauseOfCase) run(t *testing.T) {
	snapshot := fstest.MapFS{"pkg/service/types.go": {Data: []byte("package service\n")}}
	if got := goLayerCauseOf(snapshot, c.opts, c.nodes, c.anyRootFailed); got != c.want {
		t.Fatalf("goLayerCauseOf() = %q, want %q", got, c.want)
	}
}

func TestGoLayerCauseOf(t *testing.T) {
	nodes := map[string]bool{"pkg/service.F": true}
	tests := []goLayerCauseOfCase{
		{"a layer with a function is applied", LayerBypassOptions{RequiredLayer: serviceLayer}, nodes, false, goLayerApplied},
		{"a layer with a function is applied although another root failed", LayerBypassOptions{RequiredLayer: serviceLayer}, nodes, true, goLayerApplied},
		{"a layer without prefixes is unmatched", LayerBypassOptions{}, nodes, false, goLayerUnmatched},
		{"a layer with nothing under its prefixes is unmatched", LayerBypassOptions{RequiredLayer: BypassLayer{Name: "service", Prefixes: []string{"pkg/none"}}}, nil, false, goLayerUnmatched},
		{"a layer with nothing under its prefixes is unmatched although a root failed", LayerBypassOptions{RequiredLayer: BypassLayer{Name: "service", Prefixes: []string{"pkg/none"}}}, nil, true, goLayerUnmatched},
		{"a package without a function is a layer without a function", LayerBypassOptions{RequiredLayer: serviceLayer}, nil, false, goLayerWithoutFunction},
		{"a package under the layer in a snapshot with a failed root may hold the layer's functions", LayerBypassOptions{RequiredLayer: serviceLayer}, nil, true, goLayerRootFailedToLoad},
	}
	for _, test := range tests {
		t.Run(test.name, test.run)
	}
}

type failedRootCase struct {
	name  string
	roots []loadedGoRoot
	want  bool
}

func (c failedRootCase) run(t *testing.T) {
	if got := (&loadedGoSnapshot{roots: c.roots}).hasFailedRoot(); got != c.want {
		t.Fatalf("hasFailedRoot() = %v, want %v", got, c.want)
	}
}

func TestLoadedGoSnapshotKnowsWhetherAnyRootFailedToLoad(t *testing.T) {
	failed := errors.New("load failed")
	tests := []failedRootCase{
		{"no roots", nil, false},
		{"every root loaded", []loadedGoRoot{{}, {}}, false},
		{"the last root failed", []loadedGoRoot{{}, {loadErr: failed}}, true},
		{"the first root failed", []loadedGoRoot{{loadErr: failed}, {}}, true},
	}
	for _, test := range tests {
		t.Run(test.name, test.run)
	}
}

type loadFailureMessageCase struct {
	name     string
	err      string
	contains []string
	excludes []string
}

func (c loadFailureMessageCase) run(t *testing.T) {
	got := loadFailureMessage(errors.New(c.err), "/tmp/snap")
	if strings.HasSuffix(got, "\n") {
		t.Errorf("message %q ends in a newline", got)
	}
	expectMentions(t, got, c.contains, true)
	expectMentions(t, got, c.excludes, false)
}

func expectMentions(t *testing.T, message string, parts []string, want bool) {
	t.Helper()
	for _, part := range parts {
		if strings.Contains(message, part) != want {
			t.Errorf("message %q: mentions %q = %v, want %v", message, part, !want, want)
		}
	}
}

func TestLoadFailureMessage(t *testing.T) {
	tests := []loadFailureMessageCase{
		{"a missing go names the toolchain, the remedy and go's own words", `err: go command required, not found: exec: "go": executable file not found in $PATH: stderr: `, []string{"Go toolchain", "PATH", "install Go", `exec: "go": executable file not found`}, nil},
		{"a missing compiler is not a missing Go toolchain", `exec: "gcc": executable file not found in $PATH`, []string{`exec: "gcc"`}, []string{"Go toolchain"}},
		{"a go older than go.mod requires keeps go's own message", "exit status 1: stderr: go: go.mod requires go >= 1.99 (running go 1.27.4; GOTOOLCHAIN=local)", []string{"go.mod requires go >= 1.99"}, []string{"Go toolchain"}},
		{"a go.mod newer than go names both versions and the remedy and keeps go's own words", "exit status 1: stderr: go: go.mod requires go >= 1.99 (running go 1.27.4; GOTOOLCHAIN=local)\n", []string{"go.mod requires Go 1.99 or later but the Go toolchain on PATH is 1.27.4", "install Go 1.99 or later or put it first on PATH, then re-run", "Coach does not download a toolchain", "go.mod requires go >= 1.99 (running go 1.27.4; GOTOOLCHAIN=local)"}, nil},
		{"a go.mod newer than go without the running version still names the remedy", "go: go.mod requires go >= 1.99.1", []string{"go.mod requires Go 1.99.1 or later", "install Go 1.99.1 or later or put it first on PATH, then re-run"}, []string{"is 1."}},
		{"an unrelated build error stays raw", "exit status 1: stderr: pkg/a.go:3:1: syntax error\n", []string{"pkg/a.go:3:1: syntax error"}, []string{"Go toolchain", "install Go", "Coach does not download"}},
		{"a trailing newline is trimmed", "pkg/a.go:3:1: bad\n\n", []string{"pkg/a.go:3:1: bad"}, nil},
		{"the snapshot's temporary directory is stripped", "/tmp/snap/pkg/a.go:1:1: bad", []string{"pkg/a.go:1:1: bad"}, []string{"/tmp/snap"}},
	}
	for _, test := range tests {
		t.Run(test.name, test.run)
	}
}
