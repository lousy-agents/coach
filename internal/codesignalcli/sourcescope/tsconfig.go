package sourcescope

import (
	"encoding/json"
	"path/filepath"
	"strings"
)

// tsConfig is what this package reads of a tsconfig.json to label a file production or unknown for the file-local scan.
// It never feeds project coverage: whether a source was listed is decided by the project analysis's own resolver (#1065).
type tsConfig struct {
	// A string or, from TypeScript 5, an array of them, as written. Anything else is ignored so the rest of the file
	// still parses.
	Extends []string `json:"-"`
	Include []string `json:"include"`
	Exclude []string `json:"exclude"`
	// Non-nil distinguishes explicit "files": [] (selects nothing) from omitted.
	Files *[]string `json:"files"`
	// Only the config's own references, as written: they are never inherited through extends.
	References []tsReference `json:"references"`

	// fileSet is Files, normalised, once the config is read: a files entry is matched by an exact lookup.
	fileSet map[string]struct{}
	// refusedByLink is set when a base on the config's extends chain is one the project analysis refuses because of a
	// symbolic link (extendsRefusedByLink): that analysis does not read the config, so it selects no file here.
	refusedByLink bool
}

type tsReference struct {
	Path string `json:"path"`
	// Absolute is whether the path, as written, is an absolute path or has a drive letter. It is set when the config is
	// read, because the path is then written with "/" and the written form is what tells.
	Absolute bool `json:"-"`
}

// isTSConfigPathSpecifier is true for ./ ../ .\ ..\ or absolute paths, and for "." and "..", which TypeScript reads as the
// config's own directory and its parent (#1159).
func isTSConfigPathSpecifier(extends string) bool {
	return extends == "." || extends == ".." ||
		strings.HasPrefix(extends, "./") ||
		strings.HasPrefix(extends, "../") ||
		strings.HasPrefix(extends, `.\`) ||
		strings.HasPrefix(extends, `..\`) ||
		filepath.IsAbs(extends)
}

func (c tsConfig) matchesExclude(path string) bool { return matchesAnyExcludeSpec(path, c.Exclude) }

// selects reports whether the program holds path. tsc applies exclude only to
// what include (or its default) selects, never to a files entry.
func (c tsConfig) selects(path string) bool {
	if c.refusedByLink {
		return false
	}
	if c.namesFile(path) {
		return true
	}
	return !c.matchesExclude(path) && c.matchesInclude(path)
}

// matchesInclude is the union of files and include (TS semantics). Match-all
// only when both are absent; explicit empty files selects nothing.
func (c tsConfig) matchesInclude(path string) bool {
	if c.namesFile(path) {
		return true
	}
	if len(c.Include) > 0 {
		return matchesAnyIncludeSpec(path, c.Include)
	}
	return c.Files == nil && includeGlobMatch("**/*", path)
}

// UnmarshalJSON accepts an extends that is a string or an array of strings; any other shape leaves Extends empty
// without failing the whole config.
func (c *tsConfig) UnmarshalJSON(data []byte) error {
	type tsConfigAlias tsConfig
	var aux struct {
		Extends    json.RawMessage `json:"extends"`
		References json.RawMessage `json:"references"`
		tsConfigAlias
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	*c = tsConfig(aux.tsConfigAlias)
	c.Extends = extendsList(aux.Extends)
	// A malformed references value drops the references, not the config's own patterns.
	var references []tsReference
	if err := json.Unmarshal(aux.References, &references); err == nil {
		c.References = references
	}
	return nil
}

// extendsList reads an extends value: one base, or the bases of a TypeScript 5 array, in order. A non-string element is
// skipped, and any other shape names no base.
func extendsList(raw json.RawMessage) []string {
	var single string
	if err := json.Unmarshal(raw, &single); err == nil {
		return []string{single}
	}
	var elements []json.RawMessage
	if err := json.Unmarshal(raw, &elements); err != nil {
		return nil
	}
	var bases []string
	for _, element := range elements {
		var base string
		if err := json.Unmarshal(element, &base); err == nil {
			bases = append(bases, base)
		}
	}
	return bases
}
