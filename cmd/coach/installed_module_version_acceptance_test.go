package main

import (
	"debug/buildinfo"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func versionPrintedBy(binary string) string {
	GinkgoHelper()
	stdout, stderr, exitCode := runCoachBinary(binary, GinkgoT().TempDir(), nil, "--version")
	Expect(exitCode).To(BeZero(), "stderr: %s", stderr)
	return string(stdout)
}

func buildInfoOf(binary string) *buildinfo.BuildInfo {
	GinkgoHelper()
	info, err := buildinfo.ReadFile(binary)
	Expect(err).NotTo(HaveOccurred())
	return info
}

var _ = Describe("coach --version after go install", func() {
	When("go install built a release of the module", func() {
		It("prints the version as a release binary does, and records it in the report", func() {
			binary := installCoachModule("v0.99.0")
			repo := newTempGitRepo()
			commitFile(repo, "a.go", "package a\n\nfunc A() {}\n")

			Expect(versionPrintedBy(binary)).To(Equal("0.99.0\n"))

			report, stderr, exitCode := runCoachBinary(binary, repo, environmentNamingNoRepository(), "codesignal", "--baseline", "--format=json")
			Expect(exitCode).To(BeZero(), "stderr: %s", stderr)
			Expect(toolVersionOf(report)).To(Equal("0.99.0"))
		})
	})

	When("a team pins coach as a Go tool", func() {
		It("prints the version, also when the team commits its vendor folder", func() {
			team := userOfCoachModule("v0.99.0")
			team.pinCoachAsTool("v0.99.0")
			team.runGo("mod", "vendor")
			team.commitEverything()

			Expect(versionPrintedBy(team.install("tool"))).To(Equal("0.99.0\n"))
		})

		It("prints dev when the team puts source of its own in place of the release", func() {
			team := userOfCoachModule("v0.99.0")
			team.pinCoachAsTool("v0.99.0")
			fork := GinkgoT().TempDir()
			copyCoachSource(fork)
			team.runGo("mod", "edit", "-replace="+coachModule+"="+fork)
			binary := team.install("tool")

			Expect(buildInfoOf(binary).Main.Version).To(Equal("v0.99.0"), "Go must have recorded the release, or this proves nothing")
			Expect(versionPrintedBy(binary)).To(Equal("dev\n"))
		})
	})

	When("go install built a commit that has no release", func() {
		It("prints the pseudo-version in full", func() {
			Expect(versionPrintedBy(installCoachModule("v0.99.1-0.20260101000000-0123456789ab"))).
				To(Equal("0.99.1-0.20260101000000-0123456789ab\n"))
		})
	})

	When("the release build set a version", func() {
		It("prints that version", func() {
			Expect(versionPrintedBy(buildCoachWithVersion("0.98.0"))).To(Equal("0.98.0\n"))
		})

		It("prints that version, not the one of the module it was built from", func() {
			binary := installCoachModule("v0.99.0", "-ldflags=-X main.version=0.98.0")

			Expect(versionPrintedBy(binary)).To(Equal("0.98.0\n"))
		})
	})

	When("coach was built from a checkout", func() {
		It("prints dev, even where Go stamps the build with the checkout's tag", func() {
			binary := buildCoachInTaggedCheckout("v0.99.0", "-buildvcs=true")

			Expect(buildInfoOf(binary).Main.Version).To(Equal("v0.99.0"), "Go must have stamped the build, or this proves nothing")
			Expect(versionPrintedBy(binary)).To(Equal("dev\n"))
		})

		It("prints dev when Go records nothing about the checkout", func() {
			Expect(versionPrintedBy(buildCoachInTaggedCheckout("v0.99.0", "-buildvcs=false"))).To(Equal("dev\n"))
		})

		It("prints dev when it was built from a list of files, for which Go records no module", func() {
			binary := buildCoachFromFiles()

			Expect(buildInfoOf(binary).Main.Version).To(BeEmpty())
			Expect(versionPrintedBy(binary)).To(Equal("dev\n"))
		})
	})
})
