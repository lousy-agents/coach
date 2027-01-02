package policyproposal

import (
	"path"
	"strings"
)

// unitFor is the unit that the file's directory makes. Where packages import each other each is one unit. Where none
// does, the parts are the folders inside each.
func (l layout) unitFor(file File) (string, bool) {
	dir := path.Dir(file.Path)
	if file.Package != "" && l.leftOut(file, file.Package) {
		return "", false
	}
	unit, ok := unitOf(dir)
	switch {
	case l.packages[file.Package] && l.linked:
		unit, ok = file.Package, true
	case l.packages[file.Package] && ok && within(file.Package, unit):
		unit, ok = unitInside(file.Package, dir)
	}
	if ok {
		unit, ok = l.belowPackageHolders(unit, dir)
	}
	return unit, ok && !l.leftOut(file, unit)
}

// unitInside is the unit of dir as if the package were the whole repository.
func unitInside(pkg, dir string) (string, bool) {
	rest, below := strings.CutPrefix(dir, pkg+"/")
	if !below {
		return "", false
	}
	unit, ok := unitOf(rest)
	return pkg + "/" + unit, ok
}

// belowPackageHolders descends from a folder that only holds packages, which as one layer would hide what is between
// them.
func (l layout) belowPackageHolders(unit, dir string) (string, bool) {
	for !l.packages[unit] && l.holdsPackage(unit) {
		rest, below := strings.CutPrefix(dir, unit+"/")
		if !below {
			return "", false
		}
		next, _, _ := strings.Cut(rest, "/")
		unit += "/" + next
	}
	return unit, true
}

func (l layout) holdsPackage(unit string) bool {
	for pkg := range l.packages {
		if strings.HasPrefix(pkg, unit+"/") {
			return true
		}
	}
	return false
}
