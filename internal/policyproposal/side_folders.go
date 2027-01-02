package policyproposal

import (
	"path"
	"slices"
	"strings"
)

// sideFolderNames name folders that usually hold code around a product and not the product.
var sideFolderNames = []string{"scripts", "example", "examples", "bench", "benchmark", "benchmarks", "build", "dist"}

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

// InSideFolder is whether a directory lies in a folder named for scripts, examples, benchmarks or build output.
func InSideFolder(dir string) bool {
	_, side := sideFolderHolding(dir)
	return side
}
