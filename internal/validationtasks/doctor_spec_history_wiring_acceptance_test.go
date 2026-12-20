package validationtasks

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("doctor-spec-history wiring (AC-8.6)", func() {
	var toml, yml string

	BeforeEach(func() {
		toml = readRepoText("mise.toml")
		yml = readRepoText(".github/workflows/ci.yml")
	})

	When("a pull request edits pkg/doctor/spec-digests.json", func() {
		It("has a task that runs exactly the labelled base-branch check, with the base record it fetched", func() {
			body := taskBody(toml, "doctor-spec-history")
			Expect(body).To(ContainSubstring(".github/scripts/fetch-doctor-spec-base-record.sh . \"$base_record\""),
				"the record has to come from the base commit, fetched without touching the developer's clone")
			Expect(body).To(ContainSubstring(`COACH_DOCTOR_SPEC_DIGESTS_BASE="$base_record" go test`),
				"the variable the spec reads, spelled exactly, so the spec does not fail for want of it")
			Expect(body).To(ContainSubstring(`-run '^TestDoctorAcceptance$' ./pkg/doctor`),
				"the suite that holds the check, matched exactly")
			Expect(body).To(ContainSubstring("-ginkgo.label-filter=spec-history-base -ginkgo.fail-on-empty"),
				"the label selects only the real check, and an empty selection fails")
		})

		It("runs the task in the required verify job, against the commit the event names as base", func() {
			verify := jobBody(yml, "verify")
			Expect(verify).To(ContainSubstring("mise run doctor-spec-history"),
				"a task no job runs never gates a merge")
			Expect(verify).To(ContainSubstring("COACH_DOCTOR_SPEC_BASE_SHA: ${{ github.event.pull_request.base.sha || "+
				"github.event.merge_group.base_sha || github.event.before }}"),
				"a pull request, the merge queue and a push to main each compare against their own base commit")
			Expect(verify).To(ContainSubstring("COACH_DOCTOR_SPEC_BASE_REF: ${{ github.base_ref || 'main' }}"))
		})
	})
})
