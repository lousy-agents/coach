package policyproposal

import (
	"path"
	"slices"
)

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

func (l layout) crossesPackages(file File, packageOfDir map[string]string) bool {
	dir := path.Dir(file.Path)
	return !l.leftOut(file, dir) && slices.ContainsFunc(slices.Concat(file.Imports, file.Unseen), func(imported string) bool {
		to, known := packageOfDir[imported]
		if !known {
			_, side := sideFolderHolding(imported)
			return file.Package != "" && !side && !LeftOutOfDerivation(imported) && !within(imported, file.Package)
		}
		return to != file.Package
	})
}
