package main

import (
	"fmt"
	"path"
)

const filesPerPackage = 10

type goPackage struct {
	module int
	layer  string
	index  int
	files  int
	// imports are the packages every file of this one calls into.
	imports []goPackage
}

func (p goPackage) name() string { return fmt.Sprintf("p%04d", p.index) }

func (p goPackage) dir() string { return path.Join(moduleName(p.module), p.layer, p.name()) }

func (p goPackage) importPath() string { return "example.com/" + p.dir() }

func moduleName(module int) string { return fmt.Sprintf("m%02d", module) }

// layeredPackages splits a module's files into store, service and handlers packages. Each imports only packages
// written before it, so the import graph has no cycle.
func layeredPackages(module, files int, below []goPackage) []goPackage {
	count := (files + filesPerPackage - 1) / filesPerPackage
	stores, services := (count+1)/2, count*2/5
	packages := make([]goPackage, 0, count)
	for index := range count {
		pkg := goPackage{module: module, index: index, layer: "store", files: min(filesPerPackage, files-index*filesPerPackage)}
		switch {
		case index >= stores+services:
			pkg.layer = "handlers"
			pkg.imports = pick(packages[stores:stores+services], index)
		case index >= stores:
			pkg.layer = "service"
			pkg.imports = pick(packages[:stores], index)
		default:
			pkg.imports = append(pick(packages, index), pick(ofLayer(below, "store"), index)...)
		}
		packages = append(packages, pkg)
	}
	return packages
}

func ofLayer(packages []goPackage, layer string) (found []goPackage) {
	for _, pkg := range packages {
		if pkg.layer == layer {
			found = append(found, pkg)
		}
	}
	return found
}

// pick takes up to three distinct packages, the same ones for the same seed.
func pick(from []goPackage, seed int) (picked []goPackage) {
	seen := map[int]bool{}
	for _, step := range []int{1, 7, 31} {
		if len(from) == 0 {
			break
		}
		if i := (seed * step) % len(from); !seen[i] {
			seen[i] = true
			picked = append(picked, from[i])
		}
	}
	return picked
}
