package validationtasks

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("the commands with which the cut-release skill tags a release (#1495)", func() {
	const tag = "v0.17.0"
	var (
		repos  releasedSchemaRepos
		target string
	)

	bumpOnMain := func() {
		repos.changeMainElsewhere(func() {
			repos.git(repos.clone, "mv", "pkg/noshow/schemas/0.12.0", "pkg/noshow/schemas/0.13.0")
		})
	}

	bumpInClone := func() {
		repos.git(repos.clone, "mv", "pkg/noshow/schemas/0.12.0", "pkg/noshow/schemas/0.13.0")
		repos.commit()
	}

	BeforeEach(func() {
		repos = newReleasedSchemaRepos()
		repos.commit()
		repos.release("v0.16.0")
		repos.write(firstNoshowSchema, `{"a": 1}`)
		repos.commit()
		target = repos.head()
		repos.write("main.go", "package main")
		repos.commit()
	})

	Describe("the command that makes the tag", func() {
		cutTag := func() releasedSchemasRun {
			return repos.runBlock(shellBlock(cutReleaseSkill, "git tag -a"), tag, target)
		}

		It("tags the picked commit, not the newest, and pushes the tag when main still holds its schemas", func() {
			run := cutTag()

			Expect(run.exitCode).To(Equal(0), run.output)
			Expect(trimmed(repos.git(repos.origin, "rev-parse", tag+"^{commit}"))).To(Equal(target))
			Expect(trimmed(repos.git(repos.origin, "cat-file", "-t", tag))).To(Equal("tag"), "the tag is annotated")
		})

		DescribeTable("makes no tag, here or on origin, when the check stops the release", func(prevent func()) {
			prevent()

			run := cutTag()

			Expect(run.exitCode).NotTo(Equal(0), run.output)
			Expect(repos.git(repos.clone, "tag", "--list", tag)).To(BeEmpty())
			Expect(repos.git(repos.origin, "tag", "--list", tag)).To(BeEmpty())
		},
			Entry("because main changed a schema meanwhile", bumpOnMain),
			Entry("because the picked commit is behind a bump that the clone already has", bumpInClone),
			Entry("because main cannot be fetched", func() {
				repos.git(repos.origin, "update-ref", "-d", "refs/heads/main")
			}),
		)
	})

	When("the tag was made but its push failed", func() {
		pushAgain := func() releasedSchemasRun {
			return repos.runBlock(shellBlock(tagHandoffPage, "git push"), tag, target)
		}
		whoseTag := func() releasedSchemasRun {
			return repos.runBlock(shellBlock(tagHandoffPage, "git ls-remote"), tag, target)
		}

		BeforeEach(func() {
			hook := filepath.Join(repos.origin, "hooks", "pre-receive")
			Expect(os.WriteFile(hook, []byte("#!/bin/sh\nexit 1\n"), 0o755)).To(Succeed())
			Expect(repos.runBlock(shellBlock(cutReleaseSkill, "git tag -a"), tag, target).exitCode).NotTo(Equal(0))
			Expect(os.Remove(hook)).To(Succeed())
			Expect(trimmed(repos.git(repos.clone, "tag", "--list", tag))).To(Equal(tag))
		})

		It("pushes it when main still holds the schemas", func() {
			run := pushAgain()

			Expect(run.exitCode).To(Equal(0), run.output)
			Expect(trimmed(repos.git(repos.origin, "rev-parse", tag+"^{commit}"))).To(Equal(target))
		})

		DescribeTable("checks the tagged commit again in the same command, so a change meanwhile stops the push", func(change func()) {
			change()

			run := pushAgain()

			Expect(run.exitCode).NotTo(Equal(0), run.output)
			Expect(repos.git(repos.origin, "tag", "--list", tag)).To(BeEmpty())
		},
			Entry("one that the clone hasn't fetched", bumpOnMain),
			Entry("one that the clone already has", bumpInClone),
		)

		It("shows one ID when origin has no such tag, and the same ID twice when the push went through after all", func() {
			ours := trimmed(repos.git(repos.clone, "rev-parse", "refs/tags/"+tag))

			before := whoseTag()

			Expect(before.exitCode).To(Equal(0), before.output)
			Expect(trimmed(before.output)).To(Equal(ours))
			repos.git(repos.clone, "push", "-q", "origin", "refs/tags/"+tag)

			after := whoseTag()

			Expect(after.exitCode).To(Equal(0), after.output)
			Expect(after.output).To(Equal(ours + "\trefs/tags/" + tag + "\n" + ours + "\n"))
		})

		It("shows another ID when someone else released that version, and not noshow's own tag of that number", func() {
			repos.git(repos.origin, "tag", tag, "main")
			repos.git(repos.origin, "tag", "pkg/noshow/"+tag, "main")
			theirs := trimmed(repos.git(repos.origin, "rev-parse", "main"))

			run := whoseTag()

			Expect(run.exitCode).To(Equal(0), run.output)
			Expect(run.output).To(HavePrefix(theirs + "\trefs/tags/" + tag + "\n"))
			Expect(run.output).NotTo(ContainSubstring("pkg/noshow"))
		})

		It("fails when origin cannot be reached, so that nothing is taken for an answer", func() {
			repos.git(repos.clone, "remote", "set-url", "origin", "file:///nowhere.git")

			Expect(whoseTag().exitCode).NotTo(Equal(0))
		})
	})
})
