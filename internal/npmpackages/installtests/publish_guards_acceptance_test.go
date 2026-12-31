package installtests

import (
	"archive/tar"
	"compress/gzip"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const testVersion = "0.0.0-test.gabc123"

var targets = []string{"darwin-arm64", "darwin-x64", "linux-arm64", "linux-x64", "win32-x64"}

// writeTarball writes the smallest package that npm publishes. The manifest also gets settings, which is JSON.
func writeTarball(folder, name, version, settings string) {
	GinkgoHelper()
	manifest := []byte(`{"name":"@lousy-agents/` + name + `","version":"` + version + `"` + settings + `}`)
	file, err := os.Create(filepath.Join(folder, "lousy-agents-"+name+"-"+version+".tgz"))
	Expect(err).NotTo(HaveOccurred())
	compressed := gzip.NewWriter(file)
	archive := tar.NewWriter(compressed)
	Expect(archive.WriteHeader(&tar.Header{Name: "package/package.json", Mode: 0o644, Size: int64(len(manifest))})).To(Succeed())
	_, err = archive.Write(manifest)
	Expect(err).NotTo(HaveOccurred())
	Expect(archive.Close()).To(Succeed())
	Expect(compressed.Close()).To(Succeed())
	Expect(file.Close()).To(Succeed())
}

func packagesOf(version string) string {
	GinkgoHelper()
	folder := GinkgoT().TempDir()
	writeTarball(folder, "coach", version, "")
	for _, target := range targets {
		writeTarball(folder, "coach-"+target, version, "")
	}
	return folder
}

// otherRegistry is a server that no test publish may reach. It accepts everything, so a publish to it would succeed.
type otherRegistry struct {
	url      string
	requests atomic.Int64
	writes   atomic.Int64
}

func startOtherRegistry() *otherRegistry {
	other := &otherRegistry{}
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		other.requests.Add(1)
		if request.Method != http.MethodGet {
			other.writes.Add(1)
		}
		response.Header().Set("Content-Type", "application/json")
		_, _ = response.Write([]byte("{}"))
	}))
	DeferCleanup(server.Close)
	other.url = server.URL + "/"
	return other
}

func runInstallTests(environment []string, arguments ...string) (string, int) {
	GinkgoHelper()
	command := exec.Command("node", append([]string{"run.mjs"}, arguments...)...)
	command.Env = append(os.Environ(), environment...)
	output, _ := command.CombinedOutput()
	Expect(command.ProcessState).NotTo(BeNil())
	return string(output), command.ProcessState.ExitCode()
}

var _ = Describe("the install tests' publish to a local registry", func() {
	When("an npm settings file sends coach's scope to another registry", func() {
		It("stops before the first package, and sends that registry nothing", func() {
			other := startOtherRegistry()
			packages := packagesOf(testVersion)
			settings := "@lousy-agents:registry=" + other.url + "\n//" + strings.TrimPrefix(other.url, "http://") + ":_authToken=a-token\n"
			Expect(os.WriteFile(filepath.Join(packages, ".npmrc"), []byte(settings), 0o644)).To(Succeed())

			output, exitCode := runInstallTests(nil, "--packages", packages, "--suite", "npm-only")

			Expect(exitCode).To(Equal(1))
			Expect(output).To(ContainSubstring("refused to publish"))
			Expect(output).To(ContainSubstring("npm would send it to " + other.url))
			Expect(other.requests.Load()).To(BeZero())
		})
	})

	When("a package's own manifest names another registry", func() {
		It("stops at that package, and writes nothing to that registry", func() {
			other := startOtherRegistry()
			packages := packagesOf(testVersion)
			writeTarball(packages, "coach-darwin-arm64", testVersion, `,"publishConfig":{"@lousy-agents:registry":"`+other.url+`"}`)

			output, exitCode := runInstallTests(nil, "--packages", packages, "--suite", "npm-only")

			Expect(exitCode).To(Equal(1))
			Expect(output).To(ContainSubstring("refused to publish lousy-agents-coach-darwin-arm64-" + testVersion + ".tgz"))
			Expect(other.writes.Load()).To(BeZero())
		})
	})

	When("the caller's environment names another registry and holds a token", func() {
		It("uses neither, and publishes to the local registry", func() {
			other := startOtherRegistry()
			environment := []string{
				"npm_config_registry=" + other.url,
				"npm_config_@lousy-agents:registry=" + other.url,
				"npm_config_//" + strings.TrimPrefix(other.url, "http://") + ":_authToken=a-token",
			}

			output, _ := runInstallTests(environment, "--packages", packagesOf(testVersion), "--suite", "npm-only")

			Expect(output).To(ContainSubstring("npm 12: global install"), "the cases start only once all six packages are published")
			Expect(output).NotTo(ContainSubstring("refused to publish"))
			Expect(other.requests.Load()).To(BeZero())
		})
	})

	DescribeTable("refuses packages with a version that a release could have",
		func(version string) {
			output, exitCode := runInstallTests(nil, "--packages", packagesOf(version), "--suite", "npm-only")

			Expect(exitCode).To(Equal(1))
			Expect(output).To(ContainSubstring("these tests take only 0.0.0-test.<commit>"))
		},
		Entry("a release", "1.2.3"),
		Entry("a prerelease of version 0.0.0", "0.0.0-next.1"),
		Entry("a test prerelease of a release", "1.2.3-test.gabc123"),
	)
})

var _ = Describe("the install tests' list of cases", func() {
	It("fails when a tool that the suite needs is not named, instead of leaving out its cases", func() {
		output, exitCode := runInstallTests(nil, "--packages", packagesOf(testVersion), "--suite", "full", "--pnpm", "pnpm", "--bun", "bun")

		Expect(exitCode).To(Equal(1))
		Expect(output).To(ContainSubstring("missing or wrong: --mise, --lowest-node, --fixture, --findings"))
	})

	It("fails when a package of the set is missing", func() {
		packages := packagesOf(testVersion)
		Expect(os.Remove(filepath.Join(packages, "lousy-agents-coach-win32-x64-"+testVersion+".tgz"))).To(Succeed())

		output, exitCode := runInstallTests(nil, "--packages", packages, "--suite", "npm-only")

		Expect(exitCode).To(Equal(1))
		Expect(output).To(ContainSubstring("must hold coach's six packages"))
	})
})
