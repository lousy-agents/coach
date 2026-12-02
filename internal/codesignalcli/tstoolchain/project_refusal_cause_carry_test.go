//go:build unix

package tstoolchain

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
)

func TestTheCauseOfARefusalIsCarriedFromTheRootToTheSummaryAndToItsWording(t *testing.T) {
	_, repo, _ := containmentFixture(t)
	compiler := filepath.Join(repo, "node_modules", "typescript")
	fillWithFiles(t, compiler, maxContainmentEntries+1)
	if err := os.WriteFile(filepath.Join(repo, "package.json"), []byte(`{"devDependencies":{"typescript":"5.9.3"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	outcome := resolveProjectRoot(repo, ".")
	var summary projectRootSummary

	summary.absorbUnreadableFile(outcome)

	want := ProjectRefusal{Path: "node_modules/typescript", Cause: projectreadiness.RefusalCauseTooManyFiles}
	if len(summary.refusals) != 1 || summary.refusals[0] != want {
		t.Fatalf("refusals = %+v, want %+v", summary.refusals, want)
	}
	reason := manifestReasonOf(compilerAggregate{project: projectOriginContext{refusal: summary.refusal}})
	if reason.cause != projectreadiness.RefusalCauseTooManyFiles || reason.lead() != "the compiler under node_modules/typescript holds more files than Coach checks" {
		t.Fatalf("manifest reason = %+v (%q), want the cause kept and worded as its own", reason, reason.lead())
	}
}

func TestADirectoryThatIsALinkOutIsFoundAsALinkThatLeaves(t *testing.T) {
	repoReal, repo, outside := containmentFixture(t)
	mustSymlink(t, outside, filepath.Join(repo, "compiler"))

	got := linkLeavingRepository(repoReal, filepath.Join(repo, "compiler"))

	if got.cause != projectreadiness.RefusalCauseLeavesRepository || got.path != filepath.Join(repo, "compiler") {
		t.Fatalf("finding = %+v, want a link that leaves, named by the directory", got)
	}
}

func TestADirectoryThatCannotBeResolvedIsFoundAsUnreadable(t *testing.T) {
	repoReal, repo, _ := containmentFixture(t)
	first, second := filepath.Join(repo, "loop-a"), filepath.Join(repo, "loop-b")
	mustSymlink(t, second, first)
	mustSymlink(t, first, second)

	if got := linkLeavingRepository(repoReal, first).cause; got != projectreadiness.RefusalCauseUnreadable {
		t.Fatalf("cause = %q, want %q", got, projectreadiness.RefusalCauseUnreadable)
	}
}
