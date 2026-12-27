// Package overlay lays pending edits over a file system, without writing anything.
package overlay

import (
	"io/fs"
	"maps"
	"slices"
)

// New returns base with contents written and deleted taken out. No path in contents is below another one. A path that leads
// through more than maxLinks links goes in circles.
func New(base fs.FS, contents map[string][]byte, deleted []string, maxLinks int) fs.FS {
	links, _ := base.(fs.ReadLinkFS)
	edits := &edited{
		unmade:   tree{base: base, links: links, maxLinks: maxLinks},
		turn:     make(chan struct{}, 1),
		contents: maps.Clone(contents), names: slices.Sorted(maps.Keys(contents)), deleted: slices.Clone(deleted),
	}
	return edits.as(base)
}

// edited is a file system with edits laid over it.
type edited struct {
	// unmade is the tree before any edit is made to it.
	unmade   tree
	contents map[string][]byte
	// names are the keys of contents, sorted.
	names, deleted []string
	// turn holds one value while a caller reads or sets made, which is nil until the edits are made. A channel lets a caller
	// stop waiting for one that a slow base holds up.
	turn chan struct{}
	made *madeEdits
}

// madeEdits is a tree with the edits made to it, which no longer changes. conflict is the first that cannot be, or "".
type madeEdits struct {
	tree     tree
	conflict string
}

// The parts of an overlay that only some file systems have.
type (
	withLinks struct{ edits *edited }
	withStat  struct{ edits *edited }
	withLists struct{ edits *edited }
)

// as returns o with the optional interfaces that base has.
func (o *edited) as(base fs.FS) fs.FS {
	_, stats := base.(fs.StatFS)
	_, lists := base.(fs.ReadDirFS)
	links, stat, list := withLinks{o}, withStat{o}, withLists{o}
	switch {
	case o.unmade.links != nil && stats && lists:
		return struct {
			*edited
			withLinks
			withStat
			withLists
		}{o, links, stat, list}
	case o.unmade.links != nil && stats:
		return struct {
			*edited
			withLinks
			withStat
		}{o, links, stat}
	case o.unmade.links != nil && lists:
		return struct {
			*edited
			withLinks
			withLists
		}{o, links, list}
	case o.unmade.links != nil:
		return struct {
			*edited
			withLinks
		}{o, links}
	case stats && lists:
		return struct {
			*edited
			withStat
			withLists
		}{o, stat, list}
	case stats:
		return struct {
			*edited
			withStat
		}{o, stat}
	case lists:
		return struct {
			*edited
			withLists
		}{o, list}
	}
	return o
}

// at returns the tree with the edits made, or an error when name can have nothing at it, or when an edit there cannot be made.
func (o *edited) at(op, name string) (*tree, error) {
	if !fs.ValidPath(name) {
		return nil, pathError(op, name, fs.ErrInvalid)
	}
	made := o.make(nil, always, false)
	if made.tree.refused[name] {
		return nil, pathError(op, name, fs.ErrInvalid)
	}
	return &made.tree, nil
}

// Open implements fs.FS.
func (o *edited) Open(name string) (fs.File, error) {
	tree, err := o.at("open", name)
	if err != nil {
		return nil, err
	}
	file, err := tree.open(name)
	return file, pathError("open", name, err)
}

// Stat implements fs.StatFS.
func (o withStat) Stat(name string) (fs.FileInfo, error) {
	tree, err := o.edits.at("stat", name)
	if err != nil {
		return nil, err
	}
	info, err := tree.stat(name)
	return info, pathError("stat", name, err)
}

// ReadDir implements fs.ReadDirFS.
func (o withLists) ReadDir(name string) ([]fs.DirEntry, error) {
	tree, err := o.edits.at("readdir", name)
	if err != nil {
		return nil, err
	}
	entries, err := tree.list(name)
	return entries, pathError("readdir", name, err)
}

// Lstat implements fs.ReadLinkFS.
func (o withLinks) Lstat(name string) (fs.FileInfo, error) {
	tree, err := o.edits.at("lstat", name)
	if err != nil {
		return nil, err
	}
	real, _ := tree.resolve(name, false)
	info, err := tree.look(real)
	return info, pathError("lstat", name, err)
}

// ReadLink implements fs.ReadLinkFS.
func (o withLinks) ReadLink(name string) (string, error) {
	tree, err := o.edits.at("readlink", name)
	if err != nil {
		return "", err
	}
	real, _ := tree.resolve(name, false)
	text, err := tree.readLink(real)
	return text, pathError("readlink", name, err)
}
