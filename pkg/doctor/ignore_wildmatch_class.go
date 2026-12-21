package doctor

// wildClasses are the character classes git's wildmatch knows, over ASCII bytes only, as git's own ctype table defines
// them: space is tab, LF, CR and space, without git leaving out vertical tab and form feed by accident here, because
// git's isspace leaves them out too; no byte above 0x7f is in any class.
var wildClasses = map[string]func(byte) bool{
	"alnum":  func(c byte) bool { return isASCIILetter(c) || isASCIIDigit(c) },
	"alpha":  isASCIILetter,
	"blank":  func(c byte) bool { return c == ' ' || c == '\t' },
	"cntrl":  func(c byte) bool { return c < 0x20 || c == 0x7f },
	"digit":  isASCIIDigit,
	"graph":  func(c byte) bool { return c > 0x20 && c < 0x7f },
	"lower":  func(c byte) bool { return c >= 'a' && c <= 'z' },
	"print":  func(c byte) bool { return c >= 0x20 && c < 0x7f },
	"punct":  func(c byte) bool { return c > 0x20 && c < 0x7f && !isASCIILetter(c) && !isASCIIDigit(c) },
	"space":  func(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\r' },
	"upper":  func(c byte) bool { return c >= 'A' && c <= 'Z' },
	"xdigit": func(c byte) bool { return isASCIIDigit(c) || (c|0x20 >= 'a' && c|0x20 <= 'f') },
}

// wildClassSets holds each class as the set of bytes in it, built once.
var wildClassSets = func() map[string]byteSet {
	sets := make(map[string]byteSet, len(wildClasses))
	for name, holds := range wildClasses {
		var set byteSet
		for c := range 256 {
			if holds(byte(c)) {
				set.add(byte(c))
			}
		}
		sets[name] = set
	}
	return sets
}()

func isASCIILetter(c byte) bool { return c|0x20 >= 'a' && c|0x20 <= 'z' }

func isASCIIDigit(c byte) bool { return c >= '0' && c <= '9' }
