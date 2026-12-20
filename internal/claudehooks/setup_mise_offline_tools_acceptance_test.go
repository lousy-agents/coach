package claudehooks

import (
	"path/filepath"
	"runtime"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type toolPin struct{ tool, pin, version string }

func bunPlatformPackage() string {
	if runtime.GOARCH == "arm64" {
		return "@oven/bun-linux-aarch64"
	}
	return "@oven/bun-linux-x64"
}

var _ = Describe("setup-mise.sh on a network that blocks mise's own downloads", func() {
	var o offlineHook

	BeforeEach(func() {
		o = newOfflineHook(offlinePinsToml)
	})

	expectSessionKeepsPATH := func(stdout, stderr string, err error) {
		Expect(err).NotTo(HaveOccurred(), "stderr: %s", stderr)
		Expect(stdout).To(BeEmpty(), "SessionStart stdout is injected into the conversation")
		Expect(o.envFileContents()).To(ContainSubstring(filepath.Join(o.home, ".local", "bin")))
	}

	Describe("filling the gaps and retrying", func() {
		When("mise install fails until the missing tools are linked", func() {
			It("links them and then retries mise install, without the go-and-node fallback", func() {
				o.setMise(miseBehavior{bareInstall: "until-linked"})
				o.imageGo("1.26.5")

				stdout, stderr, err := o.run(o.project)

				expectSessionKeepsPATH(stdout, stderr, err)
				Expect(o.installLinkSequence()).To(Equal([]string{"install", "link", "install"}))
				Expect(stderr).NotTo(ContainSubstring("installing go and node"))
			})
		})

		When("mise install succeeds", func() {
			It("leaves alone a pnpm that mise installed itself, with its binary at the install root", func() {
				o.setMise(miseBehavior{bareInstall: "ok"})
				o.preinstall("go", "1.26.5", "1.26.5")
				o.preinstall("pnpm", "10", "10.34.10")
				o.preinstall("bun", "1", "1.5.0")

				stdout, stderr, err := o.run(o.project)

				expectSessionKeepsPATH(stdout, stderr, err)
				Expect(o.linkLines()).To(BeEmpty())
				Expect(o.npmCalls()).To(BeEmpty())
			})

			It("leaves alone a link that still reports a version within its pin", func() {
				o.setMise(miseBehavior{bareInstall: "ok"})
				o.prelink("go", "1.26.5", "1.26.5")
				o.prelink("pnpm", "10", "10.34.10")
				o.prelink("bun", "1", "1.5.0")

				stdout, stderr, err := o.run(o.project)

				expectSessionKeepsPATH(stdout, stderr, err)
				Expect(o.linkLines()).To(BeEmpty())
				Expect(o.npmCalls()).To(BeEmpty())
			})

			It("replaces a link that now answers with a version outside its pin", func() {
				o.setMise(miseBehavior{bareInstall: "ok"})
				o.imageGo("1.26.5")
				o.prelink("go", "1.26.5", "1.26.4")
				o.preinstall("pnpm", "10", "10.34.10")
				o.preinstall("bun", "1", "1.5.0")

				stdout, stderr, err := o.run(o.project)

				expectSessionKeepsPATH(stdout, stderr, err)
				Expect(o.linkLines()).To(Equal([]string{"go@1.26.5 " + filepath.Join(o.toolchains, "go1.26.5")}))
			})

			It("leaves a tool mise does not have to mise", func() {
				o.setMise(miseBehavior{bareInstall: "ok"})
				o.imageGo("1.26.5")

				stdout, stderr, err := o.run(o.project)

				expectSessionKeepsPATH(stdout, stderr, err)
				Expect(o.linkLines()).To(BeEmpty())
				Expect(o.npmCalls()).To(BeEmpty())
			})
		})

		DescribeTable("replacing a pnpm or bun link that now answers with a version outside its pin",
			func(stale, current toolPin, expectedRoot func() string) {
				o.setMise(miseBehavior{bareInstall: "ok"})
				o.preinstall("go", "1.26.5", "1.26.5")
				o.preinstall(current.tool, current.pin, current.version)
				o.prelink(stale.tool, stale.pin, stale.version)

				stdout, stderr, err := o.run(o.project)

				expectSessionKeepsPATH(stdout, stderr, err)
				Expect(o.linkLines()).To(Equal([]string{stale.tool + "@" + stale.pin + " " + expectedRoot()}))
			},
			Entry("pnpm 9 under the pin 10", toolPin{"pnpm", "10", "9.15.0"}, toolPin{"bun", "1", "1.5.0"}, func() string {
				return o.fallbackRoot("pnpm", "10.34.10")
			}),
			Entry("bun 0.8 under the pin 1", toolPin{"bun", "1", "0.8.1"}, toolPin{"pnpm", "10", "10.34.10"}, func() string {
				return filepath.Join(o.fallbackRoot("bun", "1.5.0"), "lib", "node_modules", bunPlatformPackage())
			}),
		)

		When("mise install fails for bun while mise installed pnpm itself", func() {
			It("installs bun and leaves mise's pnpm alone", func() {
				o.preinstall("go", "1.26.5", "1.26.5")
				o.preinstall("pnpm", "10", "10.34.10")

				stdout, stderr, err := o.run(o.project)

				expectSessionKeepsPATH(stdout, stderr, err)
				Expect(o.npmInstalls()).To(ConsistOf(HaveSuffix(" " + bunPlatformPackage() + "@1.5.0")))
				Expect(o.linkLines()).To(ConsistOf(HavePrefix("bun@1 ")))
			})
		})

		When("only pnpm is missing", func() {
			It("installs pnpm and leaves a valid Go link before it and mise's bun after it alone", func() {
				o.imageGo("1.26.5")
				o.prelink("go", "1.26.5", "1.26.5")
				o.preinstall("bun", "1", "1.5.0")

				stdout, stderr, err := o.run(o.project)

				expectSessionKeepsPATH(stdout, stderr, err)
				Expect(o.linkLines()).To(Equal([]string{"pnpm@10 " + o.fallbackRoot("pnpm", "10.34.10")}))
			})
		})
	})

	Describe("Go", func() {
		When("the image's Go is the pinned release", func() {
			It("links the image's Go", func() {
				o.imageGo("1.26.5")

				stdout, stderr, err := o.run(o.project)

				expectSessionKeepsPATH(stdout, stderr, err)
				Expect(o.linkLines()).To(ContainElement("go@1.26.5 " + filepath.Join(o.toolchains, "go1.26.5")))
			})
		})

		When("the image's Go is an older release and the toolchain proxy has the pinned one", func() {
			It("links the pinned release fetched through GOTOOLCHAIN, not the image's Go", func() {
				o.imageGo("1.26.4")
				fetched := o.toolchain("1.26.5", "1.26.5")

				stdout, stderr, err := o.run(o.project)

				expectSessionKeepsPATH(stdout, stderr, err)
				Expect(o.linkLines()).To(ContainElement("go@1.26.5 " + fetched))
				Expect(strings.Join(o.linkLines(), "\n")).NotTo(ContainSubstring("go1.26.4"))
			})
		})

		When("the pinned Go cannot be resolved at all", func() {
			It("links no Go and says that the Go on PATH is not the pinned one", func() {
				o.imageGo("1.26.4")

				stdout, stderr, err := o.run(o.project)

				expectSessionKeepsPATH(stdout, stderr, err)
				Expect(strings.Join(o.linkLines(), "\n")).NotTo(ContainSubstring("go@"))
				Expect(stderr).To(ContainSubstring("go1.26.5"))
				Expect(stderr).To(ContainSubstring("not the pinned Go"))
			})
		})

		When("a GOROOT is inherited from the environment", func() {
			It("links the pinned release, not the inherited tree", func() {
				o.imageGo("1.26.5")
				other := filepath.Join(o.tmp, "other-go")
				goTree(other, "1.20.1")

				stdout, stderr, err := o.run(o.project, "GOROOT="+other)

				expectSessionKeepsPATH(stdout, stderr, err)
				Expect(o.linkLines()).To(ContainElement("go@1.26.5 " + filepath.Join(o.toolchains, "go1.26.5")))
				Expect(strings.Join(o.linkLines(), "\n")).NotTo(ContainSubstring(other))
			})
		})

		When("the inherited GOROOT does not exist", func() {
			It("still links the pinned release", func() {
				o.imageGo("1.26.5")

				stdout, stderr, err := o.run(o.project, "GOROOT="+filepath.Join(o.tmp, "no-such-go"))

				expectSessionKeepsPATH(stdout, stderr, err)
				Expect(o.linkLines()).To(ContainElement("go@1.26.5 " + filepath.Join(o.toolchains, "go1.26.5")))
			})
		})

		When("a GOTOOLCHAIN is inherited from the environment", func() {
			It("still checks the resolved tree's own version", func() {
				o.imageGo("1.26.5")

				stdout, stderr, err := o.run(o.project, "GOTOOLCHAIN=go1.99.0")

				expectSessionKeepsPATH(stdout, stderr, err)
				Expect(o.linkLines()).To(ContainElement("go@1.26.5 " + filepath.Join(o.toolchains, "go1.26.5")))
			})
		})

		DescribeTable("refusing to link a Go that is not the pinned one",
			func(arrange func(), reason string) {
				arrange()

				stdout, stderr, err := o.run(o.project)

				expectSessionKeepsPATH(stdout, stderr, err)
				Expect(strings.Join(o.linkLines(), "\n")).NotTo(ContainSubstring("go@"))
				Expect(stderr).To(ContainSubstring(reason))
			},
			Entry("the resolved tree reports 1.26.50 for the pin 1.26.5", func() {
				o.imageGo("1.26.4")
				o.toolchain("1.26.5", "1.26.50")
			}, "does not report a version matching the pin 1.26.5"),
			Entry("the resolved tree reports 1.26.4", func() {
				o.imageGo("1.26.4")
				o.toolchain("1.26.5", "1.26.4")
			}, "does not report a version matching the pin 1.26.5"),
			Entry("the toolchain switch prints an empty GOROOT", func() {
				o.writeBin("go", "#!/bin/sh\n[ \"$2\" = GOROOT ] && echo ''\nexit 0\n")
			}, "could not resolve go1.26.5"),
			Entry("go env fails", func() {
				o.writeBin("go", "#!/bin/sh\nexit 1\n")
			}, "could not resolve go1.26.5"),
		)

		When("linking the pinned Go fails", func() {
			It("still writes the session PATH", func() {
				o.setMise(miseBehavior{bareInstall: "fail", failLinks: []string{"go@1.26.5"}})
				o.imageGo("1.26.5")

				stdout, stderr, err := o.run(o.project)

				expectSessionKeepsPATH(stdout, stderr, err)
				Expect(stderr).To(ContainSubstring("mise link of go@1.26.5"))
			})
		})
	})

	Describe("pnpm and bun from the npm registry", func() {
		When("both are missing", func() {
			It("installs the newest version within each pin, without install scripts, into a folder for that version", func() {
				stdout, stderr, err := o.run(o.project)

				expectSessionKeepsPATH(stdout, stderr, err)
				installs := o.npmInstalls()
				Expect(installs).To(HaveLen(2))
				Expect(installs[0]).To(HaveSuffix(" pnpm@10.34.10"))
				Expect(installs[1]).To(HaveSuffix(" " + bunPlatformPackage() + "@1.5.0"))
				Expect(installs).To(HaveEach(ContainSubstring(" --ignore-scripts ")))
				Expect(o.linkLines()).To(ConsistOf(
					"pnpm@10 "+o.fallbackRoot("pnpm", "10.34.10"),
					"bun@1 "+filepath.Join(o.fallbackRoot("bun", "1.5.0"), "lib", "node_modules", bunPlatformPackage()),
				))
			})
		})

		When("the version is already installed in its folder from an earlier session", func() {
			It("links it again without installing it again", func() {
				_, _, err := o.run(o.project)
				Expect(err).NotTo(HaveOccurred())
				Expect(o.npmInstalls()).To(HaveLen(2))
				o.forgetLinks()

				_, stderr, err := o.run(o.project)

				Expect(err).NotTo(HaveOccurred(), "stderr: %s", stderr)
				Expect(o.npmInstalls()).To(HaveLen(2), "a later session start must not run npm install again")
				Expect(o.linkLines()).To(ContainElement("pnpm@10 " + o.fallbackRoot("pnpm", "10.34.10")))
			})
		})

		When("the registry answers with a version outside the pin", func() {
			It("installs nothing", func() {
				o.writeBin("npm", o.fakeNpm("off-pin-view"))

				stdout, stderr, err := o.run(o.project)

				expectSessionKeepsPATH(stdout, stderr, err)
				Expect(o.npmInstalls()).NotTo(ContainElement(ContainSubstring("pnpm@")))
			})
		})

		DescribeTable("refusing to link an npm install that did not produce the pinned tool",
			func(mode string) {
				o.writeBin("npm", o.fakeNpm(mode))

				stdout, stderr, err := o.run(o.project)

				expectSessionKeepsPATH(stdout, stderr, err)
				Expect(o.linkLines()).To(BeEmpty())
			},
			Entry("npm install exits 1", "fail"),
			Entry("npm install exits 0 and leaves no binary", "no-binary"),
			Entry("the installed binary reports a version outside the pin", "wrong-version"),
		)

		When("linking pnpm fails", func() {
			It("still writes the session PATH", func() {
				o.setMise(miseBehavior{bareInstall: "fail", failLinks: []string{"pnpm@10"}})

				stdout, stderr, err := o.run(o.project)

				expectSessionKeepsPATH(stdout, stderr, err)
				Expect(stderr).To(ContainSubstring("mise link of pnpm@10"))
			})
		})

		DescribeTable("never passing a pin that is not a plain version number to npm",
			func(pin string) {
				o = newOfflineHook("min_version = \"2026.7.7\"\n[tools]\npnpm = \"" + pin + "\"\n")

				stdout, stderr, err := o.run(o.project)

				expectSessionKeepsPATH(stdout, stderr, err)
				Expect(o.npmCalls()).To(BeEmpty())
			},
			Entry("a shell command after a version", "10; touch pwned"),
			Entry("a leading v", "v10"),
			Entry("a wildcard", "10.x"),
			Entry("a word", "latest"),
		)
	})
})
