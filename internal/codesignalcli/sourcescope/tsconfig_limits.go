package sourcescope

const (
	// maxTSConfigSpecs is the most include and exclude entries one config may list. Each is a pattern, compiled once and
	// tried against files. A real config lists a few dozen.
	maxTSConfigSpecs = 1000
	// maxTSConfigFiles is the most literal files entries one config may list. An entry is matched by an exact lookup in a set,
	// so a long list costs memory and not matching work; it is far more than a hand-written list and fits a generated one.
	maxTSConfigFiles = 100000
	// maxSnapshotTSConfigFiles is the most files entries all the configs of a snapshot may list together.
	maxSnapshotTSConfigFiles = 400000
	// maxTSConfigFilesBytes is the most bytes the files entries of one config may total.
	maxTSConfigFilesBytes = 16 << 20
	// maxTSConfigSpecBytes is the longest one entry may be.
	maxTSConfigSpecBytes = 1024
	// maxSnapshotTSConfigSpecs is the most include and exclude entries all the configs of a snapshot may list together, each as the
	// scan reads it, with what it inherits. Every entry is compiled once and tried against files, so this bounds the compiled patterns held
	// and, with the number of files, the matching work.
	maxSnapshotTSConfigSpecs = 10000
)

// specCount is the number of pattern entries the config lists: include and exclude.
func (c tsConfig) specCount() int { return len(c.Include) + len(c.Exclude) }

// filesCount is the number of literal files entries the config lists.
func (c tsConfig) filesCount() int {
	if c.Files == nil {
		return 0
	}
	return len(*c.Files)
}

// withinSpecLimits is whether the config lists no more pattern entries than maxTSConfigSpecs, no more files entries than
// maxTSConfigFiles or maxTSConfigFilesBytes, and no entry longer than maxTSConfigSpecBytes. A config past any is not
// evaluated: it contributes nothing, as one that cannot be read does, and the files it would select are still analysed,
// labelled unknown.
func (c tsConfig) withinSpecLimits() bool {
	if c.specCount() > maxTSConfigSpecs || c.filesCount() > maxTSConfigFiles {
		return false
	}
	var files []string
	if c.Files != nil {
		files = *c.Files
	}
	return entriesWithinLength(c.Include) && entriesWithinLength(c.Exclude) && entriesWithinLength(files) && totalBytes(files) <= maxTSConfigFilesBytes
}

func entriesWithinLength(entries []string) bool {
	for _, entry := range entries {
		if len(entry) > maxTSConfigSpecBytes {
			return false
		}
	}
	return true
}

func totalBytes(entries []string) int {
	total := 0
	for _, entry := range entries {
		total += len(entry)
	}
	return total
}
