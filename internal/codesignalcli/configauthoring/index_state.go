package configauthoring

import "github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"

// IndexState is what the git index holds for the path an approved candidate was written to.
type IndexState int

const (
	// IndexUnknown means the index could not be read, so nothing is known about the path.
	IndexUnknown IndexState = iota
	// IndexUntracked means the index holds no entry for the path.
	IndexUntracked
	// IndexTracked means the index holds an entry for the path, which the written file replaces.
	IndexTracked
)

// pathIndexState reads the index entries for path through run. An unreadable index says nothing about the path, so that
// case is IndexUnknown and is never reported as untracked.
func pathIndexState(run gitrepo.Runner, dir, path string) IndexState {
	at, err := gitrepo.IndexEntries(run, dir, path)
	if err != nil {
		return IndexUnknown
	}
	if len(at.Entries) == 0 {
		return IndexUntracked
	}
	return IndexTracked
}
