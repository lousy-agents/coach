// Package yamlblock reads a block of YAML that holds one mapping, such as a file's frontmatter, as Bun's YAML parser reads
// it, the one inside Claude Code. It is the only package of the library that imports a YAML parser, so that nothing else
// has to know which one, and it bounds what a hostile block can cost: the depth, the time between two calls of the
// caller's tick, and never more than the block's own size of work again for its aliases.
package yamlblock

import (
	"errors"

	"go.yaml.in/yaml/v4"
)

var (
	// ErrSyntax: the block is not YAML that Bun's parser takes.
	ErrSyntax = errors.New("yamlblock: not valid YAML")
	// ErrNotMapping: the block is valid YAML but not one mapping: a list, a scalar, nothing, or several documents.
	ErrNotMapping = errors.New("yamlblock: not one mapping")
	// ErrTooDeep: the block nests deeper than maxDepth or maxFlowDepth, so it was not read.
	ErrTooDeep = errors.New("yamlblock: nested too deep")
	// ErrLeadingComma: the block holds a comma that Bun's parser may take for the start of a text and this one does not.
	ErrLeadingComma = errors.New("yamlblock: a leading comma")
	// ErrUnsupported: this package cannot read the block, whatever Bun's parser makes of it.
	ErrUnsupported = errors.New("yamlblock: not supported")
	// ErrStopped: tick returned false.
	ErrStopped = errors.New("yamlblock: stopped")
)

// Parse reads block. It calls tick for each few bytes and each value it reads, and stops when tick returns false.
func Parse(block []byte, tick func() bool) (Mapping, error) {
	source, err := newSource(block, tick)
	if err != nil {
		return Mapping{}, err
	}
	root, err := loadDocument(source)
	switch {
	case source.stopped:
		return Mapping{}, ErrStopped
	case errors.Is(err, ErrSyntax) && startsWithComma(source.block):
		return Mapping{}, ErrLeadingComma
	case err != nil:
		return Mapping{}, err
	}
	layout := layoutCheck{source: source, places: newPlaces(source.block)}
	switch layout.node(root, -1, false); {
	case source.stopped:
		return Mapping{}, ErrStopped
	case layout.broken:
		return Mapping{}, ErrSyntax
	case root.Kind != yaml.MappingNode || layout.cyclic:
		return Mapping{}, ErrNotMapping
	}
	return Mapping{root: root, source: source, Aliases: layout.aliases}, nil
}
