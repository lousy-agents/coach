package policyproposal

import (
	"path"
	"slices"
	"strings"
)

// sideFolderNames name folders that usually hold code around a product and not the product.
var sideFolderNames = []string{"scripts", "example", "examples", "bench", "benchmark", "benchmarks", "build", "dist"}

// layout is what the files and imports show about how a repository is divided.
type layout struct {
	// productSideFolders are the folders with a side folder's name that other code imports, which is what shows they
	// hold product code.
	productSideFolders map[string]bool
	packages           map[string]bool
	// linked is whether some import crosses a package boundary.
	linked bool
}

func layoutOf(files []File) layout {
	l := layout{productSideFolders: map[string]bool{}, packages: map[string]bool{}}
	for _, file := range files {
		l.noteProductImports(file)
	}
	packageOfDir := map[string]string{}
	for _, file := range files {
		if dir := path.Dir(file.Path); file.Package != "" && !l.leftOut(file, dir) {
			l.packages[file.Package], packageOfDir[dir] = true, file.Package
		}
	}
	l.linked = slices.ContainsFunc(files, func(file File) bool { return l.crossesPackages(file, packageOfDir) })
	return l
}

// noteProductImports records the side folders that a file outside every side folder imports.
func (l layout) noteProductImports(file File) {
	if _, side := sideFolderHolding(path.Dir(file.Path)); side {
		return
	}
	for _, imported := range file.Imports {
		if folder, side := sideFolderHolding(imported); side {
			l.productSideFolders[folder] = true
		}
	}
}

func (l layout) crossesPackages(file File, packageOfDir map[string]string) bool {
	dir := path.Dir(file.Path)
	return !l.leftOut(file, dir) && slices.ContainsFunc(file.Imports, func(imported string) bool {
		to, known := packageOfDir[imported]
		if !known {
			_, side := sideFolderHolding(imported)
			return file.Package != "" && !side && !LeftOutOfDerivation(imported) && !within(imported, file.Package)
		}
		return to != file.Package
	})
}

// sideFolderHolding is the outermost folder on the way to dir, itself included, that has a side folder's name.
func sideFolderHolding(dir string) (string, bool) {
	segments := strings.Split(dir, "/")
	i := slices.IndexFunc(segments, func(s string) bool { return slices.Contains(sideFolderNames, s) })
	if i < 0 {
		return "", false
	}
	return strings.Join(segments[:i+1], "/"), true
}

// leftOut is whether dir is in a side folder that nothing shows to hold product code. Go folders are not judged.
func (l layout) leftOut(file File, dir string) bool {
	folder, side := sideFolderHolding(dir)
	return side && path.Ext(file.Path) != ".go" && !l.productSideFolders[folder]
}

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
