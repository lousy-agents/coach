package reviewrecords_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
)

const hostAccount = "Sample-Owner-42"

// everythingUnder is the names and contents of all files under dir, as a commit would publish them.
func everythingUnder(dir string) string {
	GinkgoHelper()
	var all strings.Builder
	Expect(filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		all.WriteString(path + "\n" + string(data))
		return err
	})).To(Succeed())
	return all.String()
}

var _ = Describe("writing a raw record", func() {
	var store reviewrecords.Store

	BeforeEach(func() {
		root := GinkgoT().TempDir()
		store = reviewrecords.Store{Dir: filepath.Join(root, "committed"), HeldDir: filepath.Join(root, "held"), Known: []string{hostAccount}}
	})

	It("puts a clean record in the committed directory with the hash of its bytes (R16)", func() {
		receipt, err := store.Write(recordFor("blind"))

		Expect(err).NotTo(HaveOccurred())
		Expect(receipt.HeldBack).To(BeEmpty())
		Expect(filepath.Dir(receipt.Path)).To(Equal(store.Dir))
		data, err := os.ReadFile(receipt.Path)
		Expect(err).NotTo(HaveOccurred())
		Expect(reviewrecords.SHA256(data)).To(Equal(receipt.SHA256))
		Expect(reviewrecords.Decode(data)).To(Equal(recordFor("blind")))
	})

	DescribeTable("holds back a record with private data, and lists the kind but not the value (R17)",
		func(kind, private string) {
			record := recordFor("blind")
			record.Trees[0].Diff = "+// see " + private + " for more\n"

			receipt, err := store.Write(record)

			Expect(err).NotTo(HaveOccurred())
			Expect(receipt.HeldBack).To(ContainElement(reviewrecords.Hit{Kind: kind, Path: "/trees/0/diff"}))
			Expect(filepath.Dir(receipt.Path)).To(Equal(store.HeldDir))
			Expect(everythingUnder(store.Dir)).To(And(ContainSubstring(kind), ContainSubstring("/trees/0/diff"), Not(ContainSubstring(private))))
			held, err := os.ReadFile(receipt.Path)
			Expect(err).NotTo(HaveOccurred())
			Expect(reviewrecords.Decode(held)).To(Equal(record))
		},
		Entry("a Claude token", "token", "sk-ant-oat01-"+strings.Repeat("Ab3", 12)),
		Entry("a GitHub token", "token", "ghp_"+strings.Repeat("Ab3", 12)),
		Entry("a fine-grained GitHub token", "token", "github_pat_"+strings.Repeat("Ab3", 12)),
		Entry("an AWS key", "token", "AKIA"+strings.Repeat("AB34", 4)),
		Entry("an npm token", "token", "npm_"+strings.Repeat("Ab3", 12)),
		Entry("a Slack token", "token", "xoxb-"+strings.Repeat("123", 5)),
		Entry("a JSON web token", "token", "eyJ"+strings.Repeat("hbG", 5)+".eyJ"+strings.Repeat("zdW", 5)+"."+strings.Repeat("c2l", 5)),
		Entry("a Google key", "token", "AIza"+strings.Repeat("Ab3", 12)),
		Entry("a GitLab token", "token", "glpat-"+strings.Repeat("Ab3", 8)),
		Entry("a quoted secret of another vendor", "token", `api_key = "`+strings.Repeat("Ab3", 8)+`"`),
		Entry("a bearer header", "token", "Bearer "+strings.Repeat("Ab3", 8)),
		Entry("a private key", "token", "-----BEGIN OPENSSH PRIVATE KEY-----"),
		Entry("an email address", "address", "owner@mail.sample.dev"),
		Entry("an email address in a URL", "address", "owner%40mail.sample.dev"),
		Entry("an account UUID", "account_identifier", "3f2b8c1e-9d4a-4c7b-8e21-5a6f7b8c9d0e"),
		Entry("a user identifier", "account_identifier", "user_01"+strings.Repeat("Ab3", 7)),
		Entry("an organisation identifier", "account_identifier", "org_01"+strings.Repeat("Ab3", 7)),
		Entry("the host's own account, in any case", "known_value", strings.ToLower(hostAccount)),
		Entry("a Linux home path", "home_path", "/home/sample/src"),
		Entry("a home path in a file URL", "home_path", "file:///home/sample/src"),
		Entry("root's home path", "home_path", "/root/.claude"),
		Entry("a macOS home path", "home_path", "/Users/sample/src"),
		Entry("a Windows home path", "home_path", `C:\Users\sample\src`),
		Entry("a mounted Windows home path", "home_path", "/mnt/c/Users/sample/src"),
		Entry("a home path in a session directory name", "home_path", "projects/-Users-sample-src"),
	)

	It("looks inside JSON text, where escapes hide a value (R17)", func() {
		record := recordFor("blind")
		record.Findings = []reviewrecords.Finding{{At: startedAt, Text: `{"sentence":"ask owner\u0040mail.sample.dev"}`}}

		receipt, err := store.Write(record)

		Expect(err).NotTo(HaveOccurred())
		Expect(receipt.HeldBack).To(ConsistOf(reviewrecords.Hit{Kind: "address", Path: "/findings/0/text"}))
	})

	DescribeTable("does not hold back what only looks private (R17)", func(text string) {
		record := recordFor("blind")
		record.Trees[0].Diff = text

		receipt, err := store.Write(record)

		Expect(err).NotTo(HaveOccurred())
		Expect(receipt.HeldBack).To(BeEmpty())
	},
		Entry("a reserved example address", `user := "bob@example.com"`),
		Entry("a module version", "github.com/onsi/gomega@v1.47.7"),
		Entry("a repository directory called home", "+++ b/src/home/page.ts"),
		Entry("a repository directory called Users", "+++ b/src/Users/List.tsx"),
		Entry("a commit hash", strings.Repeat("9", 40)),
		Entry("a variable called token", "token := issueSessionTokenForRequest(ctx)"),
	)

	It("refuses to list a held record whose own identifier is private, and says so without the value (R17)", func() {
		record := recordFor("blind")
		record.RunID = "3f2b8c1e-9d4a-4c7b-8e21-5a6f7b8c9d0e"

		_, err := store.Write(record)

		Expect(err).To(MatchError(And(ContainSubstring("account_identifier"), Not(ContainSubstring(record.RunID)))))
		Expect(store.Dir).NotTo(BeADirectory())
	})

	It("does not publish a private map key through the path it lists (R17)", func() {
		record := recordFor("blind")
		record.Versions.Detectors["/home/sample/bin/gocognit"] = "owner@mail.sample.dev"

		receipt, err := store.Write(record)

		Expect(err).NotTo(HaveOccurred())
		Expect(receipt.HeldBack).To(ConsistOf(
			reviewrecords.Hit{Kind: "home_path", Path: "/versions/detectors"},
			reviewrecords.Hit{Kind: "address", Path: "/versions/detectors/?"},
		))
		Expect(everythingUnder(store.Dir)).NotTo(ContainSubstring("sample"))
	})

	DescribeTable("never replaces a finished arm (R16, R17)", func(firstDiff, secondDiff, lost string) {
		first, second := recordFor("blind"), recordFor("blind")
		first.Trees[0].Diff, second.Trees[0].Diff = firstDiff, secondDiff
		_, err := store.Write(first)
		Expect(err).NotTo(HaveOccurred())
		root := filepath.Dir(store.Dir)
		if lost != "" {
			Expect(os.Remove(filepath.Join(root, lost))).To(Succeed())
		}
		before := everythingUnder(root)

		_, err = store.Write(second)

		Expect(err).To(MatchError(os.ErrExist))
		Expect(everythingUnder(root)).To(Equal(before))
	},
		Entry("that was clean, with a private one", "+a\n", "+/home/sample/src\n", ""),
		Entry("that was held back and whose notice is lost", "+/home/sample/src\n", "+a\n", "committed/go-007.blind.1.1.held.json"),
		Entry("that was held back and whose record is on another machine", "+/home/sample/src\n", "+a\n", "held/go-007.blind.1.1.json"),
	)

	It("lets one of several writers of the same arm win (R16)", func() {
		const writers = 16
		results := make([]error, writers)
		var group sync.WaitGroup
		for i := range writers {
			group.Go(func() {
				record := recordFor("blind")
				record.Trees[0].Diff = strings.Repeat("+a\n", i)
				_, results[i] = store.Write(record)
			})
		}
		group.Wait()

		won := 0
		for _, err := range results {
			if err == nil {
				won++
			} else {
				Expect(errors.Is(err, os.ErrExist)).To(BeTrue(), "%v", err)
			}
		}
		Expect(won).To(Equal(1))
	})

	DescribeTable("keeps every run of the same arm beside the first (R16)", func(change func(*reviewrecords.Record)) {
		second := recordFor("blind")
		change(&second)

		_, err := store.Write(recordFor("blind"))
		Expect(err).NotTo(HaveOccurred())
		_, err = store.Write(second)

		Expect(err).NotTo(HaveOccurred())
	},
		Entry("another repeat", func(r *reviewrecords.Record) { r.Repeat = 2 }),
		Entry("another attempt", func(r *reviewrecords.Record) { r.Attempt = 2 }),
	)

	DescribeTable("refuses a set-up that could publish private data (R17)", func(misconfigure func(*reviewrecords.Store), text string) {
		misconfigure(&store)

		_, err := store.Write(recordFor("blind"))

		Expect(err).To(MatchError(ContainSubstring(text)))
	},
		Entry("no committed directory", func(s *reviewrecords.Store) { s.Dir = "" }, "committed"),
		Entry("no held directory", func(s *reviewrecords.Store) { s.HeldDir = "" }, "held"),
		Entry("held records in the committed directory", func(s *reviewrecords.Store) { s.HeldDir = s.Dir }, "held"),
		Entry("held records under the committed directory", func(s *reviewrecords.Store) { s.HeldDir = filepath.Join(s.Dir, "held") }, "held"),
		Entry("no known host values, as when the account could not be read", func(s *reviewrecords.Store) { s.Known = nil }, "missing or empty"),
		Entry("an empty known host value", func(s *reviewrecords.Store) { s.Known = []string{hostAccount, ""} }, "missing or empty"),
	)
})
