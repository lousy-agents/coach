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

func newStore() reviewrecords.Store {
	GinkgoHelper()
	root := GinkgoT().TempDir()
	return reviewrecords.Store{Dir: filepath.Join(root, "committed"), HeldDir: filepath.Join(root, "held"), Known: []string{hostAccount}}
}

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

	BeforeEach(func() { store = newStore() })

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
		Entry("a Claude token after a colour code", "token", "\x1b[32msk-ant-oat01-"+strings.Repeat("Ab3", 12)),
		Entry("a Claude token in a URL", "token", "key%3Dsk-ant-oat01-"+strings.Repeat("Ab3", 12)),
		Entry("a Hugging Face token", "token", "hf_"+strings.Repeat("Ab3", 12)),
		Entry("a Stripe key", "token", "sk_live_"+strings.Repeat("Ab3", 8)),
		Entry("an unquoted secret", "token", "DB_PASSWORD="+strings.Repeat("Ab3", 8)),
		Entry("an unquoted secret with a suffix", "token", "AWS_SECRET_ACCESS_KEY="+strings.Repeat("Ab3", 8)),
		Entry("a basic authorization header", "token", "Authorization: Basic "+strings.Repeat("Ab3", 8)),
		Entry("a password in a URL", "token", "postgres://app:pa55word@db:5432/x"),
		Entry("a bearer header", "token", "Bearer "+strings.Repeat("Ab3", 8)),
		Entry("a private key", "token", "-----BEGIN OPENSSH PRIVATE KEY-----"),
		Entry("an email address", "address", "owner@mail.sample.dev"),
		Entry("an email address in a URL", "address", "owner%40mail.sample.dev"),
		Entry("an international email address", "address", "jo@müller.dev"),
		Entry("an account UUID", "account_identifier", "3f2b8c1e-9d4a-4c7b-8e21-5a6f7b8c9d0e"),
		Entry("a user identifier", "account_identifier", "user_01"+strings.Repeat("Ab3", 7)),
		Entry("an organisation identifier", "account_identifier", "org_01"+strings.Repeat("Ab3", 7)),
		Entry("an organisation identifier with a dash", "account_identifier", "org-"+strings.Repeat("Ab3", 8)),
		Entry("an AWS account", "account_identifier", "arn:aws:iam::123456789012:role/x"),
		Entry("the host's own account, in any case", "known_value", strings.ToLower(hostAccount)),
		Entry("a Linux home path", "home_path", "/home/sample/src"),
		Entry("a home path in a file URL", "home_path", "file:///home/sample/src"),
		Entry("a home path in a diff header", "home_path", "diff --git a/home/sample/base/x.go b/home/sample/new/x.go"),
		Entry("a home path under another root", "home_path", "/var/home/sample/src"),
		Entry("a home path after a colour code", "home_path", "\x1b[32m/home/sample/src"),
		Entry("a home path on a network host", "home_path", "file://mybox/home/sample/src"),
		Entry("a home path on another volume", "home_path", "/Volumes/Mac/Users/sample/src"),
		Entry("a home path after git's other diff prefixes", "home_path", "diff --git i/home/sample/x w/home/sample/x"),
		Entry("a home path in an encoded URL", "home_path", "file%3A%2F%2F%2Fhome%2Fsample%2Fsrc"),
		Entry("a bare session directory name", "home_path", "-home-sample-src"),
		Entry("root's home path", "home_path", "/root/.claude"),
		Entry("root's home itself", "home_path", "/root"),
		Entry("a macOS home path", "home_path", "/Users/sample/src"),
		Entry("a Windows home path", "home_path", `C:\Users\sample\src`),
		Entry("a mounted Windows home path", "home_path", "/mnt/c/Users/sample/src"),
		Entry("a home path in a session directory name", "home_path", "projects/-Users-sample-src"),
	)

	DescribeTable("sees through JSON escapes, wherever the JSON is (R17)", func(kind, text string) {
		record := recordFor("blind")
		record.Findings = reviewrecords.Known([]reviewrecords.Finding{{At: startedAt, Text: text}})

		receipt, err := store.Write(record)

		Expect(err).NotTo(HaveOccurred())
		Expect(receipt.HeldBack).To(ConsistOf(reviewrecords.Hit{Kind: kind, Path: "/findings/0/text"}))
	},
		Entry("an address", "address", `{"sentence":"ask owner\u0040mail.sample.dev"}`),
		Entry("an address in broken JSON", "address", `{"sentence":"ask owner\u0040mail.sample.dev`),
		Entry("a path with escaped slashes", "home_path", `see: {"file":"\/home\/sample\/src"}`),
		Entry("a path after an escaped colour code", "home_path", `{"sentence":"in \u001b[32m/home/sample/src"}`),
		Entry("a path after an escaped newline", "home_path", `{"sentence":"in\n/home/sample/src"}`),
	)

	DescribeTable("does not hold back what only looks private (R17)", func(text string) {
		record := recordFor("blind")
		record.Trees[0].Diff = text

		receipt, err := store.Write(record)

		Expect(err).NotTo(HaveOccurred())
		Expect(receipt.HeldBack).To(BeEmpty())
	},
		Entry("a reserved example address", `user := "bob@example.com"`),
		Entry("a module version", "github.com/onsi/gomega@v1.47.7"),
		Entry("a git remote", "git@github.com:onsi/gomega.git"),
		Entry("a repository directory called home", "+++ b/src/home/page.ts"),
		Entry("an import from a directory called home", `import { Page } from "@/components/home/Page"`),
		Entry("a repository directory called Users", "+++ b/src/Users/List.tsx"),
		Entry("a commit hash", strings.Repeat("9", 40)),
		Entry("a variable called token", "token := issueSessionTokenForRequest(ctx)"),
	)

	It("refuses to list a held record whose own identifier is private, and says so without the value (R17)", func() {
		record := recordFor("blind")
		record.BlockID = "3f2b8c1e-9d4a-4c7b-8e21-5a6f7b8c9d0e"

		_, err := store.Write(record)

		Expect(err).To(MatchError(And(ContainSubstring("account_identifier"), Not(ContainSubstring(record.BlockID)))))
		Expect(store.Dir).NotTo(BeADirectory())
		Expect(everythingUnder(store.HeldDir)).To(ContainSubstring(record.BlockID), "the trial itself is not lost")
	})

	It("does not publish a private map key through the path it lists (R17)", func() {
		grades := gradesFor()
		grades.Detectors["/home/sample/bin/gocognit"] = "owner@mail.sample.dev"

		receipt, err := store.WriteGrades(grades)

		Expect(err).NotTo(HaveOccurred())
		Expect(receipt.HeldBack).To(ConsistOf(
			reviewrecords.Hit{Kind: "home_path", Path: "/detectors"},
			reviewrecords.Hit{Kind: "address", Path: "/detectors/?"},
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
		Entry("that was held back and whose notice is lost", "+/home/sample/src\n", "+a\n", "committed/go-007.blind.study_prompt.1.1.held.json"),
		Entry("that was held back and whose record is on another machine", "+/home/sample/src\n", "+a\n", "held/go-007.blind.study_prompt.1.1.json"),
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
		Entry("another reviewer", func(r *reviewrecords.Record) { *r.Reviewer = "code_review" }),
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
		Entry("held records reached through a link into the committed directory", func(s *reviewrecords.Store) {
			Expect(os.MkdirAll(s.Dir, 0o755)).To(Succeed())
			Expect(os.Symlink(s.Dir, s.HeldDir)).To(Succeed())
		}, "held"),
		Entry("held records inside a git repository", func(s *reviewrecords.Store) {
			Expect(os.MkdirAll(filepath.Join(filepath.Dir(s.HeldDir), ".git"), 0o755)).To(Succeed())
		}, "held"),
		Entry("a private word list that cannot be read", func(s *reviewrecords.Store) {
			s.TermsFile = filepath.Join(s.HeldDir, "missing.txt")
		}, "private terms"),
		Entry("a private word list with no words", func(s *reviewrecords.Store) { s.TermsFile = termsFile(" \n\n") }, "private terms"),
		Entry("a private word list that is not UTF-8", func(s *reviewrecords.Store) { s.TermsFile = termsFile("quokk\xffnaut\n") }, "private terms"),
		Entry("a private word list inside a git repository", func(s *reviewrecords.Store) {
			s.TermsFile = termsFile("quokkanaut\n")
			Expect(os.Mkdir(filepath.Join(filepath.Dir(s.TermsFile), ".git"), 0o755)).To(Succeed())
		}, "private terms"),
	)

	DescribeTable("holds back a record with a term from the private word list, and never repeats the term (R17)", func(text string) {
		store.TermsFile = termsFile("\ufeffWombatine\n\n  Quokkanaut  \r\nproject zephyrine\n")
		record := recordFor("blind")
		record.Trees[0].Diff = text

		receipt, err := store.Write(record)

		Expect(err).NotTo(HaveOccurred())
		Expect(receipt.HeldBack).To(ConsistOf(reviewrecords.Hit{Kind: "private_term", Path: "/trees/0/diff"}))
		Expect(strings.ToLower(everythingUnder(store.Dir))).NotTo(Or(ContainSubstring("quokkanaut"), ContainSubstring("wombatine"), ContainSubstring("zephyrine")))
	},
		Entry("in any case", "+// QUOKKANAUT\n"),
		Entry("inside a name", "+func newQuokkanautClient() {}\n"),
		Entry("on the first line, after a byte-order mark", "+// wombatine\n"),
		Entry("of two words", "+// for Project Zephyrine\n"),
		Entry("of two words joined in code", "+type ProjectZephyrine struct{}\n"),
		Entry("of two words over two lines", "+// Project\n+// Zephyrine\n"),
	)

	It("does not repeat a private term that is in the record's own name (R17)", func() {
		store.TermsFile = termsFile("quokkanaut")
		record := recordFor("blind")
		record.BlockID = "quokkanaut-1"

		_, err := store.Write(record)

		Expect(err).To(MatchError(And(ContainSubstring("private_term"), Not(ContainSubstring("quokkanaut")))))
	})

	It("keeps held records readable by their owner only (R17)", func() {
		record := recordFor("blind")
		record.Trees[0].Diff = "/home/sample/src"

		receipt, err := store.Write(record)
		Expect(err).NotTo(HaveOccurred())

		for path, mode := range map[string]os.FileMode{receipt.Path: 0o600, store.HeldDir: 0o700} {
			info, err := os.Stat(path)
			Expect(err).NotTo(HaveOccurred())
			Expect(info.Mode().Perm()).To(Equal(mode))
		}
	})
})

func termsFile(content string) string {
	GinkgoHelper()
	path := filepath.Join(GinkgoT().TempDir(), "terms.txt")
	Expect(os.WriteFile(path, []byte(content), 0o600)).To(Succeed())
	return path
}
