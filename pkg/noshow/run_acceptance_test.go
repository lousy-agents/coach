package noshow_test

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"strings"
	"testing/fstest"
	"time"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const emptyTreeReportJSON = `{
	"spec_version": "0.19.0",
	"tool": {"name": "noshow", "version": "0.1.0"},
	"complete": true,
	"incomplete_causes": [],
	"scope": {"mode": "full", "paths": [], "rules_skipped": [], "full_scan_advised": false},
	"findings": [],
	"notices": [],
	"facts": {"agent_files": [], "file_count": 0, "apply_to": [], "rule_paths": [], "edges": []},
	"inputs": {
		"ignore_sources": ["gitignore_files"],
		"limits": {"max_depth": 10, "max_entries": 200000, "max_link_copies": 5000, "max_file_bytes": 1048576, "max_edges": 1000, "max_ignore_bytes": 4194304, "max_ignore_steps": 200000000, "max_apply_to_bytes": 1048576, "max_rule_paths_bytes": 1048576, "max_related_locations": 16, "max_findings_per_rule": 1000, "max_references": 20000},
		"link_facts": true,
		"overlay": false,
		"harness_assumptions": []
	}
}`

const cancelledEmptyTreeReportJSON = `{
	"spec_version": "0.19.0",
	"tool": {"name": "noshow", "version": "0.1.0"},
	"complete": false,
	"incomplete_causes": [{"code": "cancelled", "count": 1}],
	"scope": {"mode": "full", "paths": [], "rules_skipped": [], "full_scan_advised": false},
	"findings": [],
	"notices": [{"code": "cancelled", "path": ".", "incomplete": true, "detail": {"reason": "canceled"}}],
	"facts": {"agent_files": [], "file_count": 0, "apply_to": [], "rule_paths": [], "edges": []},
	"inputs": {
		"ignore_sources": ["gitignore_files"],
		"limits": {"max_depth": 10, "max_entries": 200000, "max_link_copies": 5000, "max_file_bytes": 1048576, "max_edges": 1000, "max_ignore_bytes": 4194304, "max_ignore_steps": 200000000, "max_apply_to_bytes": 1048576, "max_rule_paths_bytes": 1048576, "max_related_locations": 16, "max_findings_per_rule": 1000, "max_references": 20000},
		"link_facts": true,
		"overlay": false,
		"harness_assumptions": []
	}
}`

const nonEmptyTree = "GEMINI.md"

// linklessFS hides every interface but fs.FS, so the library cannot read symbolic links through it.
type linklessFS struct{ fsys fs.FS }

func (l linklessFS) Open(name string) (fs.File, error) { return l.fsys.Open(name) }

// failingFS fails every Open with err, as a tree whose root cannot be listed does.
type failingFS struct{ err error }

func (f failingFS) Open(name string) (fs.File, error) {
	return nil, &fs.PathError{Op: "open", Path: name, Err: f.err}
}

// cancellingFS cancels the run's context when the run opens anything, as a cancel landing mid-listing does.
type cancellingFS struct {
	fsys   fs.FS
	cancel context.CancelFunc
}

func (c cancellingFS) Open(name string) (fs.File, error) {
	c.cancel()
	return c.fsys.Open(name)
}

func runCancelledMidListing(tree fstest.MapFS) (noshow.Report, error) {
	ctx, cancel := context.WithCancel(context.Background())
	DeferCleanup(cancel)
	return noshow.Run(ctx, noshow.Input{FS: cancellingFS{fsys: tree, cancel: cancel}})
}

// pointerFS dereferences its receiver in Open, as most FS types do, so a nil *pointerFS panics when read.
type pointerFS struct{ fsys fs.FS }

func (p *pointerFS) Open(name string) (fs.File, error) { return p.fsys.Open(name) }

// allButLinksFS implements every optional io/fs interface except fs.ReadLinkFS.
type allButLinksFS struct{ fsys fstest.MapFS }

func (a allButLinksFS) Open(name string) (fs.File, error)          { return a.fsys.Open(name) }
func (a allButLinksFS) Stat(name string) (fs.FileInfo, error)      { return a.fsys.Stat(name) }
func (a allButLinksFS) ReadDir(name string) ([]fs.DirEntry, error) { return a.fsys.ReadDir(name) }
func (a allButLinksFS) ReadFile(name string) ([]byte, error)       { return a.fsys.ReadFile(name) }

// onlyLinksFS implements fs.ReadLinkFS and no other optional interface.
type onlyLinksFS struct{ fsys fstest.MapFS }

func (o onlyLinksFS) Open(name string) (fs.File, error)      { return o.fsys.Open(name) }
func (o onlyLinksFS) ReadLink(name string) (string, error)   { return o.fsys.ReadLink(name) }
func (o onlyLinksFS) Lstat(name string) (fs.FileInfo, error) { return o.fsys.Lstat(name) }

type namedRule string

func (r namedRule) ID() string { return string(r) }

func (r namedRule) Check(context.Context, noshow.RuleInput) ([]noshow.Finding, error) {
	return nil, nil
}

func reportJSON(report noshow.Report) []byte {
	body, err := json.Marshal(report)
	Expect(err).NotTo(HaveOccurred())
	return body
}

func cancelledContext() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

func pastDeadlineContext() context.Context {
	ctx, cancel := context.WithDeadline(context.Background(), time.Unix(0, 0))
	DeferCleanup(cancel)
	return ctx
}

var errOddContext = errors.New("an error a context should not return")

// oddContext breaks the Context contract by ending with an error other than Canceled or DeadlineExceeded.
type oddContext struct{ context.Context }

func (oddContext) Err() error { return errOddContext }

func endedWithOtherError() context.Context { return oddContext{context.Background()} }

func cancelledWithCause() context.Context {
	ctx, cancel := context.WithCancelCause(context.Background())
	cancel(errors.New("caller text that must not reach the report"))
	return ctx
}

func runOnce(in noshow.Input) noshow.Report {
	report, err := noshow.Run(context.Background(), in)
	Expect(err).NotTo(HaveOccurred())
	return report
}

// withAssumptions puts the assumptions that the spec data lists in the place a report's JSON has for them.
func withAssumptions(report string) string {
	body, err := os.ReadFile("spec/assumptions.json")
	Expect(err).NotTo(HaveOccurred())
	var file struct{ Assumptions json.RawMessage }
	Expect(json.Unmarshal(body, &file)).To(Succeed())
	return strings.Replace(report, `"harness_assumptions": []`, `"harness_assumptions": `+string(file.Assumptions), 1)
}

func expectInvalidInput(in noshow.Input) {
	report, err := noshow.Run(context.Background(), in)

	Expect(err).To(MatchError(noshow.ErrInvalidInput))
	Expect(report).To(Equal(noshow.Report{}))
}

var _ = Describe("noshow.Run", func() {
	When("a caller passes an empty tree", func() {
		It("returns a complete report with no findings and no notices, with snake_case JSON fields (AC-1.1, D-4)", func() {
			report := runOnce(noshow.Input{FS: fstest.MapFS{}})

			Expect(reportJSON(report)).To(MatchJSON(withAssumptions(emptyTreeReportJSON)))
		})
	})

	When("a caller passes a tree with one agent file in which nothing is wrong", func() {
		It("returns a complete report that names the file, so an empty list of findings says that it was read (DR-8)", func() {
			report := runOnce(noshow.Input{FS: fstest.MapFS{"GEMINI.md": {Data: []byte("@missing.md\n")}}})

			Expect(report.Facts.AgentFiles).To(Equal([]string{"GEMINI.md"}))
			Expect(report.Notices).To(BeEmpty())
			Expect(report.Complete).To(BeTrue())
		})
	})

	When("the tree's root cannot be listed", func() {
		DescribeTable("marks the report incomplete with an unreadable-directory notice and a fixed reason, never the error text (AC-3.1, DR-3)",
			func(cause error, wantReason noshow.NoticeReason) {
				report := runOnce(noshow.Input{FS: failingFS{err: cause}})

				Expect(report.Complete).To(BeFalse())
				Expect(report.Notices).To(Equal([]noshow.Notice{{
					Code:       noshow.NoticeUnreadableDirectory,
					Path:       ".",
					Incomplete: true,
					Detail:     noshow.NoticeDetail{Reason: wantReason},
				}}))
			},
			Entry("permission denied", fs.ErrPermission, noshow.ReasonPermission),
			Entry("missing", fs.ErrNotExist, noshow.ReasonNotExist),
			Entry("a closed file system", fs.ErrClosed, noshow.ReasonClosed),
			Entry("any other error", errors.New("disk on fire"), noshow.ReasonOther),
		)
	})

	When("the process environment and working directory differ between two runs", Serial, func() {
		It("returns byte-identical reports, because the report is computed only from Input (AC-1.1)", func() {
			input := noshow.Input{FS: fstest.MapFS{}}
			first := runOnce(input)
			setProcessContext(GinkgoT().TempDir())

			second := runOnce(input)

			Expect(reportJSON(second)).To(Equal(reportJSON(first)))
		})
	})

	When("the FS cannot read symbolic links", func() {
		It("states in the report's inputs that link facts were not available", func() {
			report := runOnce(noshow.Input{FS: linklessFS{fsys: fstest.MapFS{}}})

			Expect(report.Inputs.LinkFacts).To(BeFalse())
		})
	})

	When("a caller sets some limits", func() {
		It("reports the limits the run applied: the caller's values, and the defaults for the rest (DR-3)", func() {
			report := runOnce(noshow.Input{FS: fstest.MapFS{}, Limits: noshow.Limits{MaxDepth: 3, MaxEdges: 9}})

			Expect(report.Inputs.Limits).To(Equal(noshow.Limits{MaxDepth: 3, MaxEntries: 200000, MaxLinkCopies: 5000, MaxFileBytes: 1048576, MaxEdges: 9, MaxIgnoreBytes: 4194304, MaxIgnoreSteps: 200000000, MaxApplyToBytes: 1048576, MaxRulePathsBytes: 1048576, MaxRelatedLocations: 16, MaxFindingsPerRule: 1000, MaxReferences: 20000}))
		})

		It("keeps every limit the caller set", func() {
			limits := noshow.Limits{MaxDepth: 1, MaxEntries: 2, MaxLinkCopies: 5, MaxFileBytes: 3, MaxEdges: 4, MaxIgnoreBytes: 6, MaxIgnoreSteps: 12, MaxApplyToBytes: 7, MaxRulePathsBytes: 11, MaxRelatedLocations: 8, MaxFindingsPerRule: 9, MaxReferences: 10}

			report := runOnce(noshow.Input{FS: fstest.MapFS{}, Limits: limits})

			Expect(report.Inputs.Limits).To(Equal(limits))
		})
	})

	When("Input.FS is nil", func() {
		It("returns an invalid-input error and no report (AC-1.4)", func() {
			expectInvalidInput(noshow.Input{})
		})
	})

	When("Input.FS holds a nil pointer, or an FS that calls its own root invalid", func() {
		DescribeTable("returns an invalid-input error and no report, instead of panicking or blaming the tree (AC-1.4)",
			expectInvalidInput,
			Entry("a nil pointer whose Open dereferences it", noshow.Input{FS: (*pointerFS)(nil)}),
			Entry("an FS that answers fs.ErrInvalid for the root", noshow.Input{FS: failingFS{err: fs.ErrInvalid}}),
		)
	})

	When("an FS implements some interfaces of io/fs but not fs.ReadLinkFS", func() {
		It("states that link facts were not available", func() {
			report := runOnce(noshow.Input{FS: allButLinksFS{fstest.MapFS{}}})

			Expect(report.Inputs.LinkFacts).To(BeFalse())
		})
	})

	When("an FS implements fs.ReadLinkFS and nothing else beyond fs.FS", func() {
		It("states that link facts were available", func() {
			report := runOnce(noshow.Input{FS: onlyLinksFS{fstest.MapFS{}}})

			Expect(report.Inputs.LinkFacts).To(BeTrue())
		})
	})

	When("the caller passes empty ignore content, as an empty .git/info/exclude file has", func() {
		It("runs, applies nothing from it, and names it as given, because nil alone means not given (consensus panel round 8, Q19 point 4)", func() {
			report := runOnce(noshow.Input{FS: fstest.MapFS{}, Ignore: noshow.IgnoreInput{InfoExclude: []byte{}, GlobalExcludes: []byte{}}})

			Expect(report.Complete).To(BeTrue())
			Expect(report.Inputs.IgnoreSources).To(Equal([]string{"gitignore_files", "info_exclude", "global_excludes"}))
		})
	})

	When("a limit is negative", func() {
		DescribeTable("returns an invalid-input error and no report", expectInvalidInput,
			Entry("max_depth", noshow.Input{FS: fstest.MapFS{}, Limits: noshow.Limits{MaxDepth: -1}}),
			Entry("max_entries", noshow.Input{FS: fstest.MapFS{}, Limits: noshow.Limits{MaxEntries: -1}}),
			Entry("max_file_bytes", noshow.Input{FS: fstest.MapFS{}, Limits: noshow.Limits{MaxFileBytes: -1}}),
			Entry("max_edges", noshow.Input{FS: fstest.MapFS{}, Limits: noshow.Limits{MaxEdges: -1}}),
			Entry("max_ignore_bytes", noshow.Input{FS: fstest.MapFS{}, Limits: noshow.Limits{MaxIgnoreBytes: -1}}),
			Entry("max_ignore_steps", noshow.Input{FS: fstest.MapFS{}, Limits: noshow.Limits{MaxIgnoreSteps: -1}}),
		)
	})

	When("the caller's context was cancelled before an empty tree was run", func() {
		It("returns the whole report built so far, with the cancelled notice, as JSON (AC-1.5, D-4)", func() {
			report, err := noshow.Run(cancelledContext(), noshow.Input{FS: fstest.MapFS{}})

			Expect(err).To(MatchError(context.Canceled))
			Expect(reportJSON(report)).To(MatchJSON(withAssumptions(cancelledEmptyTreeReportJSON)))
		})
	})

	When("the caller's context ends before the run finishes", func() {
		DescribeTable("returns the partial report, marked incomplete with a cancelled notice and a fixed reason, and ctx.Err() (AC-1.5, DR-13)",
			func(endedContext func() context.Context, wantErr error, wantReason noshow.NoticeReason) {
				ctx := endedContext()

				report, err := noshow.Run(ctx, noshow.Input{FS: fstest.MapFS{nonEmptyTree: {}}})

				Expect(err).To(MatchError(wantErr))
				Expect(report.SpecVersion).To(Equal("0.19.0"))
				Expect(report.Complete).To(BeFalse())
				Expect(report.Notices).To(Equal([]noshow.Notice{{
					Code:       noshow.NoticeCancelled,
					Path:       ".",
					Incomplete: true,
					Detail:     noshow.NoticeDetail{Reason: wantReason},
				}}))
				Expect(report.IncompleteCauses).To(Equal([]noshow.IncompleteCause{{Code: noshow.NoticeCancelled, Count: 1}}))
			},
			Entry("cancelled", cancelledContext, context.Canceled, noshow.ReasonCanceled),
			Entry("past its deadline", pastDeadlineContext, context.DeadlineExceeded, noshow.ReasonDeadlineExceeded),
			Entry("cancelled with the caller's own cause", cancelledWithCause, context.Canceled, noshow.ReasonCanceled),
			Entry("ended with an error that is neither canceled nor past its deadline", endedWithOtherError, errOddContext, noshow.ReasonOther),
		)
	})

	When("the caller's context ends while the run lists the tree", func() {
		DescribeTable("returns the report with a cancelled notice and ctx.Err(), whatever the listing found (AC-1.5, DR-13)",
			func(tree fstest.MapFS, foundFirst []noshow.Notice) {
				report, err := runCancelledMidListing(tree)

				Expect(err).To(MatchError(context.Canceled))
				Expect(report.Complete).To(BeFalse())
				Expect(report.Notices).To(Equal(append(foundFirst, noshow.Notice{
					Code:       noshow.NoticeCancelled,
					Path:       ".",
					Incomplete: true,
					Detail:     noshow.NoticeDetail{Reason: noshow.ReasonCanceled},
				})))
			},
			Entry("an empty tree, which found nothing before the cancel", fstest.MapFS{}, []noshow.Notice{}),
			Entry("a tree with an agent file, which the run never reaches checking", fstest.MapFS{nonEmptyTree: {}}, []noshow.Notice{}),
		)
	})

	When("a run succeeds, fails on bad input or is cancelled", Serial, func() {
		It("writes nothing through os.Stdout or os.Stderr; the import guard covers print, println and log (AC-1.6)", func() {
			written := captureStandardStreams(func() {
				_, _ = noshow.Run(context.Background(), noshow.Input{FS: fstest.MapFS{nonEmptyTree: {}}})
				_, _ = noshow.Run(context.Background(), noshow.Input{})
				_, _ = noshow.Run(cancelledContext(), noshow.Input{FS: fstest.MapFS{}})
			})

			Expect(written).To(BeEmpty())
		})
	})
})
