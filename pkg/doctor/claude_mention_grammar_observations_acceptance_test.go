package doctor_test

import (
	"slices"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("how Claude Code 2.1.358 reads the @ mentions in a command or skill (docs/doctor/claude-code-load-set.md)", func() {
	forms := readObserved[struct {
		Rows   []observedForm `json:"rows"`
		Places []observedForm `json:"places"`
	}]("mention-forms-2.1.358.json")
	texts := readObserved[struct {
		Ordinary []observedPrompt `json:"ordinary"`
		Hostile  []observedPrompt `json:"hostile"`
	}]("mention-texts-2.1.358.json")
	// silent are the rows that doctor does not decide, with what it takes Claude Code to load there. It gives no finding.
	silent := map[string][]string{
		// The person types a part of the path, or a shell command puts its output in the mention's place.
		"arguments as a list": {}, "arguments in one text": {}, "$ARGUMENTS with letters after it": {}, "a shell command": {"docs/x.md"},
		// Doctor does not read the backslash that keeps Claude Code from filling in $1.
		"a backslash before $1": {},
	}

	for _, row := range forms.Rows {
		It("in "+row.About, func() {
			loaded := doctor.MentionedFiles(doctor.Input{FS: row.tree()}, row.Reads, []byte(row.Files[row.Reads]))

			want, isSilent := silent[row.About]
			if !isSilent {
				want = slices.Sorted(slices.Values(row.Loaded))
			} else {
				Expect(findingsOf(runOnce(doctor.Input{FS: row.tree()}), brokenMention)).To(BeEmpty())
			}
			Expect(loaded).To(ConsistOf(want))
		})
	}

	for _, row := range forms.Places {
		It("as a command or skill, or not: "+row.About, func() {
			tree := row.tree()
			delete(tree, "docs/x.md")

			Expect(slices.Contains(subjectsOf(runOnce(doctor.Input{FS: tree}), brokenMention), "docs/x.md")).To(Equal(slices.Contains(row.Loaded, "docs/x.md")))
		})
	}

	for _, text := range texts.Ordinary {
		It("in ordinary prose, "+text.About, func() { Expect(text.loadedByDoctor()).To(Equal(text.Loaded)) })
	}

	It("in text of random marks, but for a few mentions after a double quote or a bracket right after an @ that nothing closes", func() {
		loads, differences := 0, 0
		for _, text := range texts.Hostile {
			loads += len(text.Loaded)
			differences += countDifferences(text.loadedByDoctor(), text.Loaded)
		}

		Expect(loads).To(BeNumerically(">", 200))
		Expect(differences).To(BeNumerically("<=", loads/50))
	})
})
