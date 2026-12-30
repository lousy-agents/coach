package releasetests

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func movedToLatest(version string) func(string) string {
	return func(name string) string { return "tag " + name + "@" + version + " as latest" }
}

func movedToPreRelease(version string) func(string) string {
	return func(name string) string { return "tag " + name + "@" + version + " as pre-release" }
}

func publishAll(registry *fakeNpmRegistry, packages, version string) {
	GinkgoHelper()
	for _, name := range inOrder {
		registry.publish(name, version, integrityOf(packages, name, version))
	}
}

var _ = Describe("waiting until npm shows a release", func() {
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

	It("ends once all six packages are public with the content that was packed", func() {
		publishAll(registry, packages, "1.2.3")

		result := to.await(packages, "1.2.3", "0")

		Expect(result.exitCode).To(BeZero(), result.output)
	})

	It("fails when the time is over, and names each package that still needs approval", func() {
		Expect(to.send(packages, "1.2.3", "stage").exitCode).To(BeZero())
		registry.approve(inOrder[0], "1.2.3")

		result := to.await(packages, "1.2.3", "0")

		Expect(result.exitCode).To(Equal(1))
		Expect(result.output).NotTo(ContainSubstring(inOrder[0] + "@"))
		for _, name := range inOrder[1:] {
			Expect(result.output).To(ContainSubstring(name + "@1.2.3\n"))
		}
	})

	It("keeps looking until the last approval", func() {
		publishAll(registry, packages, "1.2.3")
		registry.mutex.Lock()
		delete(registry.published, mainPackage)
		registry.mutex.Unlock()
		waiting := to.command("node", scripts+"await-packages.mjs", "--packages", packages, "--tag", "v1.2.3", "--registry", to.url, "--minutes", "1")
		output, err := waiting.StderrPipe()
		Expect(err).NotTo(HaveOccurred())
		Expect(waiting.Start()).To(Succeed())
		first := make([]byte, 64)
		_, err = output.Read(first)
		Expect(err).NotTo(HaveOccurred())

		registry.publish(mainPackage, "1.2.3", integrityOf(packages, mainPackage, "1.2.3"))

		Expect(waiting.Wait()).To(Succeed())
	})

	DescribeTable("looks again when the registry has trouble, because that says nothing about the approval",
		func(status int) {
			publishAll(registry, packages, "1.2.3")
			registry.troubles = []int{status}

			result := to.await(packages, "1.2.3", "0.03")

			Expect(result.exitCode).To(BeZero(), result.output)
			Expect(result.output).To(MatchRegexp(`trouble at the last look: http://127\.0\.0\.1:\d+/@lousy-agents%2f[a-z0-9-]+ answered ` + strconv.Itoa(status) + `|gave no answer`))
		},
		Entry("a failure of the service", http.StatusServiceUnavailable),
		Entry("too many requests", http.StatusTooManyRequests),
		Entry("an answer that is not JSON", http.StatusOK),
	)

	It("says which address gave no answer, and why, when the time is over", func() {
		closed := httptest.NewServer(nil)
		closed.Close()

		result := targetAt(closed.URL+"/", "a-token").await(packages, "1.2.3", "0.03")

		Expect(result.exitCode).To(Equal(1))
		Expect(result.output).To(ContainSubstring(closed.URL + "/@lousy-agents%2fcoach"))
		Expect(result.output).To(ContainSubstring("ECONNREFUSED"))
		Expect(result.output).To(ContainSubstring("run the job npm-stage again"))
	})

	It("fails at once when the registry refuses to answer", func() {
		registry.troubles = []int{http.StatusForbidden}

		result := to.await(packages, "1.2.3", "5")

		Expect(result.exitCode).To(Equal(1))
		Expect(result.output).To(ContainSubstring("answered 403"))
	})

	It("fails at once when npm shows a package with other content", func() {
		publishAll(registry, packages, "1.2.3")
		registry.publish(inOrder[2], "1.2.3", "sha512-something-else")

		result := to.await(packages, "1.2.3", "5")

		Expect(result.exitCode).To(Equal(1))
		Expect(result.output).To(ContainSubstring(inOrder[2] + "@1.2.3 is public with other content"))
	})
})

var _ = Describe("moving latest to a release on npm", func() {
	var (
		registry *fakeNpmRegistry
		to       target
		packages string
	)

	BeforeEach(func() {
		registry = startFakeNpmRegistry()
		to = targetAt(registry.url, "a-token")
		packages = packagesOf("1.2.3")
		publishAll(registry, packages, "1.2.3")
		for _, name := range inOrder {
			registry.setTag(name, "latest", "1.2.2")
		}
	})

	It("moves the platform packages, then the main package", func() {
		result := to.promote(packages, "1.2.3")

		Expect(result.exitCode).To(BeZero(), result.output)
		Expect(registry.recorded()).To(Equal(each(movedToLatest("1.2.3"))))
	})

	It("finishes a move that stopped part of the way", func() {
		for _, name := range inOrder[:3] {
			registry.setTag(name, "latest", "1.2.3")
		}

		result := to.promote(packages, "1.2.3")

		Expect(result.exitCode).To(BeZero(), result.output)
		Expect(registry.recorded()).To(Equal(each(movedToLatest("1.2.3"))[3:]))
	})

	It("moves the tag pre-release, and never latest, for a pre-release", func() {
		preRelease := packagesOf("2.0.0-rc.1")
		publishAll(registry, preRelease, "2.0.0-rc.1")

		result := to.promote(preRelease, "2.0.0-rc.1")

		Expect(result.exitCode).To(BeZero(), result.output)
		Expect(registry.recorded()).To(Equal(each(movedToPreRelease("2.0.0-rc.1"))))
	})

	DescribeTable("moves nothing when latest is a later release, which a rerun for an old tag must not take back",
		func(latest string) {
			registry.setTag(mainPackage, "latest", latest)

			result := to.promote(packages, "1.2.3")

			Expect(result.exitCode).To(BeZero(), result.output)
			Expect(result.output).To(ContainSubstring("latest stays at " + latest))
			Expect(registry.recorded()).To(BeEmpty())
		},
		Entry("a patch", "1.2.10"),
		Entry("a minor version", "1.10.0"),
		Entry("a major version", "10.0.0"),
	)

	DescribeTable("moves latest off a version that no release gave it",
		func(latest string) {
			registry.setTag(mainPackage, "latest", latest)

			result := to.promote(packages, "1.2.3")

			Expect(result.exitCode).To(BeZero(), result.output)
			Expect(registry.recorded()).To(Equal(each(movedToLatest("1.2.3"))))
		},
		Entry("the placeholder that npm publishes when a new package is first staged", "0.0.0-stage"),
		Entry("a pre-release that was the first version, though its number is later", "2.0.0-rc.1"),
	)

	It("moves latest when no version has it", func() {
		registry.mutex.Lock()
		registry.tags[mainPackage] = map[string]string{"next": "1.2.3"}
		registry.mutex.Unlock()

		result := to.promote(packages, "1.2.3")

		Expect(result.exitCode).To(BeZero(), result.output)
		Expect(registry.recorded()).To(Equal(each(movedToLatest("1.2.3"))))
	})

	It("reads the tags where npm writes them, because the package's document can be older", func() {
		registry.setTag(mainPackage, "latest", "1.10.0")
		registry.staleTags = map[string]string{"latest": "1.2.2"}

		result := to.promote(packages, "1.2.3")

		Expect(result.output).To(ContainSubstring("latest stays at 1.10.0"))
		Expect(registry.recorded()).To(BeEmpty())
	})

	It("moves nothing when npm's settings lead to another registry than the one that was named", func() {
		settings := "registry=" + registry.url + "\n@lousy-agents:registry=http://127.0.0.1:9/\n"
		Expect(os.WriteFile(filepath.Join(to.home, ".npmrc"), []byte(settings), 0o644)).To(Succeed())

		result := to.promote(packages, "1.2.3")

		Expect(result.exitCode).To(Equal(1))
		Expect(result.output).To(ContainSubstring("npm would use http://127.0.0.1:9/"))
		Expect(registry.recorded()).To(BeEmpty())
	})

	It("moves nothing while one package is not public", func() {
		registry.mutex.Lock()
		delete(registry.published, inOrder[4])
		registry.mutex.Unlock()

		result := to.promote(packages, "1.2.3")

		Expect(result.exitCode).To(Equal(1))
		Expect(result.output).To(ContainSubstring(inOrder[4] + "@1.2.3 is not public"))
		Expect(registry.recorded()).To(BeEmpty())
	})
})
