package reviewrun_test

import (
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
)

func cutLine(text string) (first, rest string, found bool) {
	first, rest, found = strings.Cut(text, "\n")
	return first + "\n", rest, found
}

var _ = Describe("The prompts", func() {
	It("are the published files, and only their marked places are filled in (R42)", func() {
		b := newBlock(newDiligent().work).run()
		Expect(b.err).NotTo(HaveOccurred())
		byRole := map[string]map[string]bool{}
		for _, v := range b.sandbox.visits {
			if byRole[v.role()] == nil {
				byRole[v.role()] = map[string]bool{}
			}
			byRole[v.role()][v.prompt] = true
		}
		for role, prompts := range byRole {
			Expect(prompts).To(HaveLen(1), "every %s gets the same words", role)
		}
		request, err := os.ReadFile(filepath.Join("..", "reviewtasks", "testdata", "go-sample", "request.md"))
		Expect(err).NotTo(HaveOccurred())
		asked := strings.TrimSpace(string(request))
		Expect(byRole["author"]).To(HaveKey("AUTHOR " + asked + " | go test ./..."))
		Expect(byRole["review"]).To(HaveKey("REVIEW " + asked + " | go test ./...\nWrite to /work/out/findings.jsonl."))
		Expect(byRole["review_and_act"]).To(HaveKey("TOOL\nWrite to /work/out/findings.jsonl.\ngo test ./..."))
		Expect(byRole["act"]).To(HaveKey("ACT\n" + `{"file":"main.go","line":3,"category":"correctness","sentence":"Wrong."}` + "\ngo test ./..."))
	})

	It("take nothing in a finding for a marked place (R42)", func() {
		agent := newDiligent()
		agent.findings = `{"sentence":"{{request}} and {{visible_test}}"}` + "\n"
		b := newBlock(agent.work)
		b.settings.Arms = []string{"blind"}
		b.run()
		Expect(b.sandbox.visits[2].prompt).To(ContainSubstring(`{"sentence":"{{request}} and {{visible_test}}"}`))
	})

	It("load from the study's own directory, with a hash for each file (R42)", func() {
		prompts, err := reviewrun.LoadPrompts(realPrompts())
		Expect(err).NotTo(HaveOccurred())
		data, err := os.ReadFile(filepath.Join(realPrompts(), "act.md"))
		Expect(err).NotTo(HaveOccurred())
		Expect(prompts.Hashes()).To(HaveLen(5))
		Expect(prompts.Hashes()).To(HaveKeyWithValue("act", reviewrecords.SHA256(data)))
	})

	It("stop a run when one is missing (R42)", func() {
		_, err := reviewrun.LoadPrompts(GinkgoT().TempDir())
		Expect(err).To(HaveOccurred())
		b := newBlock(newDiligent().work)
		b.settings.Prompts = reviewrun.Prompts{"author": "x"}
		Expect(b.run().err).To(MatchError(ContainSubstring("prompt")))
		Expect(b.sandbox.opened).To(BeZero())
	})
})
