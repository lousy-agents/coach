package vscodefront

// quoted reads text in quotes, or to the end when nothing closes them. A line's end in them reads as a space, and each blank
// line after it as a line's end.
func (s *scanner) quoted(quote byte) token {
	opened := s.token(scalar, s.pos)
	s.pos++
	kept := keptText{}
	spaces := 0
	for steps := 1; s.pos < len(s.text); steps++ {
		c := s.text[s.pos]
		switch {
		case steps%workPerTick == 0 && !s.tick():
			s.pos = len(s.text)
		case c == quote && quote == '\'' && s.at(s.pos+1) == quote:
			kept.add(quote)
			s.pos, spaces = s.pos+2, 0
		case c == quote:
			s.pos++
			opened.end, opened.text = s.pos, kept
			return opened
		case c == '\\' && quote == '"':
			s.escape(&kept)
			spaces = 0
		case c == '\n' || c == '\r':
			kept = kept[:max(0, len(kept)-spaces)]
			s.foldLines(&kept)
		default:
			spaces++
			if c != ' ' && c != '\t' {
				spaces = 0
			}
			kept.add(c)
			s.pos++
		}
	}
	opened.end, opened.text = s.pos, kept
	return opened
}

func (s *scanner) foldLines(kept *keptText) {
	s.skipLineEnd()
	blank := 0
	for s.skipSpaces(); newlineLength(s.text[s.pos:]) > 0; s.skipSpaces() {
		s.skipLineEnd()
		kept.add('\n')
		blank++
		if blank%workPerTick == 0 && !s.tick() {
			s.pos = len(s.text)
		}
	}
	if blank == 0 {
		kept.add(' ')
	}
}

// skipLineEnd goes past the end of a line inside a token, which starts no line of tokens.
func (s *scanner) skipLineEnd() { s.pos += newlineLength(s.text[s.pos:]) }
