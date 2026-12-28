package latency_test

import (
	"path/filepath"
	"slices"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// timedCall is a use of doctor that has a budget, under the name by which the checks and accepted-slowdowns.json know it.
type timedCall struct {
	name    string
	allowed budget
	on      func(repositories) func() error
	// scan is what on times, for the scans of 50,000 entries alone.
	scan call
}

// repositories is a folder that holds each made repository in a folder of its own.
type repositories string

const (
	smallFolder  = "300-entries"
	mediumFolder = "5000-entries"
	linkedFolder = "5000-entries-linked"
	largeFolder  = "50000-entries"
)

func (r repositories) folder(name string) string { return filepath.Join(string(r), name) }

func newRepositories() repositories {
	GinkgoHelper()
	all := repositories(GinkgoT().TempDir())
	Expect(madeRepository(smallRepository).writeTo(all.folder(smallFolder))).To(Succeed())
	Expect(madeRepository(mediumRepository).writeTo(all.folder(mediumFolder))).To(Succeed())
	Expect(linkedRepository().writeTo(all.folder(linkedFolder))).To(Succeed())
	Expect(madeRepository(largeRepository).writeTo(all.folder(largeFolder))).To(Succeed())
	for _, shape := range largeShapes {
		Expect(shape.made().writeTo(all.folder(shape.folder))).To(Succeed())
	}
	return all
}

// pendingEditOn is the file's edit of the repository in dir. In a CLAUDE.md it has to find the broken import that it adds.
func (e editedFile) pendingEditOn(dir string) call {
	GinkgoHelper()
	edit := pendingEdit(e.path, e.contentOnDisk(dir)).checking(e.path)
	if strings.HasSuffix(e.path, "CLAUDE.md") {
		return edit.finding(goneFile)
	}
	return edit
}

func pendingEdits() []timedCall {
	var calls []timedCall
	for _, file := range editedFiles {
		calls = append(calls, timedCall{name: "a pending edit of " + file.kind, allowed: editBudget, on: func(all repositories) func() error {
			dir := all.folder(mediumFolder)
			return file.pendingEditOn(dir).timedOnDisk(dir)
		}})
	}
	return calls
}

func changedFiles() []timedCall {
	var calls []timedCall
	for _, file := range editedFiles {
		calls = append(calls, timedCall{name: "a changed file, " + file.kind, allowed: editBudget, on: func(all repositories) func() error {
			return changedFile(file.path).checking(file.path).timedOnDisk(all.folder(mediumFolder))
		}})
	}
	return calls
}

func fullScans() []timedCall {
	onDisk := func(folder string, entries int) func(repositories) func() error {
		return func(all repositories) func() error {
			return call(fullScan).scanning(entries).timedOnDisk(all.folder(folder))
		}
	}
	return []timedCall{
		{name: "a full scan of 300 entries", allowed: fullScanBudget, on: onDisk(smallFolder, 300)},
		{name: "a full scan of 5,000 entries", allowed: fullScanBudget, on: onDisk(mediumFolder, 5_000)},
		{name: "a full scan of 5,000 entries with 300 CLAUDE.md files", allowed: fullScanBudget, on: onDisk(linkedFolder, 5_000)},
		{name: "a full scan of 5,000 entries in memory", allowed: fullScanBudget, on: func(repositories) func() error {
			memory, err := madeRepository(mediumRepository).inMemory()
			Expect(err).NotTo(HaveOccurred())
			return call(fullScan).scanning(5_000).timedOn(memory)
		}},
	}
}

// largeFullScans are the scans of 50,000 entries, by the call that each makes.
func largeFullScans(scan call) []timedCall {
	of := func(name, folder string) timedCall {
		return timedCall{name: name, allowed: largeFullScanBudget, scan: scan, on: func(all repositories) func() error {
			return scan.scanning(largeRepository).timedOnDisk(all.folder(folder))
		}}
	}
	calls := []timedCall{of("a full scan of 50,000 entries", largeFolder)}
	for _, shape := range largeShapes {
		calls = append(calls, of("a full scan of 50,000 entries, "+shape.name, shape.folder))
	}
	return calls
}

// budgetedLargeFullScans are the ones that are held to the budget.
func budgetedLargeFullScans() []timedCall { return largeFullScans(parallelScan) }

func budgetedCalls() []timedCall {
	return slices.Concat(pendingEdits(), changedFiles(), fullScans(), budgetedLargeFullScans())
}

const (
	hookOfExample = "the hook of ExampleOverlay"
	theHook       = hookOfExample + " for a small edit of the root CLAUDE.md"
)

// notTimed names what has a budget and is not in timed.
func notTimed(calls []timedCall, timed map[string]bool) []string {
	names := []string{theHook}
	for _, c := range calls {
		names = append(names, c.name)
	}
	return slices.DeleteFunc(names, func(name string) bool { return timed[name] })
}
