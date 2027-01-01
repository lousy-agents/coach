package releasetests

import (
	"context"
	"net/http"
	"os/exec"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func thisPlatform() string {
	GinkgoHelper()
	target, err := exec.Command("node", "-p", "process.platform + '-' + process.arch").Output()
	Expect(err).NotTo(HaveOccurred())
	return strings.TrimSpace(string(target))
}

// writeCoachThatNeeds gives the main package a command that prints its version only when the platform package is there.
func writeCoachThatNeeds(platformPackage, folder, version string) {
	GinkgoHelper()
	writeTarball(folder, mainPackage, version,
		packedFile{"package/package.json", `{"name":"` + mainPackage + `","version":"` + version + `","bin":{"coach":"coach.js"},"optionalDependencies":{"` + platformPackage + `":"` + version + `"}}`},
		packedFile{"package/coach.js", "#!/usr/bin/env node\nrequire('" + platformPackage + "/package.json')\nconsole.log('" + version + "')\n"})
}

// installTest runs the install test of a release, and ends it if it has not stopped by itself after a minute.
func (to target) installTest(ctx context.Context, version, seconds string, environment ...string) scriptResult {
	GinkgoHelper()
	limited, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	settings := to.command("./run-published.sh", version)
	command := exec.CommandContext(limited, settings.Path, version)
	command.Env = append(append(settings.Env, "COACH_INSTALL_TEST_SECONDS="+seconds, "npm_config_fetch_retries=0"), environment...)
	command.WaitDelay = time.Second
	return runToEnd(command)
}

var _ = Describe("the install test of a release, when npm shows a package to one machine later than to another", func() {
	const (
		version  = "3.0.1"
		patience = "20"
	)
	var (
		registry        *slowNpmRegistry
		to              target
		platformPackage string
	)

	BeforeEach(func() {
		platformPackage = mainPackage + "-" + thisPlatform()
		registry, to = startSlowNpmRegistry(version, platformPackage)
	})

	DescribeTable("tries again, past what npm keeps of its first answer, until npm shows",
		func(ctx SpecContext, late func(), missing string) {
			late()

			result := to.installTest(ctx, version, patience)

			Expect(result.exitCode).To(BeZero(), result.output)
			Expect(result.output).To(MatchRegexp("(?m)" + missing + ".*, so trying again$"))
			Expect(result.output).To(ContainSubstring("coach " + version + " installs and runs here"))
		},
		Entry("the version", func() { registry.late = mainPackage }, "npm shows no "+mainPackage+"@"+version),
		Entry("the main package, which it did not know at all", func() { registry.late, registry.unknown = mainPackage, true },
			"npm shows no "+mainPackage+"@"+version),
		Entry("the main package's file", func() { registry.late, registry.lateFile = mainPackage, true },
			"npm shows no "+mainPackage+"@"+version),
		Entry("the platform package, which npm leaves out without an error", func() { registry.late = platformPackage },
			"npm installed no "+mainPackage+"-"),
	)

	DescribeTable("gives up without a wait when no time is set, and says what is missing",
		func(ctx SpecContext, late func(), missing string) {
			late()

			result := to.installTest(ctx, version, "0")

			Expect(result.exitCode).To(Equal(1), result.output)
			Expect(result.output).To(ContainSubstring("run-published: " + missing))
			Expect(result.output).NotTo(ContainSubstring("trying again"))
		},
		Entry("the version", func() { registry.late = mainPackage }, "npm shows no "+mainPackage+"@"+version),
		Entry("the platform package", func() { registry.late = platformPackage }, "npm installed no "+mainPackage+"-"),
	)

	It("shows what npm met when the platform package can't be had, because npm itself does not say", func(ctx SpecContext) {
		registry.refused = http.StatusForbidden

		result := to.installTest(ctx, version, "0")

		Expect(result.exitCode).To(Equal(1))
		Expect(result.output).To(MatchRegexp(`http fetch GET 403 \S+` + platformPackage))
	})

	DescribeTable("fails at once when npm sends other content than it published, because a second try would hide that",
		func(ctx SpecContext, foreign func() string) {
			registry.foreign = foreign()

			result := to.installTest(ctx, version, patience)

			Expect(result.exitCode).To(Equal(1), result.output)
			Expect(result.output).To(ContainSubstring("run-published: npm sent content that does not match its published integrity"))
			Expect(result.output).NotTo(ContainSubstring("trying again"))
		},
		Entry("for the platform package", func() string { return platformPackage }),
		Entry("for the main package", func() string { return mainPackage }),
	)

	It("fails at once when the installed coach reports another version", func(ctx SpecContext) {
		writeWorkingCoach(registry.folder, version, "3.0.0")

		result := to.installTest(ctx, version, patience)

		Expect(result.exitCode).To(Equal(1))
		Expect(result.output).To(ContainSubstring("printed '3.0.0', not '3.0.1'"))
		Expect(result.output).NotTo(ContainSubstring("trying again"))
	})

	It("fails at once when npm refuses for another reason", func(ctx SpecContext) {
		result := targetAt("http://127.0.0.1:9/", "a-token").installTest(ctx, version, patience)

		Expect(result.exitCode).To(Equal(1))
		Expect(result.output).To(ContainSubstring("ECONNREFUSED"))
		Expect(result.output).NotTo(ContainSubstring("trying again"))
	})

	It("refuses a time that is not a number of seconds", func(ctx SpecContext) {
		result := to.installTest(ctx, version, "7m")

		Expect(result.exitCode).To(Equal(2))
		Expect(result.output).To(ContainSubstring("COACH_INSTALL_TEST_SECONDS"))
	})
})
