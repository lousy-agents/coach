package validationtasks

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	releasedSchemaChanged = 1
	releasesUnreadable    = 2
)

var _ = Describe("keeping doctor's released report schemas unedited (#1464)", func() {
	var repos releasedSchemaRepos

	BeforeEach(func() {
		repos = newReleasedSchemaRepos()
	})

	When("a release holds a schema", func() {
		BeforeEach(func() {
			repos.releaseSchema("v0.17.0", firstDoctorSchema, `{"a": 1}`)
		})

		DescribeTable("fails when the commit changes it, naming the release and saying to add a new spec_version",
			func(change func(), verb string) {
				change()
				repos.commit()

				run := repos.check()

				Expect(run.exitCode).To(Equal(releasedSchemaChanged), run.output)
				Expect(run.output).To(ContainSubstring(firstDoctorSchema + ": " + verb + ", but v0.17.0 released it"))
				Expect(run.output).To(ContainSubstring("add a schema for a new spec_version instead"))
			},
			Entry("an edit", func() { repos.write(firstDoctorSchema, `{"a": 2}`) }, "edited"),
			Entry("a change of whitespace alone", func() { repos.write(firstDoctorSchema, `{"a": 1}`+"\n") }, "edited"),
			Entry("a removal", func() {
				Expect(os.Remove(filepath.Join(repos.clone, firstDoctorSchema))).To(Succeed())
			}, "missing"),
			Entry("a move to another version's folder", func() {
				Expect(os.Remove(filepath.Join(repos.clone, firstDoctorSchema))).To(Succeed())
				repos.write(secondDoctorSchema, `{"a": 1}`)
			}, "missing"),
			Entry("a link to a file with the same content", func() {
				path := filepath.Join(repos.clone, firstDoctorSchema)
				repos.write("same.json", `{"a": 1}`)
				Expect(os.Remove(path)).To(Succeed())
				Expect(os.Symlink("../../../../same.json", path)).To(Succeed())
			}, "edited"),
		)

		It("still fails for an edit when a newer release no longer holds the schema", func() {
			Expect(os.Remove(filepath.Join(repos.clone, firstDoctorSchema))).To(Succeed())
			repos.releaseSchema("v0.18.0", secondDoctorSchema, `{"b": 1}`)
			repos.write(firstDoctorSchema, `{"a": 2}`)
			repos.commit()

			run := repos.check()

			Expect(run.exitCode).To(Equal(releasedSchemaChanged), run.output)
			Expect(run.output).To(ContainSubstring(firstDoctorSchema))
		})

		It("holds the schema to the first release that has it, in version order, when a later one differs", func() {
			repos.releaseSchema("v0.100.0", firstDoctorSchema, `{"a": 2}`)

			run := repos.check()

			Expect(run.exitCode).To(Equal(releasedSchemaChanged), run.output)
			Expect(run.output).To(ContainSubstring("edited, but v0.17.0 released it"))
		})

		It("passes once the first release's content is back, although a later release differs", func() {
			repos.releaseSchema("v0.18.0", firstDoctorSchema, `{"a": 2}`)
			repos.write(firstDoctorSchema, `{"a": 1}`)
			repos.commit()

			run := repos.check()

			Expect(run.exitCode).To(Equal(0), run.output)
		})

		It("holds the schema to a release of the main module before one of doctor's own module", func() {
			repos.releaseSchema("pkg/doctor/v0.1.0", firstDoctorSchema, `{"a": 2}`)

			run := repos.check()

			Expect(run.exitCode).To(Equal(releasedSchemaChanged), run.output)
			Expect(run.output).To(ContainSubstring("edited, but v0.17.0 released it"))
		})

		It("tells a branch older than the release to merge main, since it removed nothing", func() {
			repos.git(repos.clone, "checkout", "-q", "--orphan", "older")
			repos.git(repos.clone, "rm", "-rfq", ".")
			repos.git(repos.clone, "commit", "-q", "--allow-empty", "-m", "older")

			run := repos.check()

			Expect(run.exitCode).To(Equal(releasedSchemaChanged), run.output)
			Expect(run.output).To(ContainSubstring("If this commit is older than that release, merge main instead"))
		})

		It("leaves the clone as it was when git's own variables name it, as they do in a hook of a linked worktree", func() {
			repos.commit()
			worktree := filepath.Join(GinkgoT().TempDir(), "worktree")
			repos.git(repos.clone, "worktree", "add", "-q", worktree)
			gitDir := trimmed(repos.git(worktree, "rev-parse", "--absolute-git-dir"))
			config := repos.git(repos.clone, "config", "--local", "--list")

			run := repos.checkIn(worktree, "GIT_DIR="+gitDir, "GIT_WORK_TREE="+worktree)

			Expect(run.exitCode).To(Equal(0), run.output)
			Expect(trimmed(repos.git(repos.clone, "rev-parse", "--is-shallow-repository"))).To(Equal("false"))
			Expect(repos.git(repos.clone, "tag")).To(BeEmpty())
			Expect(repos.git(repos.clone, "config", "--local", "--list")).To(Equal(config))
		})

		It("reads the releases where git makes SHA-256 repositories by default", func() {
			run := repos.check("GIT_DEFAULT_HASH=sha256")

			Expect(run.exitCode).To(Equal(0), run.output)
		})

		It("passes when the commit adds a schema for a new spec_version, and says what it compared", func() {
			repos.write(secondDoctorSchema, `{"b": 1}`)
			repos.commit()

			run := repos.check()

			Expect(run.exitCode).To(Equal(0), run.output)
			Expect(run.output).To(ContainSubstring("1 released schema is unchanged"))
			Expect(run.output).To(ContainSubstring(firstDoctorSchema + " (v0.17.0)"))
		})

		It("lets a schema that no release holds change and go", func() {
			repos.write(secondDoctorSchema, `{"b": 1}`)
			repos.commit()
			repos.write(secondDoctorSchema, `{"b": 2}`)
			repos.commit()
			Expect(repos.check().exitCode).To(Equal(0))
			Expect(os.Remove(filepath.Join(repos.clone, secondDoctorSchema))).To(Succeed())
			repos.commit()

			run := repos.check()

			Expect(run.exitCode).To(Equal(0), run.output)
		})

		It("finds an edit from a shallow clone without tags, as CI's checkout is", func() {
			repos.write(firstDoctorSchema, `{"a": 2}`)
			repos.commit()
			shallow := filepath.Join(GinkgoT().TempDir(), "shallow")
			repos.git(repos.home, "clone", "-q", "--depth=1", "--no-tags", "file://"+repos.origin, shallow)

			run := repos.checkIn(shallow)

			Expect(run.exitCode).To(Equal(releasedSchemaChanged), run.output)
			Expect(repos.git(shallow, "tag")).To(BeEmpty(), "the check brings no tag into the clone")
			Expect(filepath.Join(shallow, ".git", "FETCH_HEAD")).NotTo(BeAnExistingFile())
		})

		It("says that an edit which is not committed yet was not checked", func() {
			repos.write(firstDoctorSchema, `{"a": 2}`)

			run := repos.check()

			Expect(run.exitCode).To(Equal(0), run.output)
			Expect(run.output).To(ContainSubstring("uncommitted changes under pkg/doctor/schemas were not checked"))
		})
	})

	It("holds a schema to the pre-release that has it when the final release differs", func() {
		repos.releaseSchema("v0.17.0-rc.1", firstDoctorSchema, `{"a": 1}`)
		repos.releaseSchema("v0.17.0", firstDoctorSchema, `{"a": 2}`)

		run := repos.check()

		Expect(run.exitCode).To(Equal(releasedSchemaChanged), run.output)
		Expect(run.output).To(ContainSubstring("edited, but v0.17.0-rc.1 released it"))
	})

	DescribeTable("holds every file in a version's folder, and none beside the folders", func(path string, want int) {
		repos.releaseSchema("v0.17.0", path, "a")
		repos.write(path, "b")
		repos.commit()

		run := repos.check()

		Expect(run.exitCode).To(Equal(want), run.output)
	},
		Entry("another file in the folder", "pkg/doctor/schemas/0.12.0/notes.md", releasedSchemaChanged),
		Entry("a file name that git prints in quotes", "pkg/doctor/schemas/0.12.0/é.json", releasedSchemaChanged),
		Entry("a file directly in schemas", "pkg/doctor/schemas/README.md", 0),
	)

	DescribeTable("counts as a release every tag shaped like a version of a module that holds doctor",
		func(tag string) {
			repos.releaseSchema(tag, firstDoctorSchema, `{"a": 1}`)
			repos.write(firstDoctorSchema, `{"a": 2}`)
			repos.commit()

			run := repos.check()

			Expect(run.exitCode).To(Equal(releasedSchemaChanged), run.output)
			Expect(run.output).To(ContainSubstring(tag + " released it"))
		},
		Entry("a pre-release", "v0.17.0-rc.1"),
		Entry("a version of doctor's own module, once it has one", "pkg/doctor/v0.1.0"),
	)

	DescribeTable("does not count any other tag as a release", func(tag string) {
		repos.commit()
		repos.release("v0.16.0")
		repos.releaseSchema(tag, firstDoctorSchema, `{"a": 1}`)
		repos.write(firstDoctorSchema, `{"a": 2}`)
		repos.commit()

		run := repos.check()

		Expect(run.exitCode).To(Equal(0), run.output)
	},
		Entry("a tag that is no full version", "v0.17"),
		Entry("a version with text after it", "v0.17.0_draft"),
		Entry("another module's version", "eval/v0.17.0"),
	)

	When("no release holds a schema yet", func() {
		It("passes, and says plainly that it had nothing to compare", func() {
			repos.commit()
			repos.release("v0.16.0")
			repos.write(firstDoctorSchema, `{"a": 1}`)
			repos.commit()

			run := repos.check()

			Expect(run.exitCode).To(Equal(0), run.output)
			Expect(run.output).To(ContainSubstring("nothing to compare: none of the 1 release tags on origin (newest v0.16.0) holds a file"))
		})
	})

	When("it cannot see the releases", func() {
		BeforeEach(func() {
			repos.write(firstDoctorSchema, `{"a": 1}`)
			repos.commit()
		})

		It("fails when origin has no release tag, as a fork without tags has none", func() {
			run := repos.check()

			Expect(run.exitCode).To(Equal(releasesUnreadable), run.output)
			Expect(run.output).To(ContainSubstring("origin has no release tag, so nothing was checked"))
		})

		It("fails when origin lists its tags but cannot send them, without printing the address", func() {
			repos.release("v0.17.0")
			repos.dropCommittedTree()

			run := repos.check()

			Expect(run.exitCode).To(Equal(releasesUnreadable), run.output)
			Expect(run.output).To(ContainSubstring("the release tags could not be fetched from origin, so nothing was checked"))
			Expect(run.output).NotTo(ContainSubstring(repos.origin))
		})

		It("fails when a release tag names no commit, and says which tag", func() {
			blob := trimmed(repos.git(repos.clone, "rev-parse", "HEAD:"+firstDoctorSchema))
			repos.git(repos.clone, "push", "-q", "origin", blob+":refs/tags/v0.17.0")

			run := repos.check()

			Expect(run.exitCode).To(Equal(releasesUnreadable), run.output)
			Expect(run.output).To(ContainSubstring("release tag v0.17.0 holds no folder that can be listed, so nothing was checked"))
		})

		It("fails when origin cannot be read, without printing the address, which can hold a token", func() {
			repos.git(repos.clone, "remote", "set-url", "origin", "file:///nowhere/s3cret-token.git")

			run := repos.check()

			Expect(run.exitCode).To(Equal(releasesUnreadable), run.output)
			Expect(run.output).To(ContainSubstring("the release tags could not be read from origin, so nothing was checked"))
			Expect(run.output).NotTo(ContainSubstring("s3cret-token"))
		})
	})
})
