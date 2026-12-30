package releasetests

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func startLocalRegistry() target {
	GinkgoHelper()
	command := exec.Command("node", "../installtests/serve-registry.mjs", GinkgoT().TempDir())
	keepOpen, err := command.StdinPipe()
	Expect(err).NotTo(HaveOccurred())
	stdout, err := command.StdoutPipe()
	Expect(err).NotTo(HaveOccurred())
	Expect(command.Start()).To(Succeed())
	DeferCleanup(func() {
		_ = keepOpen.Close()
		_ = command.Wait()
	})
	var address struct{ URL, Token string }
	Expect(json.NewDecoder(stdout).Decode(&address)).To(Succeed())
	Expect(address.URL).To(HavePrefix("http://127.0.0.1:"))
	return targetAt(address.URL, address.Token)
}

func (to target) npm(arguments ...string) string {
	GinkgoHelper()
	result := runToEnd(to.command("npm", arguments...))
	Expect(result.exitCode).To(BeZero(), result.output)
	return strings.TrimSpace(result.output)
}

func (to target) versionTagged(name, tag string) string {
	GinkgoHelper()
	return to.npm("view", name+"@"+tag, "version")
}

var _ = Describe("a release on a real registry on this machine", Ordered, func() {
	var (
		to           target
		older, newer string
	)

	BeforeAll(func() {
		to = startLocalRegistry()
		older, newer = packagesOf("1.2.3"), packagesOf("1.2.4")
		Expect(to.send(older, "1.2.3", "publish").exitCode).To(BeZero())
		Expect(to.promote(older, "1.2.3").exitCode).To(BeZero())
	})

	It("sends the platform packages first, and the main package last", func() {
		times := make([]string, 0, len(inOrder))
		for _, name := range inOrder {
			var published map[string]string
			Expect(json.Unmarshal([]byte(to.npm("view", name, "time", "--json")), &published)).To(Succeed())
			times = append(times, published["1.2.3"])
		}

		Expect(times).NotTo(ContainElement(""))
		Expect(slices.IsSorted(times)).To(BeTrue(), "%v", times)
	})

	It("finishes after a stop at three packages, and skips those three", func() {
		for _, name := range inOrder[:3] {
			to.npm("publish", tarballOf(newer, name, "1.2.4"), "--tag", "next")
		}

		result := to.send(newer, "1.2.4", "publish")

		Expect(result.exitCode).To(BeZero(), result.output)
		Expect(strings.Count(result.output, " | public already, with the same content | ")).To(Equal(3))
		Expect(strings.Count(result.output, " | published by this run | ")).To(Equal(3))
		Expect(to.await(newer, "1.2.4", "0").exitCode).To(BeZero())
	})

	It("moves next alone, so a plain install still gets the old version", func() {
		for _, name := range inOrder {
			Expect(to.versionTagged(name, "next")).To(Equal("1.2.4"))
			Expect(to.versionTagged(name, "latest")).To(Equal("1.2.3"))
		}
	})

	It("fails the install test when a version does not start coach", func() {
		result := runToEnd(to.command("./run-published.sh", "1.2.4"))

		Expect(result.exitCode).NotTo(BeZero(), "these packages have no command")
	})

	It("passes the install test when the version that was asked for reports itself, though next is a later one", func() {
		for _, version := range []string{"1.2.5", "1.2.6"} {
			working := packagesOf(version)
			writeWorkingCoach(working, version, version)
			Expect(to.send(working, version, "publish").exitCode).To(BeZero())
		}

		result := runToEnd(to.command("./run-published.sh", "1.2.5"))

		Expect(result.exitCode).To(BeZero(), result.output)
	})

	It("downloads the packages in the install test, and leaves the machine's npm cache alone", func() {
		machine := target{url: to.url, home: GinkgoT().TempDir()}
		Expect(os.Link(filepath.Join(to.home, ".npmrc"), filepath.Join(machine.home, ".npmrc"))).To(Succeed())

		result := runToEnd(machine.command("./run-published.sh", "1.2.5"))

		Expect(result.exitCode).To(BeZero(), result.output)
		Expect(filepath.Join(machine.home, ".npm")).NotTo(BeAnExistingFile())
	})

	It("fails the install test when coach reports another version", func() {
		wrong := packagesOf("1.2.7")
		writeWorkingCoach(wrong, "1.2.7", "1.2.6")
		Expect(to.send(wrong, "1.2.7", "publish").exitCode).To(BeZero())

		result := runToEnd(to.command("./run-published.sh", "1.2.7"))

		Expect(result.exitCode).To(Equal(1))
		Expect(result.output).To(ContainSubstring("printed '1.2.6', not '1.2.7'"))
	})

	It("refuses a second publish of a version by itself", func() {
		changed := packagesOf("1.2.4")
		writePackage(changed, mainPackage, "1.2.4", "changed after the release")

		result := runToEnd(to.command("npm", "publish", tarballOf(changed, mainPackage, "1.2.4"), "--tag", "next", "--force"))

		Expect(result.exitCode).NotTo(BeZero())
		Expect(result.output).To(ContainSubstring("this package is already present"))
	})

	It("refuses other content for a version that exists", func() {
		changed := packagesOf("1.2.4")
		writePackage(changed, mainPackage, "1.2.4", "changed after the release")

		result := to.send(changed, "1.2.4", "publish")

		Expect(result.exitCode).To(Equal(1))
		Expect(result.output).To(ContainSubstring(mainPackage + "@1.2.4 is public with other content"))
	})

	It("moves latest, which a maintainer can point back", func() {
		Expect(to.promote(newer, "1.2.4").exitCode).To(BeZero())
		for _, name := range inOrder {
			Expect(to.versionTagged(name, "latest")).To(Equal("1.2.4"))
		}

		to.npm("dist-tag", "add", mainPackage+"@1.2.3", "latest")

		Expect(to.versionTagged(mainPackage, "latest")).To(Equal("1.2.3"))
	})
})

var _ = Describe("the first releases of packages that a setup version created, on a real registry on this machine", func() {
	It("leaves latest on the setup version after a pre-release, and moves it with the first full release", func() {
		to := startLocalRegistry()
		setup := packagesOf("0.0.0-setup.1")
		for _, name := range inOrder {
			to.npm("publish", tarballOf(setup, name, "0.0.0-setup.1"), "--access", "public", "--tag", "setup")
			Expect(to.versionTagged(name, "latest")).To(Equal("0.0.0-setup.1"), "a registry gives latest to the first version")
		}

		for _, version := range []string{"0.18.0-rc.1", "0.18.0"} {
			packages := packagesOf(version)
			Expect(to.send(packages, version, "publish").exitCode).To(BeZero())
			Expect(to.promote(packages, version).exitCode).To(BeZero())
			for _, name := range inOrder {
				if version == "0.18.0-rc.1" {
					Expect(to.versionTagged(name, "latest")).To(Equal("0.0.0-setup.1"))
					Expect(to.versionTagged(name, "pre-release")).To(Equal(version))
				} else {
					Expect(to.versionTagged(name, "latest")).To(Equal(version))
				}
			}
		}
	})
})
