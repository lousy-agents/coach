package releasetests

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func stagedAsNext(version string) func(string) string {
	return func(name string) string { return "stage " + name + "@" + version + " as next" }
}

var _ = Describe("sending a release to npm", func() {
	var (
		registry *fakeNpmRegistry
		to       target
		packages string
	)

	BeforeEach(func() {
		registry = startFakeNpmRegistry()
		to = targetAt(registry.url, "a-token")
		packages = packagesOf("1.2.3")
	})

	It("stages the platform packages, then the main package, under the tag next", func() {
		result := to.send(packages, "1.2.3", "stage")

		Expect(result.exitCode).To(BeZero(), result.output)
		Expect(registry.recorded()).To(Equal(each(stagedAsNext("1.2.3"))))
	})

	It("lists what it would send in a dry run, and needs no registry for that", func() {
		result := targetAt("http://127.0.0.1:9/", "a-token").send(packages, "1.2.3", "nothing")

		Expect(result.exitCode).To(BeZero(), result.output)
		Expect(result.output).To(Equal(strings.Join(each(func(name string) string { return "would send " + name + "@1.2.3\n" }), "")))
	})

	It("shows the shasum of all six in the run's summary, for the maintainer to compare before the approval", func() {
		Expect(to.send(packages, "1.2.3", "stage").exitCode).To(BeZero())

		summary, err := os.ReadFile(to.summaryFile())

		Expect(err).NotTo(HaveOccurred())
		for _, name := range inOrder {
			Expect(string(summary)).To(ContainSubstring("| " + name + "@1.2.3 | sent by this run | " + shasumOf(packages, name, "1.2.3") + " | " + integrityOf(packages, name, "1.2.3") + " |\n"))
		}
	})

	It("says of a package that someone else staged that nothing compared it", func() {
		foreign := packagesOf("1.2.3")
		writePackage(foreign, inOrder[3], "1.2.3", "not from this release")
		put(registry.staged, inOrder[3], "1.2.3", integrityOf(foreign, inOrder[3], "1.2.3"))

		result := to.send(packages, "1.2.3", "stage")

		Expect(result.exitCode).To(BeZero(), result.output)
		Expect(result.output).To(ContainSubstring("| " + inOrder[3] + "@1.2.3 | staged already, and NOT compared with the package here | " + shasumOf(packages, inOrder[3], "1.2.3")))
	})

	It("stages nothing when provenance is required and npm can't make it", func() {
		sending := to.command("node", scripts+"send-packages.mjs", "--packages", packages, "--tag", "v1.2.3", "--registry", to.url, "--with", "stage")
		sending.Env = append(sending.Env, "NPM_CONFIG_PROVENANCE=true")

		result := runToEnd(sending)

		Expect(result.exitCode).To(Equal(1))
		Expect(result.output).To(ContainSubstring("provenance"))
		Expect(registry.recorded()).To(BeEmpty())
	})

	When("an earlier run stopped part of the way", func() {
		It("skips a version that is public with the same content, and stages the rest", func() {
			registry.publish(inOrder[0], "1.2.3", integrityOf(packages, inOrder[0], "1.2.3"))

			result := to.send(packages, "1.2.3", "stage")

			Expect(result.exitCode).To(BeZero(), result.output)
			Expect(registry.recorded()).To(Equal(each(stagedAsNext("1.2.3"))[1:]))
		})

		DescribeTable("goes past a version that is staged already, whatever code npm gives with it, and stages the rest",
			func(status int, reason string) {
				registry.stagedAnswer = refusal{status, reason}
				registry.refused = inOrder[3]
				Expect(to.send(packages, "1.2.3", "stage").exitCode).To(Equal(1))
				registry.refused = ""

				result := to.send(packages, "1.2.3", "stage")

				Expect(result.exitCode).To(BeZero(), result.output)
				Expect(result.output).To(ContainSubstring(reason), "npm's own words")
				Expect(registry.recorded()).To(Equal(each(stagedAsNext("1.2.3"))))
			},
			Entry("a conflict", http.StatusConflict, "this version is already staged"),
			Entry("a refusal", http.StatusForbidden, "Version 1.2.3 has already been staged"),
			Entry("the words for a public version", http.StatusForbidden, "You cannot publish over the previously published versions: 1.2.3."),
			Entry("a version that exists", http.StatusBadRequest, "version already exists"),
		)
	})

	When("npm writes its provenance notice before each answer", func() {
		// npm's own words, from libnpmpublish. npm writes them once the statement is public, before it sends the package.
		const notice = "npm notice publish Provenance statement published to transparency log: https://search.sigstore.dev/?logIndex=1"

		sendAfter := func(line string) scriptResult {
			sending := to.command("node", scripts+"send-packages.mjs", "--packages", packages, "--tag", "v1.2.3", "--registry", to.url, "--with", "stage")
			sending.Env = append(sending.Env, "PATH="+npmThatFirstWrites(line, "stage")+string(os.PathListSeparator)+os.Getenv("PATH"))
			return runToEnd(sending)
		}

		It("still goes past the versions that are staged already, and stages the rest", func() {
			registry.stagedAnswer = refusal{http.StatusConflict, "this version is already staged"}
			registry.refused = inOrder[3]
			Expect(sendAfter(notice).exitCode).To(Equal(1))
			registry.refused = ""

			result := sendAfter(notice)

			Expect(result.output).To(ContainSubstring(notice))
			Expect(result.exitCode).To(BeZero(), result.output)
			Expect(registry.recorded()).To(Equal(each(stagedAsNext("1.2.3"))))
		})

		It("takes no words outside npm's error for a staged version", func() {
			registry.refused = inOrder[1]
			registry.refusal = refusal{http.StatusConflict, "Failed to save packument"}

			result := sendAfter("npm notice this version is already staged")

			Expect(result.exitCode).To(Equal(1))
			Expect(result.output).To(ContainSubstring("npm refused " + inOrder[1] + "@1.2.3"))
		})
	})

	When("npm refuses a platform package for any other reason", func() {
		DescribeTable("stops there, names the package with npm's own words, and never sends the main package",
			func(status int, reason string) {
				registry.refused = inOrder[1]
				registry.refusal = refusal{status, reason}

				result := to.send(packages, "1.2.3", "stage")

				Expect(result.exitCode).To(Equal(1))
				Expect(result.output).To(ContainSubstring("npm refused " + inOrder[1] + "@1.2.3"))
				Expect(result.output).To(ContainSubstring(reason))
				Expect(result.output).To(ContainSubstring("| " + mainPackage + "@1.2.3 | not sent |"))
				Expect(registry.recorded()).To(Equal(each(stagedAsNext("1.2.3"))[:1]))
			},
			Entry("no permission", http.StatusUnauthorized, "this workflow may not stage the package"),
			Entry("a conflict that is not about a staged version", http.StatusConflict, "Failed to save packument"),
			Entry("an entry in the public signature log, which npm writes before it stages the package",
				http.StatusConflict, "TLOG_CREATE_ENTRY_ERROR error creating tlog entry - (409) an equivalent entry already exists in the transparency log with UUID 24296fb2"),
			Entry("the same without npm's code",
				http.StatusConflict, "an equivalent entry already exists in the transparency log with UUID 24296fb2"),
		)
	})

	When("the same version is public with other content", func() {
		It("sends nothing, because the version can never hold these packages", func() {
			registry.publish(mainPackage, "1.2.3", "sha512-something-else")

			result := to.send(packages, "1.2.3", "stage")

			Expect(result.exitCode).To(Equal(1))
			Expect(result.output).To(ContainSubstring(mainPackage + "@1.2.3 is public with other content"))
			Expect(registry.recorded()).To(BeEmpty())
		})
	})

	When("npm's settings lead to another registry than the one that was named", func() {
		DescribeTable("sends nothing",
			func(settings string) {
				Expect(os.WriteFile(filepath.Join(to.home, ".npmrc"), []byte(strings.ReplaceAll(settings, "NAMED", registry.url)), 0o644)).To(Succeed())

				result := to.send(packages, "1.2.3", "stage")

				Expect(result.exitCode).To(Equal(1))
				Expect(result.output).To(ContainSubstring("npm would use http://127.0.0.1:9/"))
				Expect(registry.recorded()).To(BeEmpty())
			},
			Entry("for every package", "registry=http://127.0.0.1:9/\n"),
			Entry("for coach's scope", "registry=NAMED\n@lousy-agents:registry=http://127.0.0.1:9/\n"),
		)
	})

	When("a package of the set is missing", func() {
		It("sends nothing", func() {
			Expect(os.Remove(tarballOf(packages, inOrder[4], "1.2.3"))).To(Succeed())

			result := to.send(packages, "1.2.3", "stage")

			Expect(result.exitCode).To(Equal(1))
			Expect(result.output).To(ContainSubstring("lousy-agents-coach-win32-x64-1.2.3.tgz"))
			Expect(registry.recorded()).To(BeEmpty())
		})
	})
})
