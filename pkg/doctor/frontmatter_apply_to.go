package doctor

import "strings"

// Bounds on what one file's applyTo copies into a report, since its strings are repository data (DR-15, AC-2.7).
const (
	maxApplyToValueBytes = 1024
	maxApplyToValues     = 100
)

// applyToValues is applyTo's value as the report copies it: its first maxApplyToValues strings, each cut, and how many
// came after them.
type applyToValues struct {
	values  []RepositoryText
	leftOut int
}

func (v *applyToValues) add(s frontmatterString) {
	if len(v.values) == maxApplyToValues {
		v.leftOut++
		return
	}
	v.values = append(v.values, copyRepositoryText(s))
}

// copyRepositoryText converts s for the report and cuts it to maxApplyToValueBytes, reading no more than one byte
// past that, so a long value never costs more than its cut copy (review round 1, H1). Conversion never shortens text,
// and an invalid byte becomes three bytes of U+FFFD, so the first maxApplyToValueBytes+1 bytes decide every byte the
// copy keeps and whether it was cut: a longer value, or one the parser kept only the start of, always is.
func copyRepositoryText(s frontmatterString) RepositoryText {
	prefix := s.text[:min(len(s.text), maxApplyToValueBytes+1)]
	text, cut := cutText(repositoryText(prefix), maxApplyToValueBytes)
	return RepositoryText{Text: strings.Clone(text), Truncated: cut}
}
