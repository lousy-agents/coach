package doctor

import (
	"encoding/json"
	"fmt"
	"slices"
)

const brokenReferenceMethod = "inventory.brokenReference"

// brokenReferenceArgs: the rule finds each Markdown link, and each frontmatter see, references or requires value, in an
// instruction file of one of InstructionFormats, whose relative target is not in the tree. The list is required and
// says which files the rule reads.
type brokenReferenceArgs struct {
	InstructionFormats []string `json:"instruction_formats"`
}

func decodeBrokenReferenceArgs(raw json.RawMessage, _ specData) (checkArgs, error) {
	args, err := decodeArgs(raw, func(args brokenReferenceArgs) error {
		return firstUnmet(
			require(len(args.InstructionFormats) > 0, "instruction_formats is required"),
			require(!slices.ContainsFunc(args.InstructionFormats, isNotInstructionFormat),
				"instruction_formats holds a value that is not a known format"),
		)
	})
	return checkArgs{brokenReference: args}, err
}

func isNotInstructionFormat(format string) bool { return !instructionFormatValues[format] }

// requireOneReferenceRule refuses a second rule that uses inventory.brokenReference: a run reads each file's
// references once, for one rule.
func requireOneReferenceRule(criteria []criterion) error {
	seen := false
	for _, c := range criteria {
		if c.CheckMethod != brokenReferenceMethod {
			continue
		}
		if seen {
			return fmt.Errorf("criterion %q: only one rule may use %s", c.ID, brokenReferenceMethod)
		}
		seen = true
	}
	return nil
}

// referenceRule returns the rule that uses inventory.brokenReference, and false when the spec has none.
func (s specData) referenceRule() (criterion, bool) {
	at := slices.IndexFunc(s.Criteria, func(c criterion) bool { return c.args.brokenReference != nil })
	if at < 0 {
		return criterion{}, false
	}
	return s.Criteria[at], true
}
