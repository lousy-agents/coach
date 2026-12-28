package claudefront

import (
	"errors"

	"github.com/lousy-agents/coach/pkg/noshow/internal/jstext"
	"github.com/lousy-agents/coach/pkg/noshow/internal/yamlblock"
)

var (
	// ErrTooLong: the block is longer than MaxLength, so Claude Code reads nothing from it.
	ErrTooLong = errors.New("claudefront: too long")
	// ErrTooManyAliases: Claude Code reads nothing from a block whose aliases stand for too much, by a measure that is not
	// known, so whether it reads this one is not.
	ErrTooManyAliases = errors.New("claudefront: too many aliases")
)

const (
	// MaxLength is how many UTF-16 units of frontmatter Claude Code reads.
	MaxLength = 65536
	// A block of at most aliasLength bytes with at most maxAliases aliases was always read.
	maxAliases  = 10
	aliasLength = 512
)

// Keys are the keys of a file's frontmatter.
type Keys struct {
	block   []byte
	mapping yamlblock.Mapping
	// written maps places in the text that was parsed to places in the block, when the block was parsed again with quotes
	// put in.
	written *rewritten
}

// Read reads block, the text between the lines of dashes: as YAML, and when that fails once more with quotes put around the
// values that may need them. Its errors are the two above and those of yamlblock. It calls tick as it reads, and stops when
// tick returns false.
func Read(block []byte, tick func() bool) (Keys, error) {
	if len(block) > MaxLength && jstext.Length(block) > MaxLength {
		return Keys{}, ErrTooLong
	}
	mapping, err := yamlblock.Parse(block, tick)
	if !errors.Is(err, yamlblock.ErrSyntax) {
		return keysOf(mapping, nil, block, err)
	}
	again, ok := quoteValues(block, tick)
	if !ok {
		return Keys{}, err
	}
	mapping, err = yamlblock.Parse(again.text, tick)
	return keysOf(mapping, again, block, err)
}

func keysOf(mapping yamlblock.Mapping, written *rewritten, block []byte, err error) (Keys, error) {
	switch {
	case err != nil:
		return Keys{}, err
	case mapping.Aliases > maxAliases, mapping.Aliases > 0 && len(block) > aliasLength:
		return Keys{}, ErrTooManyAliases
	}
	return Keys{block: block, mapping: mapping, written: written}, nil
}

// Value returns the value of the key name.
func (k Keys) Value(name string) (yamlblock.Value, bool) { return k.mapping.Value(name) }

// Strings yields each string that the key name gives, and where it is written in the block.
func (k Keys) Strings(name string, yield func(text string, at yamlblock.Span) bool) {
	value, found := k.mapping.Value(name)
	if !found {
		return
	}
	value.Strings(func(text string, at yamlblock.Span) bool { return yield(text, k.written.original(at)) })
}
