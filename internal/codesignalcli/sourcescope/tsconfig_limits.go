package sourcescope

const (
	// maxTSConfigSpecs is the most include, exclude and files entries one config may list. A real one lists a few dozen.
	maxTSConfigSpecs = 1000
	// maxTSConfigSpecBytes is the longest one entry may be.
	maxTSConfigSpecBytes = 1024
	// maxSnapshotTSConfigSpecs is the most entries all the configs of a snapshot may list together, each as the scan reads it,
	// with what it inherits. Every entry is compiled once and tried against files, so this bounds the compiled patterns held
	// and, with the number of files, the matching work.
	maxSnapshotTSConfigSpecs = 10000
)

// specCount is the number of entries the config lists.
func (c tsConfig) specCount() int {
	count := len(c.Include) + len(c.Exclude)
	if c.Files != nil {
		count += len(*c.Files)
	}
	return count
}

// withinSpecLimits is whether the config lists no more entries than maxTSConfigSpecs and none longer than maxTSConfigSpecBytes.
// A config past either is not evaluated: it contributes nothing, as one that cannot be read does, and the files it would
// select are still analysed, labelled unknown.
func (c tsConfig) withinSpecLimits() bool {
	if c.specCount() > maxTSConfigSpecs {
		return false
	}
	specs := append(append([]string{}, c.Include...), c.Exclude...)
	if c.Files != nil {
		specs = append(specs, *c.Files...)
	}
	for _, spec := range specs {
		if len(spec) > maxTSConfigSpecBytes {
			return false
		}
	}
	return true
}
