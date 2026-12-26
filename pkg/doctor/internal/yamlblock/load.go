package yamlblock

import (
	"bytes"
	"errors"
	"io"

	"go.yaml.in/yaml/v4"
)

// loadDocument returns the content of the one document in source. The parser takes the block's text through source, so a
// panic in it, which no block is known to cause, ends that block's reading and nothing else.
func loadDocument(source *source) (root *yaml.Node, err error) {
	defer func() {
		if recover() != nil {
			root, err = nil, ErrUnsupported
		}
	}()
	depth := &depthLimit{}
	loader, err := yaml.NewLoader(source, yaml.WithPlugin(depth))
	if err != nil {
		return nil, ErrUnsupported
	}
	documents := 0
	for {
		var document yaml.Node
		switch err := loader.Load(&document); {
		case errors.Is(err, io.EOF):
			if documents != 1 || opensWithDocumentEnd(source.block) {
				return nil, ErrNotMapping
			}
			return root, nil
		case depth.passed:
			return nil, ErrTooDeep
		case err != nil:
			return nil, ErrSyntax
		}
		documents++
		if len(document.Content) == 1 {
			root = document.Content[0]
		}
	}
}

// maxDepth is how deep a block may nest. Far less is far more than anyone writes, and the parser and this package go
// through a value's parts by recursion. A list or mapping in brackets or braces may be maxFlowDepth deep: the parser goes
// over all that it has read of the outermost one again for each key that is such a list or mapping, with no call of tick.
const maxDepth, maxFlowDepth = 1000, 16

// depthLimit stops the parser at these limits and remembers that it did. The parser's own limit on aliases is off: nothing here
// writes an alias out more than the caller asks for.
type depthLimit struct{ passed bool }

func (d *depthLimit) CheckDepth(depth int, at *yaml.DepthContext) error {
	if depth > maxDepth || at != nil && at.Kind == yaml.DepthKindFlow && depth > maxFlowDepth {
		d.passed = true
		return ErrTooDeep
	}
	return nil
}

func (*depthLimit) CheckAlias(int, int) error { return nil }

// opensWithDocumentEnd reports a block whose first line of content is the end of a document, which Bun's parser counts as
// one and this one skips.
func opensWithDocumentEnd(block []byte) bool {
	for len(block) > 0 {
		line, rest := cutLine(block)
		content := bytes.TrimLeft(line, " \t")
		if len(content) > 0 && content[0] != '#' {
			return bytes.HasPrefix(line, []byte("...")) && (len(line) == 3 || line[3] == ' ' || line[3] == '\t')
		}
		block = rest
	}
	return false
}
