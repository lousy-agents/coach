package sourcescope

import "strings"

// withSlashes returns config with every path it names written with "/", as TypeScript reads a "\\" in an include, exclude,
// files, extends or reference path. The project analysis follows TypeScript, so source scope has to as well.
func (c tsConfig) withSlashes() tsConfig {
	c.Include = slashed(c.Include)
	c.Exclude = slashed(c.Exclude)
	if c.Files != nil {
		files := slashed(*c.Files)
		c.Files = &files
	}
	c.Extends = slashed(c.Extends)
	references := make([]tsReference, len(c.References))
	for i, reference := range c.References {
		references[i] = tsReference{Path: slashedPath(reference.Path), Absolute: writtenAsAbsolute(reference.Path)}
	}
	c.References = references
	return c
}

func slashed(paths []string) []string {
	if paths == nil {
		return nil
	}
	converted := make([]string, len(paths))
	for i, path := range paths {
		converted[i] = slashedPath(path)
	}
	return converted
}

func slashedPath(path string) string { return strings.ReplaceAll(path, `\`, "/") }

// writtenAsAbsolute is the project analysis's own test of a reference that names no config in the repository: a leading
// "/", or a drive letter followed by a separator.
func writtenAsAbsolute(path string) bool {
	if strings.HasPrefix(path, "/") {
		return true
	}
	return len(path) >= 3 && path[1] == ':' && isASCIILetter(path[0]) && (path[2] == '/' || path[2] == '\\')
}

func isASCIILetter(b byte) bool { return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') }
