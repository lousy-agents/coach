package doctor_test

import (
	"math/rand/v2"
	"strings"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// entryRunes are the characters encoding/json writes in more than one way: escaped, HTML-escaped, multi-byte, and
// plain.
var entryRunes = []string{"a", "/", "*", "\"", "\\", "\b", "\f", "\n", "\r", "\t", "\x00", "\x1f", "\x7f", "<", ">", "&",
	"\u2028", "\u2029", "é", "😀", "\uFFFD", " "}

func randomEntryText(random *rand.Rand) string {
	var b strings.Builder
	for range random.IntN(40) {
		b.WriteString(entryRunes[random.IntN(len(entryRunes))])
	}
	return b.String()
}

var _ = Describe("The bytes an apply_to entry is charged (consensus panel round 11, Q22, rule 5)", func() {
	It("equals what encoding/json writes for it, compactly, over random entries", func() {
		random := rand.New(rand.NewPCG(11, 22))
		for range 2000 {
			fact := doctor.PathPatterns{Path: randomEntryText(random), Values: []doctor.RepositoryText{},
				ValuesLeftOut: random.IntN(1000), LeftOut: random.IntN(2) == 0}
			for range random.IntN(5) {
				fact.Values = append(fact.Values, doctor.RepositoryText{Text: randomEntryText(random), Truncated: random.IntN(2) == 0})
			}

			Expect(doctor.ApplyToEntryBytes(fact)).To(Equal(entryBytes(fact)), "%#v", fact)
		}
	})
})
