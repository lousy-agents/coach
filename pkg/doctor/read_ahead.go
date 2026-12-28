package doctor

import (
	"context"
	"io/fs"
	"sync"
)

const (
	// aheadReaders is how many goroutines list folders beside the walk's own.
	aheadReaders = 3
	// aheadEntries is how many folders the walk has not reached yet, and entries in them, the readers may hold before they
	// wait.
	aheadEntries = 8 << 10
	// aheadFolderEntries is how much of that one folder can take up, however many entries it has. What all of them have is
	// bounded by max_entries.
	aheadFolderEntries = 1 << 10
)

// readAhead lists folders on a few goroutines before the walk reaches them. Listing takes most of a large scan and is
// spent waiting for the kernel. Only the listing moves: the walk takes each folder's in its own order and decides
// everything from it, so the report is the one a run without readers gives. The readers list no folder that the walk
// would leave out, because each is offered only once every ignore rule that could decide it is known.
type readAhead struct {
	ctx     context.Context
	fsys    fs.FS
	ignore  ignoreState
	skipped func(parent, name string) bool
	limits  Limits

	readers sync.WaitGroup
	// mu guards what follows, and changed says that a reader may have something to do.
	mu      sync.Mutex
	changed *sync.Cond
	// folders are the offered folders the walk has not taken, by path, and next those among them that nobody has started
	// to list, the one the walk reaches first at the end.
	folders map[string]*aheadFolder
	next    []*aheadFolder
	// held counts the listed folders the walk has not taken and their entries (heldSize), and listed all that the readers
	// listed. The folders themselves count, since a tree can hold very many that are empty.
	held, listed int
	// matchSteps is how many more steps the offers may spend on ignore patterns, all together no more than max_ignore_steps.
	// It is not part of what the walk counts, so a report never depends on how far ahead the readers got.
	matchSteps int
	// ignoreBytes is how much the readers have read of .gitignore files.
	ignoreBytes int64
	stopped     bool
}

// aheadFolder is a folder offered to the readers. dir holds the ignore rules of the folders above it.
type aheadFolder struct {
	dir     walkDir
	started bool
	// done is closed once a reader has filled in listing.
	done    chan struct{}
	listing aheadListing
}

// startReadAhead starts the readers, or returns nil when the caller does not allow it (Input.ParallelReads), or when a
// matcher of the caller's own decides what is ignored, which only the walk may ask.
func (w *walker) startReadAhead() *readAhead {
	if !w.parallelReads || w.ignore.mode == ignoreCaller {
		return nil
	}
	a := w.newReadAhead()
	for range aheadReaders {
		a.readers.Go(a.read)
	}
	return a
}

func (w *walker) newReadAhead() *readAhead {
	a := &readAhead{
		ctx: w.ctx, fsys: w.fsys, ignore: w.ignore, skipped: w.skipped, limits: w.limits,
		folders: map[string]*aheadFolder{}, matchSteps: w.limits.MaxIgnoreSteps,
	}
	a.changed = sync.NewCond(&a.mu)
	return a
}

// stop ends the readers and waits for the calls they are in, so none reaches the caller's FS after the walk.
func (a *readAhead) stop() {
	if a == nil {
		return
	}
	a.mu.Lock()
	a.stopped = true
	a.mu.Unlock()
	a.changed.Broadcast()
	a.readers.Wait()
}

// read lists offered folders until the walk ends.
func (a *readAhead) read() {
	for {
		folder := a.nextFolder()
		if folder == nil {
			return
		}
		a.fill(folder)
	}
}

// nextFolder waits for the offered folder the walk reaches first, and returns nil when there is no more to read.
func (a *readAhead) nextFolder() *aheadFolder {
	a.mu.Lock()
	defer a.mu.Unlock()
	for {
		if a.stopped || a.listed >= a.limits.MaxEntries || a.ctx.Err() != nil {
			return nil
		}
		if len(a.next) == 0 || a.held >= aheadEntries {
			a.changed.Wait()
			continue
		}
		last := len(a.next) - 1
		folder := a.next[last]
		a.next[last] = nil
		a.next = a.next[:last]
		if !folder.started {
			folder.started = true
			return folder
		}
	}
}
