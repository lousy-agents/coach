package doctor

import "slices"

// mergedTokens returns whole, the tokens of a passage's whole text, with those that are not among plain hidden, and with
// withPlain the rest of plain too, all sorted by where they start.
func mergedTokens(whole, plain []tokenSpan, withPlain bool) []tokenSpan {
	merged := make([]tokenSpan, 0, len(whole)+len(plain))
	plainOnly := []tokenSpan{}
	for _, span := range whole {
		for len(plain) > 0 && plain[0].start < span.start {
			plainOnly, plain = append(plainOnly, plain[0].inPlainTextOnly()), plain[1:]
		}
		span.hidden = len(plain) == 0 || plain[0].start != span.start || plain[0].end != span.end
		if !span.hidden {
			span, plain = plain[0], plain[1:]
		}
		merged = append(merged, span)
	}
	if !withPlain {
		return merged
	}
	for _, span := range plain {
		plainOnly = append(plainOnly, span.inPlainTextOnly())
	}
	merged = append(merged, plainOnly...)
	slices.SortStableFunc(merged, byStart)
	return merged
}

// withGluedTokens returns found and glued, sorted by where they start.
func withGluedTokens(found, glued []tokenSpan) []tokenSpan {
	if len(glued) == 0 {
		return found
	}
	all := slices.Concat(found, glued)
	slices.SortStableFunc(all, byStart)
	return all
}

func byStart(a, b tokenSpan) int { return a.start - b.start }

func byReading(a, b importToken) int { return int(a.readIn) - int(b.readIn) }
