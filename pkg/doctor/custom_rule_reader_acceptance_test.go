package doctor_test

import (
	"context"
	"io/fs"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// readerTree holds an admitted file, a link to it, a git-ignored file and a file in a skip-listed folder.
func readerTree() fstest.MapFS {
	return fstest.MapFS{
		"docs/a.md":         file("hello"),
		"link.md":           {Mode: fs.ModeSymlink, Data: []byte("docs/a.md")},
		".gitignore":        file("secret.md\n"),
		"secret.md":         file("ignored"),
		"node_modules/x.md": file("skipped"),
	}
}

var _ = Describe("A custom rule's file reader (AC-7.3)", func() {
	readThrough := func(fsys fs.FS, limits doctor.Limits, name string) readResult {
		var got readResult
		runOnce(doctor.Input{FS: fsys, Limits: limits, Rules: []doctor.Rule{readingRule("acme/reader", name, &got)}})
		return got
	}

	When("the rule reads a file the walk admitted", func() {
		It("returns the file's content", func() {
			got := readThrough(readerTree(), doctor.Limits{}, "docs/a.md")

			Expect(got.err).NotTo(HaveOccurred())
			Expect(string(got.content)).To(Equal("hello"))
		})

		It("returns, for a link the walk admitted, the content of the file it leads to", func() {
			got := readThrough(readerTree(), doctor.Limits{}, "link.md")

			Expect(got.err).NotTo(HaveOccurred())
			Expect(string(got.content)).To(Equal("hello"))
		})
	})

	When("the rule names a path the walk did not admit as a file", func() {
		DescribeTable("returns no content and an error that is fs.ErrNotExist, whether or not the FS holds the path",
			func(name string) {
				got := readThrough(readerTree(), doctor.Limits{}, name)

				Expect(got.content).To(BeNil())
				Expect(got.err).To(MatchError(fs.ErrNotExist))
			},
			Entry("a git-ignored file", "secret.md"),
			Entry("a file in a skip-listed folder", "node_modules/x.md"),
			Entry("a path where nothing is", "missing.md"),
			Entry("a folder", "docs"),
			Entry("the root", "."),
			Entry("an empty name", ""),
			Entry("an admitted file named with ./ in front, since names are compared as bytes (DR-5)", "./docs/a.md"),
			Entry("an admitted file named with a doubled slash", "docs//a.md"),
			Entry("an admitted file named as an absolute path", "/docs/a.md"),
			Entry("an admitted file named from above the root", "../docs/a.md"),
		)
	})

	When("an import names a file git-ignore skips, which Claude Code still loads (review round 1, M2)", func() {
		It("lists the import as ok in the facts, but refuses to read its target, which the walk did not admit", func() {
			var seen doctor.Facts
			var got readResult
			rule := fakeRule{id: "acme/imports", check: func(_ context.Context, in doctor.RuleInput) ([]doctor.Finding, error) {
				seen = in.Facts
				got.content, got.err = in.Reader.ReadFile("ignored.md")
				return nil, nil
			}}

			runOnce(doctor.Input{FS: claudeTree("@ignored.md\n", fstest.MapFS{".gitignore": file("ignored.md\n"), "ignored.md": file("x")}), Rules: []doctor.Rule{rule}})

			Expect(seen.Edges).To(HaveLen(1))
			Expect(seen.Edges[0].Status).To(Equal(doctor.EdgeOK))
			Expect(seen.Edges[0].To).To(Equal("ignored.md"))
			Expect(seen.Files).NotTo(ContainElement("ignored.md"))
			Expect(got.err).To(MatchError(fs.ErrNotExist))
		})
	})

	When("a tracked link leads to a file the ignore rules leave out at its own path (consensus panel round 17, Q1)", func() {
		ignoredTargets := func() fstest.MapFS {
			return fstest.MapFS{
				".gitignore":     file("secret.md\nsecretdir/\n"),
				"secret.md":      file("ignored file"),
				"secretdir/s.md": file("ignored folder"),
				"a.md":           {Mode: fs.ModeSymlink, Data: []byte("secret.md")},
				"b.md":           {Mode: fs.ModeSymlink, Data: []byte("secretdir/s.md")},
			}
		}

		DescribeTable("reads the target at the link's path, as a harness loads it there",
			func(name, want string) {
				got := readThrough(ignoredTargets(), doctor.Limits{}, name)

				Expect(got.err).NotTo(HaveOccurred())
				Expect(string(got.content)).To(Equal(want))
			},
			Entry("a link to an ignored file", "a.md", "ignored file"),
			Entry("a link into an ignored folder", "b.md", "ignored folder"),
		)

		DescribeTable("refuses the target at its own path, which the walk did not admit",
			func(name string) {
				got := readThrough(ignoredTargets(), doctor.Limits{}, name)

				Expect(got.content).To(BeNil())
				Expect(got.err).To(MatchError(fs.ErrNotExist))
			},
			Entry("the ignored file", "secret.md"),
			Entry("the file in the ignored folder", "secretdir/s.md"),
		)

		It("fails the read with fs.ErrNotExist in a clone, which holds the link but not the ignored target", func() {
			clone := ignoredTargets()
			delete(clone, "secret.md")

			got := readThrough(clone, doctor.Limits{}, "a.md")

			Expect(got.content).To(BeNil())
			Expect(got.err).To(MatchError(fs.ErrNotExist))
		})
	})

	When("the file is larger than max_file_bytes", func() {
		It("returns no content and an error, as the run reads no file past the limit", func() {
			got := readThrough(readerTree(), doctor.Limits{MaxFileBytes: 4}, "docs/a.md")

			Expect(got.content).To(BeNil())
			Expect(got.err).To(HaveOccurred())
		})

		It("reads a file exactly at the limit", func() {
			got := readThrough(readerTree(), doctor.Limits{MaxFileBytes: 5}, "docs/a.md")

			Expect(got.err).NotTo(HaveOccurred())
			Expect(string(got.content)).To(Equal("hello"))
		})
	})

	When("the FS fails the read with an error that carries host data", func() {
		It("returns an error of the same kind whose text holds none of it, so a finding that quotes it holds none either", func() {
			var got readResult
			quoting := fakeRule{id: "acme/quoting", check: func(_ context.Context, in doctor.RuleInput) ([]doctor.Finding, error) {
				got.content, got.err = in.Reader.ReadFile("docs/a.md")
				finding := customFinding("docs/a.md")
				finding.Problem = got.err.Error()
				return []doctor.Finding{finding}, nil
			}}

			report := runOnce(doctor.Input{FS: canaryFS{base: readerTree(), failing: map[string]bool{"open:docs/a.md": true}}, Rules: []doctor.Rule{quoting}})

			Expect(got.err).To(MatchError(fs.ErrPermission))
			Expect(got.err.Error()).NotTo(ContainSubstring(canary))
			Expect(containsCanary(report)).To(BeFalse())
		})
	})

	When("the rule keeps the reader and reads after its Check has returned", func() {
		It("returns no content and an error that is fs.ErrClosed", func() {
			var kept doctor.FileReader
			keeper := fakeRule{id: "acme/keeper", check: func(_ context.Context, in doctor.RuleInput) ([]doctor.Finding, error) {
				kept = in.Reader
				return nil, nil
			}}
			runOnce(doctor.Input{FS: readerTree(), Rules: []doctor.Rule{keeper}})

			content, err := kept.ReadFile("docs/a.md")

			Expect(content).To(BeNil())
			Expect(err).To(MatchError(fs.ErrClosed))
		})
	})

	When("a read is still in flight when the rule's Check returns (review round 3, L1)", func() {
		It("gives the read fs.ErrClosed once the FS answers, not the file's content", func() {
			got, _ := readLeftInFlight(gateFS{MapFS: readerTree(), name: "docs/a.md", release: make(chan struct{}), entered: make(chan struct{})}, func(context.CancelFunc) {})

			Expect(got.content).To(BeNil())
			Expect(got.err).To(MatchError(fs.ErrClosed))
		})

		It("gives the read fs.ErrClosed even when the caller's context has ended too, as a closed file does (consensus panel round 17, Q8)", func() {
			got, _ := readLeftInFlight(gateFS{MapFS: readerTree(), name: "docs/a.md", release: make(chan struct{}), entered: make(chan struct{})}, func(cancel context.CancelFunc) { cancel() })

			Expect(got.content).To(BeNil())
			Expect(got.err).To(MatchError(fs.ErrClosed))
			Expect(got.err).NotTo(MatchError(context.Canceled))
		})

		It("gives an error that wraps ErrInvalidInput when the FS panics in it, and leaves the report Run already returned complete", func() {
			gate := gateFS{MapFS: readerTree(), name: "docs/a.md", release: make(chan struct{}), entered: make(chan struct{}), panics: true}
			got, report := readLeftInFlight(gate, func(context.CancelFunc) {})

			Expect(got.err).To(MatchError(doctor.ErrInvalidInput))
			Expect(report.Complete).To(BeTrue())
		})
	})

	When("the rule keeps the reader, and reads after its Check has returned and the caller's context has ended", func() {
		It("returns fs.ErrClosed, not the context's error (consensus panel round 17, Q8)", func() {
			ctx, cancel := context.WithCancel(context.Background())
			DeferCleanup(cancel)
			var kept doctor.FileReader
			keeper := fakeRule{id: "acme/keeper", check: func(_ context.Context, in doctor.RuleInput) ([]doctor.Finding, error) {
				kept = in.Reader
				return nil, nil
			}}
			_, err := doctor.Run(ctx, doctor.Input{FS: readerTree(), Rules: []doctor.Rule{keeper}})
			Expect(err).NotTo(HaveOccurred())
			cancel()

			_, readErr := kept.ReadFile("docs/a.md")

			Expect(readErr).To(MatchError(fs.ErrClosed))
		})
	})

	When("the caller's context ends while a rule reads", func() {
		It("returns the context's error to the rule, and the run returns its partial report with a cancelled notice", func() {
			ctx, cancel := context.WithCancel(context.Background())
			DeferCleanup(cancel)
			var got readResult
			cancelling := fakeRule{id: "acme/cancelling", check: func(_ context.Context, in doctor.RuleInput) ([]doctor.Finding, error) {
				cancel()
				got.content, got.err = in.Reader.ReadFile("docs/a.md")
				return nil, got.err
			}}

			report, err := doctor.Run(ctx, doctor.Input{FS: readerTree(), Rules: []doctor.Rule{cancelling}})

			Expect(got.err).To(MatchError(context.Canceled))
			Expect(err).To(MatchError(context.Canceled))
			Expect(report.Notices).To(Equal([]doctor.Notice{{
				Code: doctor.NoticeCancelled, Path: ".", Incomplete: true, Detail: doctor.NoticeDetail{Reason: doctor.ReasonCanceled},
			}}))
		})
	})

	When("the FS panics while a rule reads", func() {
		It("ends the run with an invalid-input error and no report, as a panic during the walk does", func() {
			reading := fakeRule{id: "acme/reading", check: func(_ context.Context, in doctor.RuleInput) ([]doctor.Finding, error) {
				_, err := in.Reader.ReadFile("docs/a.md")
				return nil, err
			}}

			report, err := doctor.Run(context.Background(), doctor.Input{FS: openPanicFS{MapFS: readerTree(), name: "docs/a.md"}, Rules: []doctor.Rule{reading}})

			Expect(err).To(MatchError(doctor.ErrInvalidInput))
			Expect(err.Error()).To(Equal("doctor: invalid input: FS panicked"))
			Expect(report).To(Equal(doctor.Report{}))
		})
	})

	When("a rule reads a file larger than the read's first buffer", func() {
		It("returns it whole", func() {
			big := strings.Repeat("x", 300<<10)
			got := readThrough(fstest.MapFS{"big.txt": file(big)}, doctor.Limits{}, "big.txt")

			Expect(got.err).NotTo(HaveOccurred())
			Expect(string(got.content)).To(Equal(big))
		})
	})
})

// openPanicFS panics when the file name is opened.
type openPanicFS struct {
	fstest.MapFS
	name string
}

func (p openPanicFS) Open(name string) (fs.File, error) {
	if name == p.name {
		panic("open " + canary)
	}
	return p.MapFS.Open(name)
}

// gateFS holds an open of name until release is closed, after closing entered, and then panics if panics is set.
type gateFS struct {
	fstest.MapFS
	name    string
	release chan struct{}
	entered chan struct{}
	panics  bool
}

func (g gateFS) Open(name string) (fs.File, error) {
	if name == g.name {
		close(g.entered)
		<-g.release
		if g.panics {
			panic("open " + canary)
		}
	}
	return g.MapFS.Open(name)
}

// readLeftInFlight runs a rule that starts a read of the gate's file and returns while the FS holds it, then calls
// after with the run's cancel func, lets the FS answer, and returns what the read got and the run's report.
func readLeftInFlight(gate gateFS, after func(context.CancelFunc)) (readResult, doctor.Report) {
	ctx, cancel := context.WithCancel(context.Background())
	DeferCleanup(cancel)
	done := make(chan readResult, 1)
	leaving := fakeRule{id: "acme/leaving", check: func(_ context.Context, in doctor.RuleInput) ([]doctor.Finding, error) {
		go func() {
			var got readResult
			got.content, got.err = in.Reader.ReadFile(gate.name)
			done <- got
		}()
		<-gate.entered
		return nil, nil
	}}
	report, err := doctor.Run(ctx, doctor.Input{FS: gate, Rules: []doctor.Rule{leaving}})
	Expect(err).NotTo(HaveOccurred())
	after(cancel)
	close(gate.release)
	return <-done, report
}
