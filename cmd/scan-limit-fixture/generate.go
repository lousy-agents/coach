package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
)

const filesPerPackage = 10

type shape struct {
	files   int
	bytes   int
	modules int
}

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

// generate writes a go.work repository of s.modules modules under dir, with the two policies a measurement scans it
// with: policy.json sets required_layer and policy-model.json does not.
func generate(dir string, s shape) error {
	work := "go 1.25\n"
	perFile := s.bytes / s.files
	remaining := s.files
	var below []goPackage
	for module := range s.modules {
		inModule := remaining / (s.modules - module)
		remaining -= inModule
		work += "\nuse ./" + moduleName(module)
		if err := write(dir, path.Join(moduleName(module), "go.mod"), "module example.com/"+moduleName(module)+"\n\ngo 1.25\n"); err != nil {
			return err
		}
		packages := layeredPackages(module, inModule, below)
		for _, pkg := range packages {
			if err := writePackage(dir, pkg, perFile); err != nil {
				return err
			}
		}
		below = packages
	}
	if err := write(dir, "go.work", work+"\n"); err != nil {
		return err
	}
	return writePolicies(dir, s.modules)
}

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

func writePackage(dir string, pkg goPackage, size int) error {
	for file := range pkg.files {
		if err := write(dir, path.Join(pkg.dir(), fmt.Sprintf("f%02d.go", file)), source(pkg, file, size)); err != nil {
			return err
		}
	}
	return nil
}

func writePolicies(dir string, modules int) error {
	var layers []map[string]any
	for _, layer := range []string{"handlers", "service", "store"} {
		prefixes := make([]string, modules)
		for module := range modules {
			prefixes[module] = path.Join(moduleName(module), layer)
		}
		layers = append(layers, map[string]any{"name": layer, "prefixes": prefixes})
	}
	policy := map[string]any{
		"schema_version": "1", "roots": []string{"."}, "layers": layers,
		"forbidden_imports": []map[string]string{{"from": "store", "to": "handlers"}},
	}
	for _, name := range []string{"policy-model.json", "policy.json"} {
		content, err := json.Marshal(policy)
		if err != nil {
			return err
		}
		if err := write(dir, name, string(content)+"\n"); err != nil {
			return err
		}
		policy["required_layer"] = "service"
	}
	return nil
}

func write(dir, name, content string) error {
	full := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return err
	}
	return os.WriteFile(full, []byte(strings.TrimLeft(content, "\n")), 0o644)
}
