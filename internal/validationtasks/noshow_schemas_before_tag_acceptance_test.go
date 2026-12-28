package validationtasks

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	notSafeToTag     = 1
	cannotTellBefore = 2
)

var _ = Describe("comparing the schemas with main just before a release is tagged (#1495)", func() {
	var (
		repos  releasedSchemaRepos
		target string
	)

	BeforeEach(func() {
		repos = newReleasedSchemaRepos()
		repos.commit()
		repos.release("v0.16.0")
		repos.write(firstNoshowSchema, `{"a": 1}`)
		repos.write("pkg/noshow/schemas/README.md", "about")
		repos.commit()
		target = repos.head()
	})

	It("passes when main still holds the schemas of the commit to tag", func() {
		run := repos.checkBeforeTag(target)

		Expect(run.exitCode).To(Equal(0), run.output)
		Expect(run.output).To(ContainSubstring("main holds every schema of commit"))
	})

	DescribeTable("fails when main changed a schema after the commit was picked, even if the clone hasn't fetched it",
		func(change func(), verb string) {
			repos.changeMainElsewhere(change)

			run := repos.checkBeforeTag(target)

			Expect(run.exitCode).To(Equal(notSafeToTag), run.output)
			Expect(run.output).To(ContainSubstring(firstNoshowSchema + ": " + verb + " on main"))
			Expect(run.output).To(ContainSubstring("pick a newer commit of main"))
			Expect(run.output).To(ContainSubstring("If the tag is already on origin"))
		},
		Entry("an edit", func() { repos.write(firstNoshowSchema, `{"a": 2}`) }, "edited"),
		Entry("a removal", func() {
			Expect(os.Remove(filepath.Join(repos.clone, firstNoshowSchema))).To(Succeed())
		}, "missing"),
		Entry("a bump that moves it to a new version", func() {
			repos.git(repos.clone, "mv", "pkg/noshow/schemas/0.12.0", "pkg/noshow/schemas/0.13.0")
		}, "missing"),
		Entry("a link in its place", func() {
			path := filepath.Join(repos.clone, firstNoshowSchema)
			Expect(os.Remove(path)).To(Succeed())
			Expect(os.Symlink("../../../../same.json", path)).To(Succeed())
		}, "edited"),
	)

	DescribeTable("passes when main moved on without touching a schema of that commit", func(change func()) {
		repos.changeMainElsewhere(change)

		run := repos.checkBeforeTag(target)

		Expect(run.exitCode).To(Equal(0), run.output)
	},
		Entry("a new schema beside it", func() { repos.write(secondNoshowSchema, `{"b": 1}`) }),
		Entry("another file", func() { repos.write("main.go", "package main") }),
		Entry("a file beside the versions' folders", func() { repos.write("pkg/noshow/schemas/README.md", "new") }),
	)

	It("passes when main changed only the mode of a schema, which leaves its text as released", func() {
		repos.changeMainElsewhere(func() {
			Expect(os.Chmod(filepath.Join(repos.clone, firstNoshowSchema), 0o755)).To(Succeed())
		})

		run := repos.checkBeforeTag(target)

		Expect(run.exitCode).To(Equal(0), run.output)
	})

	DescribeTable("finds the change whatever git is told about paths", func(setting string) {
		repos.changeMainElsewhere(func() { repos.write(firstNoshowSchema, `{"a": 2}`) })

		run := repos.beforeTagIn(repos.clone, target, setting)

		Expect(run.exitCode).To(Equal(notSafeToTag), run.output)
	},
		Entry(nil, "GIT_LITERAL_PATHSPECS=1"),
		Entry(nil, "GIT_GLOB_PATHSPECS=1"),
		Entry(nil, "GIT_NOGLOB_PATHSPECS=1"),
		Entry(nil, "GIT_ICASE_PATHSPECS=1"),
	)

	It("says nothing about uncommitted changes, since it checks the commit it is given", func() {
		repos.write(firstNoshowSchema, `{"a": 2}`)

		run := repos.checkBeforeTag(target)

		Expect(run.exitCode).To(Equal(0), run.output)
		Expect(run.output).NotTo(ContainSubstring("uncommitted"))
	})

	When("a change waits in main's merge queue, where its checks ran before this release", func() {
		bump := func() { repos.git(repos.clone, "mv", "pkg/noshow/schemas/0.12.0", "pkg/noshow/schemas/0.13.0") }

		It("fails when that change moves a schema of the commit, and says what to do before and after the push", func() {
			repos.queue("pr-7-abc", bump)

			run := repos.checkBeforeTag(target)

			Expect(run.exitCode).To(Equal(notSafeToTag), run.output)
			Expect(run.output).To(ContainSubstring("pr-7-abc"))
			Expect(run.output).To(ContainSubstring(firstNoshowSchema + ": missing"))
			Expect(run.output).To(ContainSubstring("wait until it has merged or left the queue"))
			Expect(run.output).To(ContainSubstring("take that pull request out of the queue"))
		})

		It("finds it behind another one that changes no schema", func() {
			repos.queue("pr-1-abc", func() { repos.write("main.go", "package main") })
			repos.queue("pr-7-abc", bump)
			repos.queue("pr-8-abc", func() { repos.write("main.go", "package main") })

			run := repos.checkBeforeTag(target)

			Expect(run.exitCode).To(Equal(notSafeToTag), run.output)
			Expect(run.output).To(ContainSubstring("pr-7-abc"))
			Expect(run.output).NotTo(ContainSubstring("pr-1-abc"))
		})

		It("passes when nothing in the queue touches a schema of the commit", func() {
			repos.queue("pr-1-abc", func() { repos.write(secondNoshowSchema, `{"b": 1}`) })

			run := repos.checkBeforeTag(target)

			Expect(run.exitCode).To(Equal(0), run.output)
		})

		It("passes once the change has left the queue, though the clone saw it there", func() {
			repos.queue("pr-7-abc", bump)
			Expect(repos.checkBeforeTag(target).exitCode).To(Equal(notSafeToTag))
			repos.git(repos.origin, "update-ref", "-d", mergeQueuePrefix+"pr-7-abc")

			run := repos.checkBeforeTag(target)

			Expect(run.exitCode).To(Equal(0), run.output)
		})

		DescribeTable("doesn't pass when a tool crashes while it looks at the queue", func(tool, argument, want string) {
			repos.queue("pr-7-abc", bump)

			run := repos.beforeTagIn(repos.clone, target, toolFailingOn(tool, argument)...)

			Expect(run.exitCode).To(Equal(cannotTellBefore), run.output)
			Expect(run.output).To(ContainSubstring(want))
		},
			Entry("comparing an entry", "awk", "in the merge queue", "could not be compared with pr-7-abc"),
			Entry("listing the entries", "git", "--no-merged", "merge queue could not be listed"),
		)

		It("ignores a queue entry that is on main already", func() {
			repos.git(repos.origin, "update-ref", mergeQueuePrefix+"pr-1-abc", target+"~1")

			run := repos.checkBeforeTag(target)

			Expect(run.exitCode).To(Equal(0), run.output)
		})
	})

	It("finds the change from a folder below the top of the repository", func() {
		repos.changeMainElsewhere(func() { repos.write(firstNoshowSchema, `{"a": 2}`) })

		run := repos.beforeTagIn(filepath.Join(repos.clone, "pkg", "noshow"), target)

		Expect(run.exitCode).To(Equal(notSafeToTag), run.output)
	})

	It("checks the repository it is given when git's own variables name another", func() {
		repos.changeMainElsewhere(func() { repos.write(firstNoshowSchema, `{"a": 2}`) })
		other := newReleasedSchemaRepos()
		other.commit()

		run := repos.beforeTagIn(repos.clone, target, "GIT_DIR="+filepath.Join(other.clone, ".git"))

		Expect(run.exitCode).To(Equal(notSafeToTag), run.output)
	})

	When("another release came out while this one waited", func() {
		It("fails when the commit to tag changes a schema which that release holds, though main has the same", func() {
			repos.release("v0.17.0")
			repos.write(firstNoshowSchema, `{"a": 2}`)
			repos.commit()

			run := repos.checkBeforeTag(repos.head())

			Expect(run.exitCode).To(Equal(notSafeToTag), run.output)
			Expect(run.output).To(ContainSubstring(firstNoshowSchema + ": edited, but v0.17.0 released it"))
		})

		It("checks the commit to tag, and not the one that is checked out", func() {
			repos.release("v0.17.0")
			repos.write(firstNoshowSchema, `{"a": 2}`)
			repos.commit()
			broken := repos.head()
			repos.write(firstNoshowSchema, `{"a": 1}`)
			repos.commit()

			run := repos.checkBeforeTag(broken)

			Expect(run.exitCode).To(Equal(notSafeToTag), run.output)
			Expect(run.output).To(ContainSubstring("edited, but v0.17.0 released it"))
		})
	})

	It("fails for a commit from before pkg/doctor became pkg/noshow, whose release would publish the old name", func() {
		repos.git(repos.clone, "rm", "-q", "-r", "pkg/noshow")
		repos.write("pkg/doctor/doctor.go", "package doctor")
		repos.commit()
		beforeRename := repos.head()
		repos.git(repos.clone, "mv", "pkg/doctor", "pkg/noshow")
		repos.commit()

		run := repos.beforeTagIn(filepath.Join(repos.clone, "pkg", "noshow"), beforeRename)

		Expect(run.exitCode).To(Equal(notSafeToTag), run.output)
		Expect(run.output).To(ContainSubstring("still holds pkg/doctor"))
		Expect(run.output).To(ContainSubstring("pick a newer commit of main"))
		Expect(repos.checkBeforeTag(repos.head()).exitCode).To(Equal(0))
	})

	It("fails when the commit to tag holds an older schema that no release writes", func() {
		repos.write(secondNoshowSchema, `{"b": 1}`)
		repos.commit()

		run := repos.checkBeforeTag(repos.head())

		Expect(run.exitCode).To(Equal(notSafeToTag), run.output)
		Expect(run.output).To(ContainSubstring("git rm -r pkg/noshow/schemas/0.12.0"))
	})

	When("it cannot make the comparison", func() {
		It("fails for a commit that isn't on main", func() {
			repos.git(repos.clone, "commit", "-q", "--allow-empty", "-m", "only here")

			run := repos.checkBeforeTag(repos.head())

			Expect(run.exitCode).To(Equal(cannotTellBefore), run.output)
			Expect(run.output).To(ContainSubstring("is not on origin's main"))
		})

		It("doesn't deny that a commit is on main in a clone too shallow to tell", func() {
			for range 3 {
				repos.commit()
			}
			shallow := filepath.Join(GinkgoT().TempDir(), "shallow")
			repos.git(repos.home, "clone", "-q", "--depth=1", "file://"+repos.origin, shallow)
			repos.git(shallow, "fetch", "-q", "--depth=1", "origin", target)

			run := repos.beforeTagIn(shallow, target)

			Expect(run.exitCode).To(Equal(cannotTellBefore), run.output)
			Expect(run.output).To(ContainSubstring("git fetch --unshallow"))
			Expect(run.output).NotTo(ContainSubstring("is not on origin's main"))
		})

		It("fails when a tool it needs crashes", func() {
			repos.changeMainElsewhere(func() { repos.write(firstNoshowSchema, `{"a": 2}`) })

			run := repos.beforeTagIn(repos.clone, target, awkFailingOn("on main")...)

			Expect(run.exitCode).To(Equal(cannotTellBefore), run.output)
			Expect(run.output).To(ContainSubstring("do not tag it"))
		})

		It("fails for a name that is no commit", func() {
			run := repos.checkBeforeTag("TARGET_SHA")

			Expect(run.exitCode).To(Equal(cannotTellBefore), run.output)
			Expect(run.output).To(ContainSubstring("TARGET_SHA is no commit of this repository"))
		})

		It("fails when origin's tags cannot be read, without printing the address, which can hold a token", func() {
			repos.git(repos.clone, "remote", "set-url", "origin", "file:///nowhere/s3cret-token.git")

			run := repos.checkBeforeTag(target)

			Expect(run.exitCode).To(Equal(cannotTellBefore), run.output)
			Expect(run.output).To(ContainSubstring("the release tags could not be read from origin"))
			Expect(run.output).NotTo(ContainSubstring("s3cret-token"))
		})

		It("fails when origin's main cannot be fetched, rather than compare with the copy from before", func() {
			repos.git(repos.origin, "update-ref", "-d", "refs/heads/main")

			run := repos.checkBeforeTag(target)

			Expect(run.exitCode).To(Equal(cannotTellBefore), run.output)
			Expect(run.output).To(ContainSubstring("main could not be fetched from origin"))
			Expect(run.output).NotTo(ContainSubstring("fatal:"), "git's own message can hold origin's address")
		})
	})

	It("can be run again once the tag is on origin, and then still says when main has moved away", func() {
		repos.release("v0.17.0")
		Expect(repos.checkBeforeTag(target).exitCode).To(Equal(0))
		repos.changeMainElsewhere(func() {
			repos.git(repos.clone, "mv", "pkg/noshow/schemas/0.12.0", "pkg/noshow/schemas/0.13.0")
		})

		run := repos.checkBeforeTag(target)

		Expect(run.exitCode).To(Equal(notSafeToTag), run.output)
		Expect(run.output).To(ContainSubstring(firstNoshowSchema + ": missing on main"))
	})
})
