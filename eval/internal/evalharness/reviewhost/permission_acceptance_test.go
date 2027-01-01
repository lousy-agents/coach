package reviewhost_test

import (
	"context"
	"encoding/json"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewhost"
)

const permissionFile = "eval/protocol/decisions/15.15.json"

var noon = time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)

// permissionRecord is an invented record with the fields the owner was given.
func permissionRecord(change func(map[string]any)) string {
	record := map[string]any{
		"schema_version": "1", "decision": "15.15", "permitted": true, "decided_by": "an owner", "decided_on": "2026-12-31",
		"basis": "invented for a test", "sources": []any{map[string]any{"url": "https://example.com"}}, "account": "a login",
		"covers": []any{"author", "blind_reviewer", "finding_labeller"}, "model": "claude-opus-5-6", "effort": "high",
		"caps": map[string]any{
			"trials": 280, "tokens_total": 500000000, "tokens_per_run": 10000000, "turns_per_run": 80, "timeout_seconds": 1800,
			"run_hours": 10, "parallel_runs": 4, "usage_credits": false,
		},
		"weekly_trials": 280, "on_usage_limit": "pause_and_resume", "pause_at_plan_usage": 0.7, "expires": "2027-01-02",
	}
	if change != nil {
		change(record)
	}
	data, err := json.MarshalIndent(record, "", "  ")
	Expect(err).NotTo(HaveOccurred())
	return string(data)
}

var _ = Describe("The owner's permission", func() {
	var checkout repository

	BeforeEach(func() {
		checkout = newRepository()
		checkout.commit("start", map[string]string{"README.md": "x"})
	})

	It("is refused while the record is absent, and nothing creates it (R24)", func() {
		_, err := reviewhost.LoadPermission(context.Background(), checkout.dir, noon)
		Expect(err).To(MatchError(reviewhost.ErrNotPermitted))
		Expect(checkout.path(permissionFile)).NotTo(BeAnExistingFile())
	})

	It("is refused while the record is on disk but not committed (R24)", func() {
		checkout.write(permissionFile, permissionRecord(nil))
		_, err := reviewhost.LoadPermission(context.Background(), checkout.dir, noon)
		Expect(err).To(MatchError(reviewhost.ErrNotPermitted))
	})

	It("is refused when the file on disk is not the committed one (R24)", func() {
		checkout.commit("decide", map[string]string{permissionFile: permissionRecord(nil)})
		checkout.write(permissionFile, permissionRecord(func(r map[string]any) { r["weekly_trials"] = 999 }))
		_, err := reviewhost.LoadPermission(context.Background(), checkout.dir, noon)
		Expect(err).To(MatchError(reviewhost.ErrNotPermitted))
	})

	It("gives its caps when it is committed and valid (R24)", func() {
		checkout.commit("decide", map[string]string{permissionFile: permissionRecord(nil)})
		permission, err := reviewhost.LoadPermission(context.Background(), checkout.dir, noon)
		Expect(err).NotTo(HaveOccurred())
		Expect(permission.Caps.Trials).To(Equal(280))
		Expect(permission.Caps.ParallelRuns).To(Equal(4))
		Expect(permission.PauseAtPlanUsage).To(Equal(0.7))
	})

	cap := func(name string, value any) func(map[string]any) {
		return func(r map[string]any) { r["caps"].(map[string]any)[name] = value }
	}
	set := func(name string, value any) func(map[string]any) {
		return func(r map[string]any) { r[name] = value }
	}
	DescribeTable("is refused for each thing that is wrong on its own (R24)", func(change func(map[string]any), at time.Time) {
		checkout.commit("decide", map[string]string{permissionFile: permissionRecord(change)})
		_, err := reviewhost.LoadPermission(context.Background(), checkout.dir, at)
		Expect(err).To(MatchError(reviewhost.ErrNotPermitted))
	},
		Entry("not permitted", set("permitted", false), noon),
		Entry("another decision", set("decision", "15.16"), noon),
		Entry("another version", set("schema_version", "2"), noon),
		Entry("nobody decided", set("decided_by", ""), noon),
		Entry("no day", set("decided_on", ""), noon),
		Entry("no basis", set("basis", ""), noon),
		Entry("no account", set("account", ""), noon),
		Entry("the reviewer is not covered", set("covers", []any{"author"}), noon),
		Entry("the author is not covered", set("covers", []any{"blind_reviewer"}), noon),
		Entry("no model", set("model", ""), noon),
		Entry("no effort", set("effort", ""), noon),
		Entry("another way to handle a limit", set("on_usage_limit", "continue"), noon),
		Entry("no pause", set("pause_at_plan_usage", 0), noon),
		Entry("a pause above the whole plan", set("pause_at_plan_usage", 1.1), noon),
		Entry("no date", set("expires", "soon"), noon),
		Entry("an unknown field", set("also", "this"), noon),
		Entry("no trials", cap("trials", 0), noon),
		Entry("no tokens in all", cap("tokens_total", 0), noon),
		Entry("no tokens per run", cap("tokens_per_run", 0), noon),
		Entry("no turns", cap("turns_per_run", 0), noon),
		Entry("no time limit", cap("timeout_seconds", 0), noon),
		Entry("no run hours", cap("run_hours", 0), noon),
		Entry("no parallel runs", cap("parallel_runs", 0), noon),
		Entry("paid usage", cap("usage_credits", true), noon),
		Entry("it has expired", func(map[string]any) {}, time.Date(2027, 1, 2, 0, 0, 0, 0, time.UTC)),
	)

	DescribeTable("is not enough while an API key is set, whose value is never shown (R24)", func(name string) {
		err := reviewhost.CheckNoAPIKey(func(asked string) string {
			if asked == name {
				return "sk-invented"
			}
			return ""
		})
		Expect(err).To(MatchError(ContainSubstring(name)))
		Expect(err.Error()).NotTo(ContainSubstring("sk-invented"))
	},
		Entry("an API key", "ANTHROPIC_API_KEY"),
		Entry("a bearer token", "ANTHROPIC_AUTH_TOKEN"),
		Entry("another provider", "CLAUDE_CODE_USE_BEDROCK"),
	)
})
