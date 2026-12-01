package codesignalcli

import (
	"sort"

	"github.com/lousy-agents/coach/internal/tstestutil"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// Two readers of tsconfig decide what a repository's TypeScript production code is: the project backend's sidecar lists
// the files its programs hold, and the file-local scan's source scope labels each file production, test_only or unknown.
// They are separate code, so they are held to one answer: for every repository below, the non-test files the sidecar
// lists are exactly the files source scope labels production (#628). The model holds every source it read; the roots'
// unlisted paths are the ones no opened project lists.
var _ = Describe("the project backend and source scope read tsconfig to the same answer (#628)", Label("ts-project-backend"), func() {
	BeforeEach(skipWithoutRealTypeScriptCompiler)

	DescribeTable("the non-test files the sidecar lists are the files source scope labels production",
		func(repository parityRepository) {
			repo, head := commitParityRepository(repository)
			installRealTypescriptCompilerAt(repo)

			listed := sidecarListedProductionFiles(repo, head)
			labelled := sourceScopeProductionFiles(repo, head, repository.files)

			Expect(listed).To(Equal(labelled), "the two readers of tsconfig disagree about which files are production")
			Expect(listed).To(Equal(repository.production), "and both differ from the hand-written expectation")
		}, parityEntries())
})

type parityRepository struct {
	name       string
	files      map[string]string
	production []string
}

func parityEntries() []TableEntry {
	var entries []TableEntry
	for _, fixture := range tstestutil.SourceScopeFixtures() {
		entries = append(entries, Entry("#281 row: "+fixture.Name, fixtureRepository(fixture)))
	}
	for _, scaffold := range parityScaffolds {
		entries = append(entries, Entry("create-vite "+scaffold.template, parityRepository{scaffold.template, scaffoldProject(scaffold.template), scaffold.production}))
	}
	return entries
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
	return parityRepository{fixture.Name, files, production}
}

var parityScaffolds = []struct {
	template   string
	production []string
}{
	{"react-ts", []string{"src/App.tsx", "src/main.tsx", "vite.config.ts"}},
	{"react-compiler-ts", []string{"src/App.tsx", "src/main.tsx", "vite.config.ts"}},
	{"vanilla-ts", []string{"src/counter.ts", "src/main.ts"}},
}
