package initrepo

import (
	"path"
	"strings"

	"github.com/lousy-agents/coach/internal/policyproposal"
)

// hidden is what an import that reached no file may be of: the directory of a repository package it names, or
// nothing known, which leaves its own specifier to stand for any package.
func (b byNameImports) hidden(file policyproposal.File, specifier string, packages map[string]manifest) (dir, untraced string) {
	if namesAsset(specifier) {
		return "", ""
	}
	if strings.HasPrefix(specifier, ".") {
		dir, _ = packageHolding(path.Join(path.Dir(file.Path), specifier), packages)
		return otherThan(dir, file.Package), ""
	}
	if dir, named := b.named(specifier); named {
		return otherThan(dir, file.Package), ""
	}
	if b.declared.suppliedElsewhere(path.Dir(file.Path), specifier) {
		return "", ""
	}
	return "", specifier
}

func otherThan(dir, own string) string {
	if dir == own {
		return ""
	}
	return dir
}

// note records on file what an import that reached no file may be of.
func (b byNameImports) note(file policyproposal.File, specifier string, packages map[string]manifest) policyproposal.File {
	dir, untraced := b.hidden(file, specifier, packages)
	if untraced != "" {
		file.Untraced = append(file.Untraced, untraced)
	}
	if dir != "" {
		file.Unseen = append(file.Unseen, dir)
		// An example or script may have settings of its own, and what it cannot reach says nothing about whether a
		// scan sees the product import a package.
		b.unseen[dir] = b.unseen[dir] || !policyproposal.InSideFolder(path.Dir(file.Path))
	}
	return file
}

// named is the repository package that a specifier names, directly or by a subpath.
func (b byNameImports) named(specifier string) (string, bool) {
	return packageNamed(specifier, b.dirs)
}

func packageHolding(file string, packages map[string]manifest) (string, bool) {
	for dir := file; dir != "."; dir = path.Dir(dir) {
		if _, ok := packages[dir]; ok {
			return dir, true
		}
	}
	return "", false
}
