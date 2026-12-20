package doctor_test

import "io/fs"

// flippingNameEntry answers its real name the first time it is asked and then later, a name that is not one path
// segment, as a hostile FS's entry can (review round 7, R7-M1).
type flippingNameEntry struct {
	fs.DirEntry
	later string
	asked *int
}

func (e flippingNameEntry) Name() string {
	*e.asked++
	if *e.asked == 1 {
		return e.DirEntry.Name()
	}
	return e.later
}

// flippingNameFS lists the root of base with the entry named at answering later from its second call on.
type flippingNameFS struct {
	fs.ReadLinkFS
	at, later string
}

func (f flippingNameFS) ReadDir(name string) ([]fs.DirEntry, error) {
	entries, err := fs.ReadDir(f.ReadLinkFS, name)
	for i, entry := range entries {
		if name == "." && entry.Name() == f.at {
			entries[i] = flippingNameEntry{DirEntry: entry, later: f.later, asked: new(int)}
		}
	}
	return entries, err
}
