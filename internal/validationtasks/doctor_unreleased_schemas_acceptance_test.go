package validationtasks

import (
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	unreleasedSchemaKept = 1
	thirdDoctorSchema    = "pkg/doctor/schemas/0.100.0/report.schema.json"
)

var _ = Describe("keeping only the schemas that a release writes, and the newest one (#1495)", func() {
	var repos releasedSchemaRepos

	BeforeEach(func() {
		repos = newReleasedSchemaRepos()
		repos.commit()
		repos.release("v0.16.0")
	})

	It("fails when an older schema that no release holds stays beside the newest, and names the folder to remove", func() {
		repos.write(firstDoctorSchema, `{"a": 1}`)
		repos.write(secondDoctorSchema, `{"b": 1}`)
		repos.commit()

		run := repos.check()

		Expect(run.exitCode).To(Equal(unreleasedSchemaKept), run.output)
		Expect(run.output).To(ContainSubstring("git rm -r pkg/doctor/schemas/0.12.0"))
		Expect(run.output).NotTo(ContainSubstring("git rm -r pkg/doctor/schemas/0.13.0"), "the newest schema is the next release's")
	})

	DescribeTable("compares versions by number, part by part", func(older, newer string) {
		repos.write("pkg/doctor/schemas/"+older+"/report.schema.json", `{"a": 1}`)
		repos.write("pkg/doctor/schemas/"+newer+"/report.schema.json", `{"b": 1}`)
		repos.commit()

		run := repos.check()

		Expect(run.exitCode).To(Equal(unreleasedSchemaKept), run.output)
		Expect(run.output).To(ContainSubstring("git rm -r pkg/doctor/schemas/" + older + "\n"))
		Expect(run.output).NotTo(ContainSubstring("git rm -r pkg/doctor/schemas/" + newer + "\n"))
	},
		Entry("the minor", "0.13.0", "0.100.0"),
		Entry("the patch", "0.17.0", "0.17.1"),
		Entry("the patch, with two digits", "0.17.9", "0.17.10"),
		Entry("the major before the minor", "0.99.0", "1.0.0"),
		Entry("the minor before the patch", "0.17.5", "0.18.0"),
	)

	It("names a folder once, however many files it holds", func() {
		repos.write(firstDoctorSchema, `{"a": 1}`)
		repos.write("pkg/doctor/schemas/0.12.0/notes.md", "a")
		repos.write(secondDoctorSchema, `{"b": 1}`)
		repos.commit()

		run := repos.check()

		Expect(run.exitCode).To(Equal(unreleasedSchemaKept), run.output)
		Expect(strings.Count(run.output, "git rm -r")).To(Equal(1), run.output)
	})

	It("doesn't end a failure with a line that reads like a pass", func() {
		repos.write(firstDoctorSchema, `{"a": 1}`)
		repos.write(secondDoctorSchema, `{"b": 1}`)
		repos.commit()

		run := repos.check()

		Expect(run.exitCode).To(Equal(unreleasedSchemaKept), run.output)
		Expect(run.output).NotTo(ContainSubstring("every schema may still change"))
	})

	DescribeTable("fails for a folder whose name is no version, and never takes it for the newest", func(folder string) {
		repos.write(firstDoctorSchema, `{"a": 1}`)
		repos.write("pkg/doctor/schemas/"+folder+"/report.schema.json", `{"b": 1}`)
		repos.commit()

		run := repos.check()

		Expect(run.exitCode).To(Equal(unreleasedSchemaKept), run.output)
		Expect(run.output).To(ContainSubstring("no spec_version"))
		Expect(run.output).NotTo(ContainSubstring("git rm"), "the one version there is the newest")
	},
		Entry("a date", "2020-12"),
		Entry("a version with a suffix", "1.0.0-rc.1"),
		Entry("a version with a leading zero", "0.013.0"),
		Entry("a version with a leading zero at its end", "0.13.00"),
		Entry("two numbers", "9.9"),
		Entry("four numbers", "9.9.9.9"),
	)

	It("prints no shell syntax from a folder's name, since agents run what the message tells them", func() {
		repos.write(firstDoctorSchema, `{"a": 1}`)
		repos.write("pkg/doctor/schemas/9.9.9;$(touch pwned)`id`/report.schema.json", `{"b": 1}`)
		repos.commit()

		run := repos.check()

		Expect(run.exitCode).To(Equal(unreleasedSchemaKept), run.output)
		Expect(run.output).To(ContainSubstring("9.9.9??"))
		Expect(run.output).NotTo(ContainSubstring("$("))
		Expect(run.output).NotTo(ContainSubstring("`id"))
	})

	It("accepts a folder that is no version once a release holds it, since it can't go any more", func() {
		repos.releaseSchema("v0.17.0", "pkg/doctor/schemas/2020-12/report.schema.json", `{"a": 1}`)
		repos.write(firstDoctorSchema, `{"b": 1}`)
		repos.commit()

		run := repos.check()

		Expect(run.exitCode).To(Equal(0), run.output)
	})

	DescribeTable("says that nothing was checked when a tool it needs crashes", func(argument string) {
		repos.releaseSchema("v0.17.0", firstDoctorSchema, `{"a": 1}`)

		run := repos.check(awkFailingOn(argument)...)

		Expect(run.exitCode).To(Equal(releasesUnreadable), run.output)
		Expect(run.output).To(ContainSubstring("so nothing was checked"))
	},
		Entry("while it reads a release", "tag=v0.17.0"),
		Entry("while it reads the commit", `print entry[3] "\t" $2 }`),
		Entry("while it looks for leftovers", "schemas=pkg/doctor/schemas"),
		Entry("while it compares", "kept = kept"),
	)

	It("passes when a bump moves the unreleased schema to its new version", func() {
		repos.write(firstDoctorSchema, `{"a": 1}`)
		repos.commit()
		repos.git(repos.clone, "mv", "pkg/doctor/schemas/0.12.0", "pkg/doctor/schemas/0.13.0")
		repos.commit()

		run := repos.check()

		Expect(run.exitCode).To(Equal(0), run.output)
	})

	It("says that nothing was checked in a clone without a commit", func() {
		empty := filepath.Join(GinkgoT().TempDir(), "empty")
		repos.git(repos.home, "init", "-q", empty)
		repos.git(empty, "remote", "add", "origin", "file://"+repos.origin)

		run := repos.checkIn(empty)

		Expect(run.exitCode).To(Equal(releasesUnreadable), run.output)
		Expect(run.output).To(ContainSubstring("the repository has no commit HEAD, so nothing was checked"))
	})

	When("a release holds the oldest schema", func() {
		BeforeEach(func() {
			repos.releaseSchema("v0.17.0", firstDoctorSchema, `{"a": 1}`)
		})

		It("passes with that one and the newest", func() {
			repos.write(secondDoctorSchema, `{"b": 1}`)
			repos.commit()

			run := repos.check()

			Expect(run.exitCode).To(Equal(0), run.output)
		})

		It("fails for one between them, and doesn't ask to remove the released one", func() {
			repos.write(secondDoctorSchema, `{"b": 1}`)
			repos.write(thirdDoctorSchema, `{"c": 1}`)
			repos.commit()

			run := repos.check()

			Expect(run.exitCode).To(Equal(unreleasedSchemaKept), run.output)
			Expect(run.output).To(ContainSubstring("git rm -r pkg/doctor/schemas/0.13.0"))
			Expect(run.output).NotTo(ContainSubstring("git rm -r pkg/doctor/schemas/0.12.0"))
		})

		It("reports a changed released schema and a leftover one together", func() {
			repos.write(firstDoctorSchema, `{"a": 2}`)
			repos.write(secondDoctorSchema, `{"b": 1}`)
			repos.write(thirdDoctorSchema, `{"c": 1}`)
			repos.commit()

			run := repos.check()

			Expect(run.exitCode).To(Equal(1), run.output)
			Expect(run.output).To(ContainSubstring(firstDoctorSchema + ": edited, but v0.17.0 released it"))
			Expect(run.output).To(ContainSubstring("git rm -r pkg/doctor/schemas/0.13.0"))
		})
	})
})
