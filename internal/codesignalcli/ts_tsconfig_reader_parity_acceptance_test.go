package codesignalcli

import (
	"slices"
	"sort"

	"github.com/lousy-agents/coach/internal/tstestutil"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// Two readers of tsconfig decide what a repository's TypeScript production code is: the project backend's sidecar lists
// the files its programs hold, and the file-local scan's source scope labels each file production, test_only or unknown.
// They are separate code, so they are held to one answer. With the roots ["."], the non-test files the sidecar lists are
// exactly the files source scope labels production (#628). With any other root they are not yet the same set: source scope
// is not given the roots and reads every tsconfig.json, so it can label more files production than the sidecar lists
// (#1087). The rows with another root name that difference as expected, so a green spec is never read as the readers
// agreeing everywhere, and they hold the direction: source scope never labels a file the sidecar lists as anything but
// production. The model holds every source it read; the roots' unlisted paths are the ones no opened project lists.
var _ = Describe("the project backend and source scope read tsconfig to the same answer (#628)", Label("ts-project-backend"), func() {
	BeforeEach(skipWithoutRealTypeScriptCompiler)

	DescribeTable("the non-test files the sidecar lists are the files source scope labels production",
		func(repository parityRepository) {
			repo, head := commitParityRepository(repository)
			installRealTypescriptCompilerAt(repo)

			listed := sidecarListedProductionFiles(repo, head, repository.roots)
			labelled := sourceScopeProductionFiles(repo, head, repository.files)

			Expect(listed).To(Equal(repository.listed), "the sidecar lists other files than the hand-written expectation")
			Expect(labelled).To(Equal(repository.labelled), "source scope labels other files production than the hand-written expectation")
			Expect(labelled).To(ContainElements(listed), "source scope must never label a file the sidecar lists as anything but production")
		}, parityEntries())

	DescribeTable("with the roots [\".\"] the two readers agree exactly",
		func(repository parityRepository) {
			Expect(repository.roots).To(Equal([]string{"."}))
			Expect(repository.labelled).To(Equal(repository.listed))
		}, parityEntriesOf(parityRowsAtTheRepositoryRoot()))
})

// parityRepository is a repository, the roots the sidecar scans, and the hand-written files each reader is expected to
// call production: listed is the non-test files the sidecar lists, labelled those source scope labels production.
type parityRepository struct {
	name     string
	files    map[string]string
	roots    []string
	listed   []string
	labelled []string
}

func parityEntries() []TableEntry {
	return parityEntriesOf(slices.Concat(parityRowsAtTheRepositoryRoot(), parityRowsWithAnotherRoot(), parityRowsWithKnownDifferences()))
}

func parityEntriesOf(rows []parityRepository) []TableEntry {
	entries := make([]TableEntry, 0, len(rows))
	for _, repository := range rows {
		entries = append(entries, Entry(repository.name, repository))
	}
	return entries
}

func parityRowsAtTheRepositoryRoot() []parityRepository {
	var rows []parityRepository
	for _, fixture := range tstestutil.SourceScopeFixtures() {
		rows = append(rows, fixtureRepository(fixture))
	}
	for _, scaffold := range parityScaffolds {
		rows = append(rows, parityRepository{"create-vite " + scaffold.template, scaffoldProject(scaffold.template), []string{"."}, scaffold.production, scaffold.production})
	}
	return rows
}

func fixtureRepository(fixture tstestutil.SourceScopeFixture) parityRepository {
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
	return parityRepository{"#281 row: " + fixture.Name, files, []string{"."}, production, production}
}

var parityScaffolds = []struct {
	template   string
	production []string
}{
	{"react-ts", []string{"src/App.tsx", "src/main.tsx", "vite.config.ts"}},
	{"react-compiler-ts", []string{"src/App.tsx", "src/main.tsx", "vite.config.ts"}},
	{"vanilla-ts", []string{"src/counter.ts", "src/main.ts"}},
}
