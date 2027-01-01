package sourcescope

// namesFile is whether a files entry names path: through the set when the config has been read into one, and by comparing each entry
// otherwise.
func (c tsConfig) namesFile(path string) bool {
	if c.Files == nil {
		return false
	}
	if c.fileSet != nil {
		_, named := c.fileSet[path]
		return named
	}
	return matchesAnyFileSpec(path, *c.Files)
}

// withFileSet is the config with its files entries in a set, built once.
func (c tsConfig) withFileSet() tsConfig {
	if c.Files == nil {
		return c
	}
	c.fileSet = make(map[string]struct{}, len(*c.Files))
	for _, spec := range *c.Files {
		c.fileSet[normalizeTSConfigSpec(spec)] = struct{}{}
	}
	return c
}
