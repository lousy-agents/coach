package main

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
)

type shape struct {
	files   int
	bytes   int
	modules int
}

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
		below = layeredPackages(module, inModule, below)
		if err := writePackages(dir, below, perFile); err != nil {
			return err
		}
	}
	if err := write(dir, "go.work", work+"\n"); err != nil {
		return err
	}
	return writePolicies(dir, s.modules)
}

func writePackages(dir string, packages []goPackage, size int) error {
	for _, pkg := range packages {
		if err := writePackage(dir, pkg, size); err != nil {
			return err
		}
	}
	return nil
}

func writePackage(dir string, pkg goPackage, size int) error {
	for file := range pkg.files {
		if err := write(dir, path.Join(pkg.dir(), fmt.Sprintf("f%02d.go", file)), source(pkg, file, size)); err != nil {
			return err
		}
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
