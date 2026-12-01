package configauthoring

import (
	"reflect"
	"testing"

	"github.com/lousy-agents/coach/internal/codesignalcli/projectconfig"
)

func TestReadCoverageSourcesWithoutARepositoryReadsNothing(t *testing.T) {
	read := func(string) (SourceReport, error) {
		t.Fatal("the reader must not be called without a repository")
		return SourceReport{}, nil
	}

	got := readCoverageSources(read, "", []string{"app"})

	if got.undetermined != "no repository was given" {
		t.Fatalf("no repository is undetermined with that reason, got %q", got.undetermined)
	}
}

func TestReadCoverageSourcesListsOnlyTypeScriptFirstPartyUnderTheSelectedRoots(t *testing.T) {
	read := func(string) (SourceReport, error) {
		return SourceReport{
			Paths:    []string{"app/helper.go", "app/README.md", "app/page.tsx", "web/w.ts"},
			Compiler: CompilerReadiness{Passed: true},
		}, nil
	}

	got := readCoverageSources(read, "/repository", []string{"app"})

	if want := []string{"app/page.tsx"}; !reflect.DeepEqual(got.files, want) {
		t.Fatalf("a Go file, a Markdown file and a source outside the selected root are not listed: got %v, want %v", got.files, want)
	}
}

func TestMatchingSourceFilesListsAFileNamedByAPrefixOnceAndNotAFileWithALongerName(t *testing.T) {
	files := []string{"app/page.tsx", "app/page.tsx.bak"}

	got := matchingSourceFiles(projectconfigLayerWithPrefixes("app/page.tsx"), files)

	if want := []string{"app/page.tsx"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("a prefix that names a file lists that file, not a file with a longer name: got %v, want %v", got, want)
	}
}

func TestMatchingSourceFilesListsEachFileOnceWhenTwoPrefixesCoverIt(t *testing.T) {
	files := []string{"app/nested/x.ts", "app/a.ts"}

	got := matchingSourceFiles(projectconfigLayerWithPrefixes("app", "app/nested"), files)

	if want := []string{"app/nested/x.ts", "app/a.ts"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("each file is listed once, in the order given: got %v, want %v", got, want)
	}
}

func projectconfigLayerWithPrefixes(prefixes ...string) projectconfig.Layer {
	return projectconfig.Layer{Name: "app", Prefixes: prefixes}
}
