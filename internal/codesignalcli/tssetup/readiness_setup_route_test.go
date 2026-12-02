package tssetup

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/lousy-agents/coach/internal/codesignalcli/internal/gitfixture"
	"github.com/lousy-agents/coach/internal/codesignalcli/policyref"
	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
)

func TestWithheldChoicesSummaryNamesEveryCandidateRuledOutWithItsReason(t *testing.T) {
	ambiguous := WithheldChoice{Kind: ChoiceProjectPackage, Reason: "manifest_context_ambiguous"}
	unverifiable := WithheldChoice{Kind: ChoiceProjectMise, Reason: "mise_unverifiable"}

	assertSummary(t, nil, "")
	assertSummary(t, []WithheldChoice{ambiguous}, "no compiler-setup choice is executable here: project_package (manifest_context_ambiguous).")
	assertSummary(t, []WithheldChoice{unverifiable, ambiguous}, "no compiler-setup choice is executable here: project_mise (mise_unverifiable), project_package (manifest_context_ambiguous).")
}

func assertSummary(t *testing.T, withheld []WithheldChoice, want string) {
	t.Helper()
	if got := WithheldChoicesSummary(withheld); got != want {
		t.Errorf("WithheldChoicesSummary(%d entries) = %q, want %q", len(withheld), got, want)
	}
}

func TestAStepNothingCanRunCarriesNoChoices(t *testing.T) {
	readiness := projectreadiness.Result{}
	readiness.Checks.PackageManager.Kind = "npm"
	action := projectreadiness.NextAction{Kind: projectreadiness.NextActionPrepareCompiler, Executable: true, Choices: []string{"npm"}}
	ambiguous := WithheldChoice{Kind: ChoiceProjectPackage, Reason: "manifest_context_ambiguous"}
	menu := Menu{Withheld: []WithheldChoice{ambiguous}}

	got := routedPrepareCompiler(action, readiness, menu, policyref.Ref{})

	if got.Executable || got.Choices != nil || got.Detail != "no compiler-setup choice is executable here: project_package (manifest_context_ambiguous)." {
		t.Errorf("routedPrepareCompiler() = %+v, want not executable, no choices (nil, not empty), and the reasons as the detail", got)
	}
}

func TestWithSetupRouteOfNoResultIsNoResult(t *testing.T) {
	if got := WithSetupRoute(nil, "", "", policyref.Ref{}); got != nil {
		t.Errorf("WithSetupRoute(nil) = %+v, want nil", got)
	}
}

func writePackageManifest(t *testing.T, repo, pkg string) {
	t.Helper()
	target := filepath.Join(repo, filepath.FromSlash(pkg), "package.json")
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte("{\"name\":\"pkg\",\"version\":\"1.0.0\"}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func repoWithTwoPackagesAndPolicy(t *testing.T, policyPath, policy string) (repo, revision string) {
	t.Helper()
	repo = gitfixture.Init(t)
	writePackageManifest(t, repo, "packages/a")
	writePackageManifest(t, repo, "packages/b")
	return repo, gitfixture.CommitFile(t, repo, policyPath, policy)
}

// A policy with no usable file on disk is read from the revision the readiness was computed for, so the menu is judged
// on the roots the readiness itself used (#1091).
func TestResolvedMenuReadsAPolicyThatIsGoneFromDiskFromTheRevisionTheReadinessReportsOn(t *testing.T) {
	repo, revision := repoWithTwoPackagesAndPolicy(t, "project.json", `{"schema_version":"1","roots":["packages/a","packages/b"]}`+"\n")
	if err := os.Remove(filepath.Join(repo, "project.json")); err != nil {
		t.Fatal(err)
	}
	readiness := *projectPackageOnlyReadiness()
	readiness.Revision = revision

	menu := ResolvedMenu(readiness, repo, policyref.Ref{})

	if !menuOffersChoice(menu, ChoiceProjectPackage) {
		t.Errorf("ResolvedMenu() = %+v, want project_package offered: the revision's policy resolves to one manifest context", menu)
	}
}

func TestResolvedMenuJudgesTheNamedPolicy(t *testing.T) {
	repo, _ := repoWithTwoPackagesAndPolicy(t, "two.json", `{"schema_version":"1","roots":["packages/a","packages/b"]}`+"\n")
	if err := os.WriteFile(filepath.Join(repo, "one.json"), []byte(`{"schema_version":"1","roots":["packages/a"]}`+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	readiness := *projectPackageOnlyReadiness()

	one := ResolvedMenu(readiness, repo, policyref.Named("one.json"))
	two := ResolvedMenu(readiness, repo, policyref.Named("two.json"))

	if !menuOffersChoice(one, ChoiceProjectPackage) || menuOffersChoice(two, ChoiceProjectPackage) {
		t.Errorf("ResolvedMenu(one.json) = %+v, ResolvedMenu(two.json) = %+v, want project_package offered for one root and withheld for two", one, two)
	}
}
