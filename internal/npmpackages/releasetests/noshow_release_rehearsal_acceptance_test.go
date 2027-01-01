package releasetests

import (
	"encoding/json"
	"runtime"
	"slices"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const noshowPackage = "@lousy-agents/noshow-scan"

// noshowInOrder is the order in which noshow-scan's release reaches npm: the main package last.
var noshowInOrder = []string{
	noshowPackage + "-darwin-arm64",
	noshowPackage + "-darwin-x64",
	noshowPackage + "-linux-arm64",
	noshowPackage + "-linux-x64",
	noshowPackage + "-win32-arm64",
	noshowPackage + "-win32-x64",
	noshowPackage,
}

const noshowAnswer = `{"schema_version":"1","report":{}}`

// noshowPackagesOf packs a made-up release whose program answers as given, in place of a scan. The
// program is also a command of the package, so that npm makes it executable.
func noshowPackagesOf(version, answer, exit string) string {
	GinkgoHelper()
	folder := GinkgoT().TempDir()
	for _, name := range noshowInOrder[:len(noshowInOrder)-1] {
		writePackage(folder, name, version, "packed for "+version)
	}
	writeTarball(folder, noshowPackage, version,
		packedFile{"package/package.json", `{"name":"` + noshowPackage + `","version":"` + version + `","main":"index.js","bin":{"made-up-noshow-scan":"program.sh"}}`},
		packedFile{"package/index.js", "exports.binaryPath = () => require('node:path').join(__dirname, 'program.sh');\n"},
		packedFile{"package/program.sh", "#!/bin/sh\ncat >/dev/null\necho '" + answer + "'\nexit " + exit + "\n"})
	return folder
}

func (to target) sendNoshow(packages, version, with string) scriptResult {
	GinkgoHelper()
	return to.script("send-packages.mjs", packages, version, "--with", with, "--minutes", "0.03", "--release", "noshow-scan")
}

var _ = Describe("a release of noshow-scan on a real registry on this machine (#1611)", Ordered, func() {
	var (
		to       target
		packages string
	)

	BeforeAll(func() {
		to = startLocalRegistry()
		if runtime.GOOS == "windows" {
			Skip("the made-up program is a shell script")
		}
		packages = noshowPackagesOf("1.2.3", noshowAnswer, "0")
	})

	It("lists what it would send without asking a registry", func() {
		result := to.sendNoshow(packages, "1.2.3", "nothing")

		Expect(result.exitCode).To(BeZero(), result.output)
		for _, name := range noshowInOrder {
			Expect(result.output).To(ContainSubstring("would send " + name + "@1.2.3"))
		}
		Expect(result.output).NotTo(ContainSubstring(mainPackage + "@"))
	})

	It("sends the platform packages first and the main package last, under next", func() {
		result := to.sendNoshow(packages, "1.2.3", "publish")

		Expect(result.exitCode).To(BeZero(), result.output)
		times := make([]string, 0, len(noshowInOrder))
		for _, name := range noshowInOrder {
			var published map[string]string
			Expect(json.Unmarshal([]byte(to.npm("view", name, "time", "--json")), &published)).To(Succeed())
			times = append(times, published["1.2.3"])
			Expect(to.versionTagged(name, "next")).To(Equal("1.2.3"))
		}
		Expect(times).NotTo(ContainElement(""))
		Expect(slices.IsSorted(times)).To(BeTrue(), "%v", times)
	})

	It("waits for all seven, and then moves latest on all seven", func() {
		await := to.script("await-packages.mjs", packages, "1.2.3", "--minutes", "0", "--release", "noshow-scan")
		Expect(await.exitCode).To(BeZero(), await.output)

		result := to.script("promote-packages.mjs", packages, "1.2.3", "--release", "noshow-scan")

		Expect(result.exitCode).To(BeZero(), result.output)
		for _, name := range noshowInOrder {
			Expect(to.versionTagged(name, "latest")).To(Equal("1.2.3"))
		}
	})

	It("passes the install test when the installed program answers", func() {
		result := runToEnd(to.command("./run-published.sh", "noshow-scan", "1.2.3"))

		Expect(result.exitCode).To(BeZero(), result.output)
		Expect(result.output).To(ContainSubstring("noshow-scan 1.2.3 installs and runs here"))
	})

	DescribeTable("fails the install test",
		func(version, answer, exit, says string) {
			wrong := noshowPackagesOf(version, answer, exit)
			Expect(to.sendNoshow(wrong, version, "publish").exitCode).To(BeZero())

			result := runToEnd(to.command("./run-published.sh", "noshow-scan", version))

			Expect(result.exitCode).To(Equal(1), result.output)
			Expect(result.output).To(ContainSubstring(says))
		},
		Entry("when the program fails", "1.2.4", noshowAnswer, "3", "ended with 3"),
		Entry("when it answers under another schema version", "1.2.5", `{"schema_version":"2","report":{}}`, "0", "answered"),
		Entry("when it answers with no report", "1.2.6", `{"schema_version":"1"}`, "0", "answered"),
	)

	It("names noshow-scan's own publish job when npm does not show a package in time", func() {
		hidden := noshowPackagesOf("9.9.9", noshowAnswer, "0")

		result := to.script("await-packages.mjs", hidden, "9.9.9", "--minutes", "0", "--release", "noshow-scan")

		Expect(result.exitCode).To(Equal(1), result.output)
		Expect(result.output).To(ContainSubstring("run the job noshow-npm-publish again"))
	})

	It("refuses a release that it does not know", func() {
		result := to.script("send-packages.mjs", packages, "1.2.3", "--with", "nothing", "--minutes", "0", "--release", "other")

		Expect(result.exitCode).To(Equal(2), result.output)
	})
})
