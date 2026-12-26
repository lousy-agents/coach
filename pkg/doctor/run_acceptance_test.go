package doctor_test

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"testing/fstest"
	"time"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const emptyTreeReportJSON = `{
	"spec_version": "0.11.0",
	"tool": {"name": "doctor", "version": "0.1.0"},
	"complete": true,
	"incomplete_causes": [],
	"scope": {"mode": "full", "paths": [], "rules_skipped": []},
	"findings": [],
	"notices": [],
	"facts": {"agent_files": [], "file_count": 0, "apply_to": [], "rule_paths": [], "edges": []},
	"inputs": {
		"ignore_sources": ["gitignore_files"],
		"limits": {"max_depth": 10, "max_entries": 200000, "max_link_copies": 5000, "max_file_bytes": 1048576, "max_edges": 256, "max_ignore_bytes": 4194304, "max_apply_to_bytes": 1048576, "max_rule_paths_bytes": 1048576, "max_related_locations": 16, "max_findings_per_rule": 1000, "max_references": 100000},
		"link_facts": true,
		"overlay": false
	}
}`

const nonEmptyTreeReportJSON = `{
	"spec_version": "0.11.0",
	"tool": {"name": "doctor", "version": "0.1.0"},
	"complete": false,
	"incomplete_causes": [{"code": "check-failed", "count": 1}],
	"scope": {"mode": "full", "paths": [], "rules_skipped": []},
	"findings": [],
	"notices": [{"code": "check-failed", "path": "GEMINI.md", "incomplete": true, "detail": {"reason": "checks_not_implemented"}}],
	"facts": {"agent_files": ["GEMINI.md"], "file_count": 1, "apply_to": [], "rule_paths": [], "edges": []},
	"inputs": {
		"ignore_sources": ["gitignore_files"],
		"limits": {"max_depth": 10, "max_entries": 200000, "max_link_copies": 5000, "max_file_bytes": 1048576, "max_edges": 256, "max_ignore_bytes": 4194304, "max_apply_to_bytes": 1048576, "max_rule_paths_bytes": 1048576, "max_related_locations": 16, "max_findings_per_rule": 1000, "max_references": 100000},
		"link_facts": true,
		"overlay": false
	}
}`

const cancelledEmptyTreeReportJSON = `{
	"spec_version": "0.11.0",
	"tool": {"name": "doctor", "version": "0.1.0"},
	"complete": false,
	"incomplete_causes": [{"code": "cancelled", "count": 1}],
	"scope": {"mode": "full", "paths": [], "rules_skipped": []},
	"findings": [],
	"notices": [{"code": "cancelled", "path": ".", "incomplete": true, "detail": {"reason": "canceled"}}],
	"facts": {"agent_files": [], "file_count": 0, "apply_to": [], "rule_paths": [], "edges": []},
	"inputs": {
		"ignore_sources": ["gitignore_files"],
		"limits": {"max_depth": 10, "max_entries": 200000, "max_link_copies": 5000, "max_file_bytes": 1048576, "max_edges": 256, "max_ignore_bytes": 4194304, "max_apply_to_bytes": 1048576, "max_rule_paths_bytes": 1048576, "max_related_locations": 16, "max_findings_per_rule": 1000, "max_references": 100000},
		"link_facts": true,
		"overlay": false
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

func runCancelledMidListing(tree fstest.MapFS) (doctor.Report, error) {
	ctx, cancel := context.WithCancel(context.Background())
	DeferCleanup(cancel)
	return doctor.Run(ctx, doctor.Input{FS: cancellingFS{fsys: tree, cancel: cancel}})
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

func (r namedRule) Check(context.Context, doctor.RuleInput) ([]doctor.Finding, error) {
	return nil, nil
}

func reportJSON(report doctor.Report) []byte {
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

func runOnce(in doctor.Input) doctor.Report {
	report, err := doctor.Run(context.Background(), in)
	Expect(err).NotTo(HaveOccurred())
	return report
}

func expectInvalidInput(in doctor.Input) {
	report, err := doctor.Run(context.Background(), in)

	Expect(err).To(MatchError(doctor.ErrInvalidInput))
	Expect(report).To(Equal(doctor.Report{}))
}

var _ = Describe("doctor.Run", func() {
	When("a caller passes an empty tree", func() {
		It("returns a complete report with no findings and no notices, with snake_case JSON fields (AC-1.1, D-4)", func() {
			report := runOnce(doctor.Input{FS: fstest.MapFS{}})

			Expect(reportJSON(report)).To(MatchJSON(emptyTreeReportJSON))
		})
	})

	When("a caller passes a tree holding an agent file, which this version cannot check yet", func() {
		It("marks the report incomplete with a check-failed notice at that file, so it never reads as all clear (DR-8)", func() {
			report := runOnce(doctor.Input{FS: fstest.MapFS{nonEmptyTree: {Data: []byte("@missing.md\n")}}})

			Expect(reportJSON(report)).To(MatchJSON(nonEmptyTreeReportJSON))
			Expect(report.Complete).To(BeFalse())
			Expect(report.Notices).To(Equal([]doctor.Notice{{
				Code:       doctor.NoticeCheckFailed,
				Path:       nonEmptyTree,
				Incomplete: true,
				Detail:     doctor.NoticeDetail{Reason: doctor.ReasonChecksNotImplemented},
			}}))
			Expect(report.IncompleteCauses).To(Equal([]doctor.IncompleteCause{{Code: doctor.NoticeCheckFailed, Count: 1}}))
		})
	})

	When("the tree's root cannot be listed", func() {
		DescribeTable("marks the report incomplete with an unreadable-directory notice and a fixed reason, never the error text (AC-3.1, DR-3)",
			func(cause error, wantReason doctor.NoticeReason) {
				report := runOnce(doctor.Input{FS: failingFS{err: cause}})

				Expect(report.Complete).To(BeFalse())
				Expect(report.Notices).To(Equal([]doctor.Notice{{
					Code:       doctor.NoticeUnreadableDirectory,
					Path:       ".",
					Incomplete: true,
					Detail:     doctor.NoticeDetail{Reason: wantReason},
				}}))
			},
			Entry("permission denied", fs.ErrPermission, doctor.ReasonPermission),
			Entry("missing", fs.ErrNotExist, doctor.ReasonNotExist),
			Entry("a closed file system", fs.ErrClosed, doctor.ReasonClosed),
			Entry("any other error", errors.New("disk on fire"), doctor.ReasonOther),
		)
	})

	When("the process environment and working directory differ between two runs", Serial, func() {
		It("returns byte-identical reports, because the report is computed only from Input (AC-1.1)", func() {
			input := doctor.Input{FS: fstest.MapFS{}}
			first := runOnce(input)
			setProcessContext(GinkgoT().TempDir())

			second := runOnce(input)

			Expect(reportJSON(second)).To(Equal(reportJSON(first)))
		})
	})

	When("the FS cannot read symbolic links", func() {
		It("states in the report's inputs that link facts were not available", func() {
			report := runOnce(doctor.Input{FS: linklessFS{fsys: fstest.MapFS{}}})

			Expect(report.Inputs.LinkFacts).To(BeFalse())
		})
	})

	When("a caller sets some limits", func() {
		It("reports the limits the run applied: the caller's values, and the defaults for the rest (DR-3)", func() {
			report := runOnce(doctor.Input{FS: fstest.MapFS{}, Limits: doctor.Limits{MaxDepth: 3, MaxEdges: 9}})

			Expect(report.Inputs.Limits).To(Equal(doctor.Limits{MaxDepth: 3, MaxEntries: 200000, MaxLinkCopies: 5000, MaxFileBytes: 1048576, MaxEdges: 9, MaxIgnoreBytes: 4194304, MaxApplyToBytes: 1048576, MaxRulePathsBytes: 1048576, MaxRelatedLocations: 16, MaxFindingsPerRule: 1000, MaxReferences: 100000}))
		})

		It("keeps every limit the caller set", func() {
			limits := doctor.Limits{MaxDepth: 1, MaxEntries: 2, MaxLinkCopies: 5, MaxFileBytes: 3, MaxEdges: 4, MaxIgnoreBytes: 6, MaxApplyToBytes: 7, MaxRulePathsBytes: 11, MaxRelatedLocations: 8, MaxFindingsPerRule: 9, MaxReferences: 10}

			report := runOnce(doctor.Input{FS: fstest.MapFS{}, Limits: limits})

			Expect(report.Inputs.Limits).To(Equal(limits))
		})
	})

	When("Input.FS is nil", func() {
		It("returns an invalid-input error and no report (AC-1.4)", func() {
			expectInvalidInput(doctor.Input{})
		})
	})

	When("Input.FS holds a nil pointer, or an FS that calls its own root invalid", func() {
		DescribeTable("returns an invalid-input error and no report, instead of panicking or blaming the tree (AC-1.4)",
			expectInvalidInput,
			Entry("a nil pointer whose Open dereferences it", doctor.Input{FS: (*pointerFS)(nil)}),
			Entry("an FS that answers fs.ErrInvalid for the root", doctor.Input{FS: failingFS{err: fs.ErrInvalid}}),
		)
	})

	When("an FS implements some interfaces of io/fs but not fs.ReadLinkFS", func() {
		It("states that link facts were not available", func() {
			report := runOnce(doctor.Input{FS: allButLinksFS{fstest.MapFS{}}})

			Expect(report.Inputs.LinkFacts).To(BeFalse())
		})
	})

	When("an FS implements fs.ReadLinkFS and nothing else beyond fs.FS", func() {
		It("states that link facts were available", func() {
			report := runOnce(doctor.Input{FS: onlyLinksFS{fstest.MapFS{}}})

			Expect(report.Inputs.LinkFacts).To(BeTrue())
		})
	})

	When("the caller passes empty ignore content, as an empty .git/info/exclude file has", func() {
		It("runs, applies nothing from it, and names it as given, because nil alone means not given (consensus panel round 8, Q19 point 4)", func() {
			report := runOnce(doctor.Input{FS: fstest.MapFS{}, Ignore: doctor.IgnoreInput{InfoExclude: []byte{}, GlobalExcludes: []byte{}}})

			Expect(report.Complete).To(BeTrue())
			Expect(report.Inputs.IgnoreSources).To(Equal([]string{"gitignore_files", "info_exclude", "global_excludes"}))
		})
	})

	When("a limit is negative", func() {
		DescribeTable("returns an invalid-input error and no report", expectInvalidInput,
			Entry("max_depth", doctor.Input{FS: fstest.MapFS{}, Limits: doctor.Limits{MaxDepth: -1}}),
			Entry("max_entries", doctor.Input{FS: fstest.MapFS{}, Limits: doctor.Limits{MaxEntries: -1}}),
			Entry("max_file_bytes", doctor.Input{FS: fstest.MapFS{}, Limits: doctor.Limits{MaxFileBytes: -1}}),
			Entry("max_edges", doctor.Input{FS: fstest.MapFS{}, Limits: doctor.Limits{MaxEdges: -1}}),
			Entry("max_ignore_bytes", doctor.Input{FS: fstest.MapFS{}, Limits: doctor.Limits{MaxIgnoreBytes: -1}}),
		)
	})

	When("Input asks for something this version cannot honor", func() {
		DescribeTable("returns an invalid-input error and no report, rather than a report that omits what was asked",
			expectInvalidInput,
			Entry("scoped paths", doctor.Input{FS: fstest.MapFS{}, Paths: []string{"AGENTS.md"}}),
		)
	})

	When("the caller's context was cancelled before an empty tree was run", func() {
		It("returns the whole report built so far, with the cancelled notice, as JSON (AC-1.5, D-4)", func() {
			report, err := doctor.Run(cancelledContext(), doctor.Input{FS: fstest.MapFS{}})

			Expect(err).To(MatchError(context.Canceled))
			Expect(reportJSON(report)).To(MatchJSON(cancelledEmptyTreeReportJSON))
		})
	})

	When("the caller's context ends before the run finishes", func() {
		DescribeTable("returns the partial report, marked incomplete with a cancelled notice and a fixed reason, and ctx.Err() (AC-1.5, DR-13)",
			func(endedContext func() context.Context, wantErr error, wantReason doctor.NoticeReason) {
				ctx := endedContext()

				report, err := doctor.Run(ctx, doctor.Input{FS: fstest.MapFS{nonEmptyTree: {}}})

				Expect(err).To(MatchError(wantErr))
				Expect(report.SpecVersion).To(Equal("0.11.0"))
				Expect(report.Complete).To(BeFalse())
				Expect(report.Notices).To(Equal([]doctor.Notice{{
					Code:       doctor.NoticeCancelled,
					Path:       ".",
					Incomplete: true,
					Detail:     doctor.NoticeDetail{Reason: wantReason},
				}}))
				Expect(report.IncompleteCauses).To(Equal([]doctor.IncompleteCause{{Code: doctor.NoticeCancelled, Count: 1}}))
			},
			Entry("cancelled", cancelledContext, context.Canceled, doctor.ReasonCanceled),
			Entry("past its deadline", pastDeadlineContext, context.DeadlineExceeded, doctor.ReasonDeadlineExceeded),
			Entry("cancelled with the caller's own cause", cancelledWithCause, context.Canceled, doctor.ReasonCanceled),
			Entry("ended with an error that is neither canceled nor past its deadline", endedWithOtherError, errOddContext, doctor.ReasonOther),
		)
	})

	When("the caller's context ends while the run lists the tree", func() {
		DescribeTable("returns the report with a cancelled notice and ctx.Err(), whatever the listing found (AC-1.5, DR-13)",
			func(tree fstest.MapFS, foundFirst []doctor.Notice) {
				report, err := runCancelledMidListing(tree)

				Expect(err).To(MatchError(context.Canceled))
				Expect(report.Complete).To(BeFalse())
				Expect(report.Notices).To(Equal(append(foundFirst, doctor.Notice{
					Code:       doctor.NoticeCancelled,
					Path:       ".",
					Incomplete: true,
					Detail:     doctor.NoticeDetail{Reason: doctor.ReasonCanceled},
				})))
			},
			Entry("an empty tree, which found nothing before the cancel", fstest.MapFS{}, []doctor.Notice{}),
			Entry("a tree with an agent file, which the run never reaches checking", fstest.MapFS{nonEmptyTree: {}}, []doctor.Notice{}),
		)
	})

	When("a run succeeds, fails on bad input or is cancelled", Serial, func() {
		It("writes nothing through os.Stdout or os.Stderr; the import guard covers print, println and log (AC-1.6)", func() {
			written := captureStandardStreams(func() {
				_, _ = doctor.Run(context.Background(), doctor.Input{FS: fstest.MapFS{nonEmptyTree: {}}})
				_, _ = doctor.Run(context.Background(), doctor.Input{})
				_, _ = doctor.Run(cancelledContext(), doctor.Input{FS: fstest.MapFS{}})
			})

			Expect(written).To(BeEmpty())
		})
	})
})
