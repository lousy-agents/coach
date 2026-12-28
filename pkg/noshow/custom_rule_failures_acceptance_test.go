package noshow_test

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"testing/fstest"
	"time"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("A custom rule that fails (AC-7.4)", func() {
	When("a rule returns an error", func() {
		It("gives a check-failed notice naming the rule, marks the run incomplete, and keeps every other finding", func() {
			rules := []noshow.Rule{
				fakeRule{id: "acme/broken", findings: []noshow.Finding{customFinding("a.md")}, err: errors.New("broke at /home/" + canary)},
				fakeRule{id: "acme/ok", findings: []noshow.Finding{customFinding("b.md")}},
			}

			report := runOnce(noshow.Input{FS: claudeTree("@./missing.md\n", nil), Rules: rules})

			Expect(report.Notices).To(Equal([]noshow.Notice{customCheckFailed("acme/broken", noshow.ReasonRuleError, 0)}))
			Expect(report.Complete).To(BeFalse())
			Expect(report.IncompleteCauses).To(Equal([]noshow.IncompleteCause{{Code: noshow.NoticeCheckFailed, Count: 1}}))
			Expect(ruleIDsOf(report)).To(Equal([]string{malformedImport, "acme/ok"}))
			Expect(containsCanary(report)).To(BeFalse())
		})

		It("names the rule in the notice's JSON under rule_id, the key a finding uses (consensus panel round 16, Q2)", func() {
			report := runOnce(noshow.Input{FS: fstest.MapFS{}, Rules: []noshow.Rule{fakeRule{id: "acme/broken", err: errors.New("broke")}}})

			Expect(reportJSON(report)).To(ContainSubstring(`"detail":{"reason":"rule_error","rule_id":"acme/broken"}`))
		})
	})

	When("several rules fail", func() {
		It("gives their notices in the order of Input.Rules, after the agent files' and the import checks' notices", func() {
			rules := []noshow.Rule{
				fakeRule{id: "acme/z", err: errors.New("z")},
				fakeRule{id: "acme/a", err: errors.New("a")},
			}

			report := runOnce(noshow.Input{FS: fstest.MapFS{".claude/commands/x.md": file("@~/gone.md\n")}, Rules: rules})

			Expect(report.Notices).To(Equal([]noshow.Notice{
				outsideMention(".claude/commands/x.md", 1, 1),
				customCheckFailed("acme/z", noshow.ReasonRuleError, 0),
				customCheckFailed("acme/a", noshow.ReasonRuleError, 0),
			}))
			Expect(report.IncompleteCauses).To(Equal([]noshow.IncompleteCause{{Code: noshow.NoticeCheckFailed, Count: 2}, {Code: noshow.NoticeImportOutsideRoot, Count: 1}}))
		})
	})

	When("a rule returns a finding that breaks the finding contract", func() {
		DescribeTable("leaves that finding out, keeps the rule's valid findings, and gives one check-failed notice counting what it left out and naming the clause it broke (OQ-34, consensus panel round 15, Q2)",
			func(breakFinding func(*noshow.Finding), field string) {
				broken := customFinding("a.md")
				breakFinding(&broken)
				rule := fakeRule{id: "acme/check", findings: []noshow.Finding{customFinding("b.md"), broken, broken}}

				report := runOnce(noshow.Input{FS: fstest.MapFS{}, Rules: []noshow.Rule{rule}})

				want := customCheckFailed("acme/check", noshow.ReasonInvalidFinding, 2)
				want.Detail.Fields = []string{field}
				Expect(report.Notices).To(Equal([]noshow.Notice{want}))
				Expect(report.Findings).To(HaveLen(1))
				Expect(report.Findings[0].Path).To(Equal("b.md"))
				Expect(report.Complete).To(BeFalse())
			},
			Entry("another rule's id", func(f *noshow.Finding) { f.RuleID = "acme/other" }, "rule_id"),
			Entry("a built-in rule's id", func(f *noshow.Finding) { f.RuleID = "noshow/missing-claude-md" }, "rule_id"),
			Entry("rule_version 0", func(f *noshow.Finding) { f.RuleVersion = 0 }, "rule_version"),
			Entry("a negative rule_version", func(f *noshow.Finding) { f.RuleVersion = -1 }, "rule_version"),
			Entry("no severity", func(f *noshow.Finding) { f.Severity = "" }, "severity"),
			Entry("an unknown severity", func(f *noshow.Finding) { f.Severity = "urgent" }, "severity"),
			Entry("no confidence", func(f *noshow.Finding) { f.Confidence = "" }, "confidence"),
			Entry("an unknown confidence", func(f *noshow.Finding) { f.Confidence = "certain" }, "confidence"),
			Entry("no basis", func(f *noshow.Finding) { f.Basis = "" }, "basis"),
			Entry("an unknown basis", func(f *noshow.Finding) { f.Basis = "vibes" }, "basis"),
			Entry("no path", func(f *noshow.Finding) { f.Path = "" }, "path"),
			Entry("an absolute path", func(f *noshow.Finding) { f.Path = "/etc/passwd" }, "path"),
			Entry("a path above the root", func(f *noshow.Finding) { f.Path = "../a.md" }, "path"),
			Entry("a path with a doubled slash", func(f *noshow.Finding) { f.Path = "docs//a.md" }, "path"),
			Entry("a path that is not UTF-8", func(f *noshow.Finding) { f.Path = "a\xff.md" }, "path"),
			Entry("a path over 4,096 bytes (consensus panel round 15, Q5)", func(f *noshow.Finding) { f.Path = strings.Repeat("a", 4097) }, "path"),
			Entry("a related location with a path over 4,096 bytes", func(f *noshow.Finding) {
				f.RelatedLocations = []noshow.Location{{Path: strings.Repeat("b", 4097)}}
			}, "related_locations"),
			Entry("a range starting on line 0", func(f *noshow.Finding) { f.Range = &noshow.Range{StartLine: 0, EndLine: 1} }, "range"),
			Entry("a range that ends before it starts", func(f *noshow.Finding) { f.Range = &noshow.Range{StartLine: 3, EndLine: 2} }, "range"),
			Entry("a range with a start column and no end column", func(f *noshow.Finding) {
				f.Range = &noshow.Range{StartLine: 1, EndLine: 1, StartColumn: 2}
			}, "range"),
			Entry("a range with an end column and no start column", func(f *noshow.Finding) {
				f.Range = &noshow.Range{StartLine: 1, EndLine: 1, EndColumn: 2}
			}, "range"),
			Entry("a range with a negative column", func(f *noshow.Finding) {
				f.Range = &noshow.Range{StartLine: 1, EndLine: 1, StartColumn: -1, EndColumn: 2}
			}, "range"),
			Entry("a range over several lines whose end column alone is negative", func(f *noshow.Finding) {
				f.Range = &noshow.Range{StartLine: 1, EndLine: 2, StartColumn: 2, EndColumn: -1}
			}, "range"),
			Entry("a one-line range whose end column is before its start column", func(f *noshow.Finding) {
				f.Range = &noshow.Range{StartLine: 1, EndLine: 1, StartColumn: 5, EndColumn: 4}
			}, "range"),
			Entry("no problem", func(f *noshow.Finding) { f.Problem = "" }, "problem"),
			Entry("a problem of only white space (consensus panel round 16, Q6)", func(f *noshow.Finding) { f.Problem = " \t\n" }, "problem"),
			Entry("a remediation of only white space", func(f *noshow.Finding) { f.Remediation = "  " }, "remediation"),
			Entry("a problem whose text starts after 4,096 bytes of white space, which the cut would leave blank (consensus panel round 17, Q3)", func(f *noshow.Finding) {
				f.Problem = strings.Repeat(" ", 4096) + "text"
			}, "problem"),
			Entry("a problem of 4,097 bytes whose text starts after the 4,093 bytes the cut keeps (review round 4, L1)", func(f *noshow.Finding) {
				f.Problem = strings.Repeat(" ", 4093) + "abcd"
			}, "problem"),
			Entry("a remediation whose text starts after 4,096 bytes of white space", func(f *noshow.Finding) {
				f.Remediation = strings.Repeat("\n", 5000) + "fix"
			}, "remediation"),
			Entry("a range on a finding about the whole tree", func(f *noshow.Finding) {
				f.Path, f.Range = ".", &noshow.Range{StartLine: 1, EndLine: 1}
			}, "range"),
			Entry("a related location at the root with a range", func(f *noshow.Finding) {
				f.RelatedLocations = []noshow.Location{{Path: ".", Range: &noshow.Range{StartLine: 1, EndLine: 1}}}
			}, "related_locations"),
			Entry("no remediation", func(f *noshow.Finding) { f.Remediation = "" }, "remediation"),
			Entry("a related location with an invalid path", func(f *noshow.Finding) {
				f.RelatedLocations = []noshow.Location{{Path: "../b.md"}}
			}, "related_locations"),
			Entry("a related location with an invalid range", func(f *noshow.Finding) {
				f.RelatedLocations = []noshow.Location{{Path: "b.md", Range: &noshow.Range{StartLine: 0, EndLine: 0}}}
			}, "related_locations"),
			Entry("a negative related_locations_left_out", func(f *noshow.Finding) { f.RelatedLocationsLeftOut = -1 }, "related_locations_left_out"),
		)

		DescribeTable("keeps a finding that meets the contract at each of those edges",
			func(edgeFinding func(*noshow.Finding)) {
				finding := customFinding("a.md")
				edgeFinding(&finding)

				report := runOnce(noshow.Input{FS: fstest.MapFS{}, Rules: []noshow.Rule{fakeRule{id: "acme/check", findings: []noshow.Finding{finding}}}})

				Expect(report.Notices).To(BeEmpty())
				Expect(report.Findings).To(HaveLen(1))
			},
			Entry("the rule's own id as rule_id", func(f *noshow.Finding) { f.RuleID = "acme/check" }),
			Entry("a problem of exactly 4,096 bytes whose text starts after 4,093 bytes of white space, which the report keeps whole", func(f *noshow.Finding) {
				f.Problem = strings.Repeat(" ", 4093) + "abc"
			}),
			Entry("a later rule_version", func(f *noshow.Finding) { f.RuleVersion = 7 }),
			Entry("each severity it may take, info the lowest", func(f *noshow.Finding) { f.Severity = noshow.SeverityInfo }),
			Entry("low confidence and a heuristic basis", func(f *noshow.Finding) {
				f.Confidence, f.Basis = noshow.ConfidenceLow, noshow.BasisHeuristic
			}),
			Entry("a related location at the root, with no range", func(f *noshow.Finding) { f.RelatedLocations = []noshow.Location{{Path: "."}} }),
			Entry("a finding about the whole tree, at its root, with no range", func(f *noshow.Finding) { f.Path, f.Range = ".", nil }),
			Entry("a path the walk did not admit, as a presence finding names a missing file", func(f *noshow.Finding) { f.Path = "missing/CLAUDE.md" }),
			Entry("a path of exactly 4,096 bytes", func(f *noshow.Finding) { f.Path = strings.Repeat("a", 4096) }),
			Entry("a path with a backslash, an ordinary byte in a name (DR-4)", func(f *noshow.Finding) { f.Path = `docs\a.md` }),
			Entry("a finding about a whole file, with no range", func(f *noshow.Finding) { f.Range = nil }),
			Entry("a range of whole lines, with no columns", func(f *noshow.Finding) { f.Range = &noshow.Range{StartLine: 2, EndLine: 4} }),
			Entry("an empty span on one line", func(f *noshow.Finding) {
				f.Range = &noshow.Range{StartLine: 1, EndLine: 1, StartColumn: 4, EndColumn: 4}
			}),
			Entry("a span whose end column is before its start column on a later line", func(f *noshow.Finding) {
				f.Range = &noshow.Range{StartLine: 1, EndLine: 2, StartColumn: 9, EndColumn: 2}
			}),
			Entry("related locations with and without a range", func(f *noshow.Finding) {
				f.RelatedLocations = []noshow.Location{{Path: "b.md"}, {Path: "c.md", Range: &noshow.Range{StartLine: 1, EndLine: 1}}}
				f.RelatedLocationsLeftOut = 3
			}),
			Entry("an empty subject and evidence", func(f *noshow.Finding) { f.Subject, f.Evidence = noshow.RepositoryText{}, noshow.RepositoryText{} }),
		)
	})

	When("a rule panics in its Check (consensus panel round 15, Q1)", func() {
		It("gives a check-failed notice with reason rule_panicked naming the rule, keeps every other finding, and marks the run incomplete", func() {
			panicking := fakeRule{id: "acme/panicking", check: func(context.Context, noshow.RuleInput) ([]noshow.Finding, error) {
				panic("check " + canary)
			}}
			rules := []noshow.Rule{panicking, fakeRule{id: "acme/ok", findings: []noshow.Finding{customFinding("b.md")}}}

			report, err := noshow.Run(context.Background(), noshow.Input{FS: claudeTree("@./missing.md\n", nil), Rules: rules})

			Expect(err).NotTo(HaveOccurred())
			Expect(report.Notices).To(Equal([]noshow.Notice{customCheckFailed("acme/panicking", noshow.ReasonRulePanicked, 0)}))
			Expect(ruleIDsOf(report)).To(Equal([]string{malformedImport, "acme/ok"}))
			Expect(report.Complete).To(BeFalse())
			Expect(containsCanary(report)).To(BeFalse())
		})

		It("gives the notice for a panic with a nil value too", func() {
			panicking := fakeRule{id: "acme/panicking", check: func(context.Context, noshow.RuleInput) ([]noshow.Finding, error) {
				panic(nil)
			}}

			report := runOnce(noshow.Input{FS: fstest.MapFS{}, Rules: []noshow.Rule{panicking}})

			Expect(report.Notices).To(Equal([]noshow.Notice{customCheckFailed("acme/panicking", noshow.ReasonRulePanicked, 0)}))
		})
	})

	When("several of a rule's findings break different clauses of the contract", func() {
		It("names each clause once, in byte order", func() {
			noSeverity := customFinding("a.md")
			noSeverity.Severity = ""
			badPath := customFinding("a.md")
			badPath.Path = "/a.md"
			badBoth := customFinding("a.md")
			badBoth.Path, badBoth.Problem = "", ""

			report := runOnce(noshow.Input{FS: fstest.MapFS{}, Rules: []noshow.Rule{fakeRule{id: "acme/check", findings: []noshow.Finding{noSeverity, badPath, badBoth}}}})

			want := customCheckFailed("acme/check", noshow.ReasonInvalidFinding, 3)
			want.Detail.Fields = []string{"path", "problem", "severity"}
			Expect(report.Notices).To(Equal([]noshow.Notice{want}))
		})
	})

	When("the caller's context ends during a rule", func() {
		It("keeps what that rule returned, runs no later rule, and returns the partial report with a cancelled notice (DR-13)", func() {
			ctx, cancel := context.WithCancel(context.Background())
			DeferCleanup(cancel)
			later := false
			rules := []noshow.Rule{
				fakeRule{id: "acme/cancelling", check: func(context.Context, noshow.RuleInput) ([]noshow.Finding, error) {
					cancel()
					return []noshow.Finding{customFinding("a.md")}, nil
				}},
				fakeRule{id: "acme/later", check: func(context.Context, noshow.RuleInput) ([]noshow.Finding, error) {
					later = true
					return nil, nil
				}},
			}

			report, err := noshow.Run(ctx, noshow.Input{FS: fstest.MapFS{}, Rules: rules})

			Expect(err).To(MatchError(context.Canceled))
			Expect(later).To(BeFalse())
			Expect(ruleIDsOf(report)).To(Equal([]string{"acme/cancelling"}))
			Expect(report.Notices).To(Equal([]noshow.Notice{{
				Code: noshow.NoticeCancelled, Path: ".", Incomplete: true, Detail: noshow.NoticeDetail{Reason: noshow.ReasonCanceled},
			}}))
		})

		DescribeTable("ends the run as cancelled when the rule that saw the context end is the last or only one (review round 1, M1)",
			func(rule noshow.Rule, wantRules []string, before ...noshow.Notice) {
				ctx, cancel := context.WithCancel(context.Background())
				DeferCleanup(cancel)
				ctx = context.WithValue(ctx, cancelKey{}, cancel)

				report, err := noshow.Run(ctx, noshow.Input{FS: fstest.MapFS{"notes.md": file("")}, Rules: []noshow.Rule{fakeRule{id: "acme/first", findings: []noshow.Finding{customFinding("b.md")}}, rule}})

				Expect(err).To(MatchError(context.Canceled))
				Expect(report.Complete).To(BeFalse())
				Expect(ruleIDsOf(report)).To(ConsistOf(wantRules))
				Expect(report.Notices).To(Equal(append(before, noshow.Notice{
					Code: noshow.NoticeCancelled, Path: ".", Incomplete: true, Detail: noshow.NoticeDetail{Reason: noshow.ReasonCanceled},
				})))
			},
			Entry("a last rule that returns a finding after the context ends", lastRuleCancelling(func(noshow.RuleInput) []noshow.Finding {
				return []noshow.Finding{customFinding("a.md")}
			}), []string{"acme/first", "acme/last"}),
			Entry("a last rule that panics after the context ends, which also gets its rule_panicked notice (review round 2, L2)", lastRulePanickingAfterCancel(), []string{"acme/first"},
				customCheckFailed("acme/last", noshow.ReasonRulePanicked, 0)),
			Entry("a last rule that cannot read once the context ends and returns nothing", lastRuleCancelling(func(in noshow.RuleInput) []noshow.Finding {
				_, _ = in.Reader.ReadFile("notes.md")
				return nil
			}), []string{"acme/first"}),
		)

		It("ends the run as cancelled when the only rule outlives a deadline and returns no error", func() {
			ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
			DeferCleanup(cancel)
			slow := fakeRule{id: "acme/slow", check: func(ctx context.Context, _ noshow.RuleInput) ([]noshow.Finding, error) {
				<-ctx.Done()
				return nil, nil
			}}

			report, err := noshow.Run(ctx, noshow.Input{FS: fstest.MapFS{}, Rules: []noshow.Rule{slow}})

			Expect(err).To(MatchError(context.DeadlineExceeded))
			Expect(report.Complete).To(BeFalse())
			Expect(report.Notices).To(Equal([]noshow.Notice{{
				Code: noshow.NoticeCancelled, Path: ".", Incomplete: true, Detail: noshow.NoticeDetail{Reason: noshow.ReasonDeadlineExceeded},
			}}))
		})

		It("gives a rule that returns an error once the context has ended no check-failed notice, as the cancelled notice says why", func() {
			ctx, cancel := context.WithCancel(context.Background())
			DeferCleanup(cancel)
			failing := fakeRule{id: "acme/failing", check: func(ctx context.Context, _ noshow.RuleInput) ([]noshow.Finding, error) {
				cancel()
				return nil, ctx.Err()
			}}

			report, _ := noshow.Run(ctx, noshow.Input{FS: fstest.MapFS{}, Rules: []noshow.Rule{failing}})

			Expect(report.Notices).To(HaveLen(1))
			Expect(report.Notices[0].Code).To(Equal(noshow.NoticeCancelled))
		})
	})

	When("the context ends during the walk", func() {
		It("runs no custom rule", func() {
			ran := false
			rule := fakeRule{id: "acme/check", check: func(context.Context, noshow.RuleInput) ([]noshow.Finding, error) {
				ran = true
				return nil, nil
			}}

			_, err := noshow.Run(cancelledContext(), noshow.Input{FS: fstest.MapFS{"a.md": file("")}, Rules: []noshow.Rule{rule}})

			Expect(err).To(MatchError(context.Canceled))
			Expect(ran).To(BeFalse())
		})
	})
})

var _ = Describe("The custom rules of a scoped run (AC-11.8)", func() {
	scoped := func(rules ...noshow.Rule) noshow.Report {
		return runOnce(noshow.Input{FS: fstest.MapFS{"a.md": file("a"), "b.md": file("b")}, Paths: []string{"a.md"}, Rules: rules})
	}

	It("runs only those whose FileLocal returns true, and names the others in byte order", func() {
		found := func(context.Context, noshow.RuleInput) ([]noshow.Finding, error) {
			return []noshow.Finding{customFinding("a.md")}, nil
		}
		report := scoped(
			fakeRule{id: "acme/plain", check: found},
			fileLocalRule{fakeRule: fakeRule{id: "acme/local", check: found}, local: true},
			fileLocalRule{fakeRule: fakeRule{id: "acme/declined", check: found}, local: false},
		)

		Expect(report.Scope.RulesSkipped).To(Equal([]string{"acme/declined", "acme/plain", "noshow/missing-agents-md", "noshow/missing-claude-md", "noshow/missing-copilot-instructions"}))
		Expect(report.Findings).To(HaveLen(1))
		Expect(report.Findings[0].RuleID).To(Equal("acme/local"))
		Expect(report.Complete).To(BeTrue())
	})

	It("does not run one whose FileLocal panics, names it, and is incomplete (consensus panel round 16, Q4)", func() {
		ran := false
		report := scoped(panickingFileLocalRule{fakeRule: fakeRule{id: "acme/x", check: func(context.Context, noshow.RuleInput) ([]noshow.Finding, error) {
			ran = true
			return nil, nil
		}}})

		Expect(ran).To(BeFalse())
		Expect(report.Scope.RulesSkipped).To(ContainElement("acme/x"))
		expectNotices(report, notice(noshow.NoticeCheckFailed, ".", true, noshow.NoticeDetail{Reason: noshow.ReasonRulePanicked, RuleID: "acme/x"}))
	})

	It("never asks one in a full run", func() {
		report := runOnce(noshow.Input{FS: fstest.MapFS{"a.md": file("a")}, Rules: []noshow.Rule{panickingFileLocalRule{fakeRule: fakeRule{id: "acme/x"}}}})

		Expect(report.Complete).To(BeTrue())
		Expect(report.Scope).To(Equal(noshow.Scope{Mode: noshow.ScopeFull, Paths: []string{}, RulesSkipped: []string{}}))
	})

	It("gives one the named files alone, to list and to read", func() {
		var facts noshow.Facts
		var other error
		scoped(fileLocalRule{fakeRule: fakeRule{id: "acme/local", check: func(_ context.Context, in noshow.RuleInput) ([]noshow.Finding, error) {
			facts = in.Facts
			_, other = in.Reader.ReadFile("b.md")
			return nil, nil
		}}, local: true})

		Expect(facts.Files).To(Equal([]string{"a.md"}))
		Expect(other).To(MatchError(fs.ErrNotExist))
		Expect(other).To(MatchError(noshow.ErrOutOfScope))
	})

	It("gives one no file that the run reads only to decide its own rules", func() {
		var facts noshow.Facts
		refused := map[string]error{}
		runOnce(noshow.Input{
			FS:    fstest.MapFS{"docs/a.md": file("@b.md\n"), "docs/b.md": file("b"), "CLAUDE.md": file("@docs/a.md\n"), ".claude/settings.json": file("{}")},
			Paths: []string{"docs/a.md"},
			Rules: []noshow.Rule{fileLocalRule{fakeRule: fakeRule{id: "acme/local", check: func(_ context.Context, in noshow.RuleInput) ([]noshow.Finding, error) {
				facts = in.Facts
				for _, name := range []string{"docs/b.md", "CLAUDE.md", ".claude/settings.json"} {
					_, refused[name] = in.Reader.ReadFile(name)
				}
				return nil, nil
			}}, local: true}},
		})

		Expect(facts.Files).To(Equal([]string{"docs/a.md"}))
		Expect(refused).To(HaveLen(3))
		Expect(refused).To(HaveEach(MatchError(noshow.ErrOutOfScope)))
	})

	DescribeTable("says of a named file that it did not admit what a full run says", func(tree fstest.MapFS, path string) {
		var refused error
		runOnce(noshow.Input{FS: tree, Paths: []string{path}, Rules: []noshow.Rule{fileLocalRule{fakeRule: fakeRule{id: "acme/local", check: func(_ context.Context, in noshow.RuleInput) ([]noshow.Finding, error) {
			_, refused = in.Reader.ReadFile(path)
			return nil, nil
		}}, local: true}}})

		Expect(refused).To(MatchError(fs.ErrNotExist))
		Expect(refused).NotTo(MatchError(noshow.ErrOutOfScope))
	},
		Entry("one that git ignores", fstest.MapFS{".gitignore": gitignore("CLAUDE.local.md\n"), "CLAUDE.local.md": file("x")}, "CLAUDE.local.md"),
		Entry("one that is gone", fstest.MapFS{"a.md": file("x")}, "gone.md"),
	)

	reading := func(name string, wrap func(error) error) noshow.Rule {
		return fileLocalRule{fakeRule: fakeRule{id: "acme/local", check: func(_ context.Context, in noshow.RuleInput) ([]noshow.Finding, error) {
			_, err := in.Reader.ReadFile(name)
			return []noshow.Finding{customFinding("a.md")}, wrap(err)
		}}, local: true}
	}
	asIs := func(err error) error { return err }

	DescribeTable("leaves one open that needs a file which was not named, and keeps none of its findings (consensus round 33, Q2)", func(wrap func(error) error) {
		report := scoped(reading("b.md", wrap))

		expectNotices(report, notice(noshow.NoticeScopeUndecided, ".", false, noshow.NoticeDetail{
			Reason: noshow.ReasonOutOfScope, RuleIDs: []string{"acme/local"}, Fix: fullRunFix,
		}))
		Expect(report.Findings).To(BeEmpty())
		Expect(report.Complete).To(BeTrue())
		Expect(report.Scope.FullScanAdvised).To(BeTrue())
	},
		Entry("with the error as it is", asIs),
		Entry("with the error wrapped", func(err error) error { return fmt.Errorf("reading: %w", err) }),
	)

	DescribeTable("is incomplete for one that fails otherwise", func(tree fstest.MapFS, paths []string, rule noshow.Rule) {
		report := runOnce(noshow.Input{FS: tree, Paths: paths, Rules: []noshow.Rule{rule}})

		expectNotices(report, notice(noshow.NoticeCheckFailed, ".", true, noshow.NoticeDetail{Reason: noshow.ReasonRuleError, RuleID: "acme/local"}))
	},
		Entry("with an error of its own", fstest.MapFS{"a.md": file("a")}, []string{"a.md"}, reading("b.md", func(error) error { return errors.New("x") })),
		Entry("with an error that panics when asked", fstest.MapFS{"a.md": file("a")}, []string{"a.md"}, reading("b.md", func(error) error { return panickingError{} })),
		Entry("with this error in a full run, which has no scope", fstest.MapFS{"a.md": file("a")}, nil, reading("b.md", func(error) error { return noshow.ErrOutOfScope })),
	)

	It("does not say that a file is out of scope in a full run", func() {
		var err error
		runOnce(noshow.Input{FS: fstest.MapFS{"a.md": file("a")}, Rules: []noshow.Rule{fakeRule{id: "acme/x", check: func(_ context.Context, in noshow.RuleInput) ([]noshow.Finding, error) {
			_, err = in.Reader.ReadFile("b.md")
			return nil, nil
		}}}})

		Expect(err).To(MatchError(fs.ErrNotExist))
		Expect(err).NotTo(MatchError(noshow.ErrOutOfScope))
	})
})

// panickingError is an error of a rule that cannot be compared.
type panickingError struct{}

func (panickingError) Error() string { return "x" }

func (panickingError) Is(error) bool { panic("x") }

// cancelKey keys the cancel func of a context a spec runs, so a rule can end the run's context itself.
type cancelKey struct{}

func cancelOf(ctx context.Context) context.CancelFunc {
	cancel, _ := ctx.Value(cancelKey{}).(context.CancelFunc)
	return cancel
}

// lastRuleCancelling is a rule, acme/last, that cancels the run's context, through the cancel func the context
// carries, and then returns what answer gives with no error.
func lastRuleCancelling(answer func(noshow.RuleInput) []noshow.Finding) noshow.Rule {
	return fakeRule{id: "acme/last", check: func(ctx context.Context, in noshow.RuleInput) ([]noshow.Finding, error) {
		cancelOf(ctx)()
		return answer(in), nil
	}}
}

// lastRulePanickingAfterCancel is a rule, acme/last, that cancels the run's context and then panics.
func lastRulePanickingAfterCancel() noshow.Rule {
	return fakeRule{id: "acme/last", check: func(ctx context.Context, _ noshow.RuleInput) ([]noshow.Finding, error) {
		cancelOf(ctx)()
		panic("after cancel")
	}}
}
