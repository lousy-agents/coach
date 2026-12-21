package doctor_test

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
)

// classBoundaryBytes sit at or next to the edges of the bracket classes, so each class's row tells its members from its
// neighbours (review round 4, R4-L2). The slash and the newline, which cannot be in a name, are left out, and so is ':',
// which git reads as pathspec magic at the start of a path.
const classBoundaryBytes = "\x01\t\v\r\x1f !09;@AFGZ[`afgz{~\x7f"

var bracketClasses = []string{"alnum", "alpha", "blank", "cntrl", "digit", "graph", "lower", "print", "punct", "space", "upper", "xdigit"}

// classEntries is one row for each bracket class, against a file named for each of classBoundaryBytes.
func classEntries() []TableEntry {
	files := strings.Split(strings.Join(strings.Split(classBoundaryBytes, ""), "_\x00")+"_", "\x00")
	entries := make([]TableEntry, 0, len(bracketClasses))
	for _, class := range bracketClasses {
		entries = append(entries, Entry("the class [:"+class+":] takes the bytes git's does (review round 4, R4-L2)",
			rootIgnore("[[:"+class+":]]_\n", files...), nil))
	}
	return entries
}
