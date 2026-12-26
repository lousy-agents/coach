package doctor_test

import (
	"os"
	"strings"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// kindRows returns the rows of the table in spec.md that says which rules read each kind of file: by the kind's name, the
// path given for it and the rules, sorted, or none for "No rule".
func kindRows() map[string]kindRow {
	body, err := os.ReadFile(specDocPath)
	Expect(err).NotTo(HaveOccurred())
	_, section, found := strings.Cut(string(body), "### What each rule reads\n")
	Expect(found).To(BeTrue(), "spec.md has no section \"What each rule reads\"")
	section, _, _ = strings.Cut(section, "\n### ")
	rows := map[string]kindRow{}
	for line := range strings.Lines(section) {
		cells := strings.Split(strings.Trim(strings.TrimSpace(line), "|"), "|")
		if len(cells) != 3 || !strings.HasPrefix(strings.TrimSpace(cells[0]), "`") {
			continue
		}
		rows[unquoted(cells[0])] = kindRow{path: unquoted(cells[1]), rules: rulesNamed(cells[2])}
	}
	return rows
}

func unquoted(cell string) string { return strings.Trim(strings.TrimSpace(cell), "`") }

func rulesNamed(cell string) []string {
	rules := []string{}
	for _, rule := range strings.Split(cell, ",") {
		if name := unquoted(rule); name != "No rule" {
			rules = append(rules, name)
		}
	}
	return sorted(rules)
}

type kindRow struct {
	path  string
	rules []string
}

var _ = Describe("which rules read each kind of agent file (#1427; consensus panel round 25, Q7)", func() {
	It("has a row in spec.md for every kind the catalog knows, and for no other", func() {
		spec, err := doctor.BuiltinSpec()
		Expect(err).NotTo(HaveOccurred())
		rows, kinds := kindRows(), fileKinds(*spec)

		for kind, path := range kinds {
			Expect(rows).To(HaveKey(kind))
			Expect(rows[kind].path).To(Equal(path), kind)
		}
		Expect(rows).To(HaveLen(len(kinds)))
	})

	It("names in each row the rules whose entry in criteria.json covers the kind, or says that no rule reads it", func() {
		spec, err := doctor.BuiltinSpec()
		Expect(err).NotTo(HaveOccurred())

		for kind, row := range kindRows() {
			Expect(row.rules).To(Equal(rulesReading(*spec, row.path)), kind)
		}
	})
})
