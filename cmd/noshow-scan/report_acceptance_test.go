package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/lousy-agents/coach/pkg/noshow"
	"github.com/lousy-agents/coach/pkg/noshow/osfs"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const conformanceCases = "../../pkg/noshow/conformance/testdata/cases"

type ignoresNothing struct{}

func (ignoresNothing) Ignored(string, bool) bool { return false }

// libraryReport is what noshow itself says about root, given the same inputs as the command gives it.
func libraryReport(root string) []byte {
	GinkgoHelper()
	repository, err := osfs.Open(root)
	Expect(err).NotTo(HaveOccurred())
	defer repository.Close()
	report, err := noshow.Run(context.Background(), noshow.Input{
		FS: repository, Ignore: noshow.IgnoreInput{Matcher: ignoresNothing{}}, ListFiles: true,
	})
	Expect(err).NotTo(HaveOccurred())
	body, err := json.Marshal(report)
	Expect(err).NotTo(HaveOccurred())
	return body
}

func report(raw json.RawMessage) noshow.Report {
	GinkgoHelper()
	var decoded noshow.Report
	Expect(json.Unmarshal(raw, &decoded)).To(Succeed())
	return decoded
}

var _ = Describe("the answer of noshow-scan", func() {
	When("a repository is scanned", func() {
		It("is {schema_version, report} with noshow's report unchanged and every admitted file listed", func() {
			root := GinkgoT().TempDir()
			write(root, "CLAUDE.md", "@docs/missing.md\n@shared/rules.md\n")
			write(root, "real/rules.md", "See [gone](gone.md).\n")
			link(root, "shared", "real")
			link(root, "AGENTS.md", "CLAUDE.md")

			got := scanned(requestFor(root))

			Expect(got.SchemaVersion).To(Equal("1"))
			Expect(string(got.Report)).To(Equal(string(libraryReport(root))))
			Expect(report(got.Report).Findings).NotTo(BeEmpty())
			Expect(report(got.Report).Facts.Files).To(ContainElements("CLAUDE.md", "real/rules.md", "shared/rules.md"))
		})

		It("is the library's report for every conformance repository tree", func() {
			cases, err := os.ReadDir(conformanceCases)
			Expect(err).NotTo(HaveOccurred())
			compared := 0
			for _, entry := range cases {
				root, err := filepath.Abs(filepath.Join(conformanceCases, entry.Name(), "repo"))
				Expect(err).NotTo(HaveOccurred())
				if _, err := os.Stat(root); err != nil {
					continue
				}

				got := scanned(requestFor(root))

				Expect(string(got.Report)).To(Equal(string(libraryReport(root))), "case %s", entry.Name())
				compared++
			}
			Expect(compared).To(BeNumerically(">", 20))
		})
	})

	When("the request sets limits", func() {
		It("applies them and leaves the others at noshow's defaults", func() {
			root := GinkgoT().TempDir()
			write(root, "a.md", "")
			write(root, "b.md", "")
			request := requestFor(root)
			request["limits"] = map[string]any{"max_entries": 1}

			got := report(scanned(request).Report)

			Expect(got.Inputs.Limits.MaxEntries).To(Equal(1))
			Expect(got.Inputs.Limits.MaxDepth).To(Equal(10))
			Expect(got.Complete).To(BeFalse())
		})

		It("lowers no limit that is above noshow's default", func() {
			request := requestFor(GinkgoT().TempDir())
			request["limits"] = map[string]any{"max_depth": 35, "max_entries": 2_000_000, "max_link_copies": 200_000}

			got := report(scanned(request).Report)

			Expect(got.Inputs.Limits.MaxDepth).To(Equal(35))
			Expect(got.Inputs.Limits.MaxEntries).To(Equal(2_000_000))
			Expect(got.Inputs.Limits.MaxLinkCopies).To(Equal(200_000))
		})
	})
})
