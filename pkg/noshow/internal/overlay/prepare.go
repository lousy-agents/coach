package overlay

import (
	"cmp"
	"io/fs"
)

// Is reports a file system that New made.
func Is(fsys fs.FS) bool {
	_, isOverlay := fsys.(interface {
		prepare(done <-chan struct{}, live func() bool) string
	})
	return isOverlay
}

// Prepare makes the edits of fsys, when it is an overlay, and those of the overlays below it, before anything is read. It
// returns the first edit that cannot be made, or "". Once done is closed or live reports false it stops, and a later call or
// read starts over. So does a later call after a conflict, since what base answered may have been wrong for a moment.
func Prepare(fsys fs.FS, done <-chan struct{}, live func() bool) (conflict string) {
	overlay, isOverlay := fsys.(interface {
		prepare(done <-chan struct{}, live func() bool) string
	})
	if !isOverlay {
		return ""
	}
	return overlay.prepare(done, live)
}

func (o *edited) prepare(done <-chan struct{}, live func() bool) string {
	// Edits made over a base that lacks one of its own would be kept, and stay wrong once the base has it.
	if below := Prepare(o.unmade.base, done, live); below != "" {
		return below
	}
	made := o.make(done, live, true)
	if made == nil {
		return ""
	}
	return made.conflict
}

// make returns the tree with the edits made, or nil once done is closed or live reports false. It makes them when no call
// before did, or, when again is set, when one of them could not be made.
func (o *edited) make(done <-chan struct{}, live func() bool, again bool) *madeEdits {
	select {
	case o.turn <- struct{}{}:
	case <-done:
		return nil
	}
	defer func() { <-o.turn }()
	if o.made != nil && (!again || o.made.conflict == "") {
		return o.made
	}
	made, ok := o.apply(o.unmade, live)
	if !ok {
		return nil
	}
	o.made = &made
	return o.made
}

// apply makes the edits to t, a tree without any, and reports whether it got to the end of them.
func (o *edited) apply(t tree, live func() bool) (made madeEdits, ok bool) {
	conflict := ""
	for _, name := range o.deleted {
		if !live() {
			return madeEdits{}, false
		}
		t.remove(name)
	}
	t.settle()
	for _, name := range o.names {
		if !live() {
			return madeEdits{}, false
		}
		if !t.write(name, o.contents[name]) {
			conflict = cmp.Or(conflict, name)
		}
	}
	return madeEdits{tree: t, conflict: conflict}, true
}

func always() bool { return true }
