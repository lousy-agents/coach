package validationtasks

import (
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	firstDoctorSpecRecord  = `{"versions": [{"spec_version": "0.2.0", "sha256": "aaa"}]}` + "\n"
	secondDoctorSpecRecord = `{"versions": [{"spec_version": "0.2.0", "sha256": "aaa"}, {"spec_version": "0.3.0", "sha256": "bbb"}]}` + "\n"
)

var _ = Describe("fetching the base branch's doctor spec record (AC-8.6)", func() {
	var repos specHistoryRepos

	BeforeEach(func() {
		repos = newSpecHistoryRepos()
	})

	It("reads the record at the base commit the event names, not the branch's current tip", func() {
		first := repos.commitRecord(firstDoctorSpecRecord)
		repos.commitRecord(secondDoctorSpecRecord)

		run := repos.fetchBaseRecord("COACH_DOCTOR_SPEC_BASE_SHA=" + first)

		Expect(run.exitCode).To(Equal(0), run.output)
		Expect(run.record).To(Equal(firstDoctorSpecRecord))
	})

	It("reads the base branch's tip when no commit is named", func() {
		repos.commitRecord(firstDoctorSpecRecord)
		repos.commitRecord(secondDoctorSpecRecord)

		run := repos.fetchBaseRecord("COACH_DOCTOR_SPEC_BASE_REF=main")

		Expect(run.exitCode).To(Equal(0), run.output)
		Expect(run.record).To(Equal(secondDoctorSpecRecord))
	})

	It("falls back to the branch when the event's commit is all zeros, as a push that creates a branch gives", func() {
		repos.commitRecord(firstDoctorSpecRecord)

		run := repos.fetchBaseRecord("COACH_DOCTOR_SPEC_BASE_SHA=0000000000000000000000000000000000000000")

		Expect(run.exitCode).To(Equal(0), run.output)
		Expect(run.record).To(Equal(firstDoctorSpecRecord))
	})

	It("writes an empty record when the base has none yet", func() {
		base := repos.commitRecord("")

		run := repos.fetchBaseRecord("COACH_DOCTOR_SPEC_BASE_SHA=" + base)

		Expect(run.exitCode).To(Equal(0), run.output)
		Expect(run.record).To(Equal(emptyDoctorSpecRecord))
	})

	It("leaves the developer's clone whole: not shallow, and FETCH_HEAD untouched", func() {
		repos.commitRecord(firstDoctorSpecRecord)
		second := repos.commitRecord(secondDoctorSpecRecord)

		run := repos.fetchBaseRecord("COACH_DOCTOR_SPEC_BASE_SHA=" + second)

		Expect(run.exitCode).To(Equal(0), run.output)
		Expect(trimmed(repos.git(repos.clone, "rev-parse", "--is-shallow-repository"))).To(Equal("false"))
		Expect(trimmed(repos.git(repos.clone, "rev-list", "--count", "HEAD"))).To(Equal("2"))
		Expect(filepath.Join(repos.clone, ".git", "FETCH_HEAD")).NotTo(BeAnExistingFile())
	})

	DescribeTable("refuses a base it cannot trust as a git argument", func(env, want string) {
		repos.commitRecord(firstDoctorSpecRecord)

		run := repos.fetchBaseRecord(env)

		Expect(run.exitCode).NotTo(Equal(0))
		Expect(run.output).To(ContainSubstring(want))
	},
		Entry("a branch name that starts with a hyphen", "COACH_DOCTOR_SPEC_BASE_REF=--upload-pack=touch", "not a branch name"),
		Entry("a commit that is not 40 hex digits", "COACH_DOCTOR_SPEC_BASE_SHA=abc", "not a commit SHA"),
	)
})
