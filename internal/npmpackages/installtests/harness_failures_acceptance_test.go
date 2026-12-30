package installtests

import (
	"context"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// evaluate runs JavaScript that can import the harness's modules from the working directory.
func evaluate(script string) string {
	GinkgoHelper()
	limited, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	output, _ := exec.CommandContext(limited, "node", "--input-type=module", "-e", script).CombinedOutput()
	return string(output)
}

// harnessWithTool copies the harness, and puts one of its installed tools in the place of another.
func harnessWithTool(name, replacement string) string {
	GinkgoHelper()
	folder := GinkgoT().TempDir()
	for _, pattern := range []string{"*.mjs", "*.yaml"} {
		files, err := filepath.Glob(pattern)
		Expect(err).NotTo(HaveOccurred())
		for _, file := range files {
			body, err := os.ReadFile(file)
			Expect(err).NotTo(HaveOccurred())
			Expect(os.WriteFile(filepath.Join(folder, file), body, 0o644)).To(Succeed())
		}
	}
	installed, err := filepath.Abs("tools/node_modules")
	Expect(err).NotTo(HaveOccurred())
	entries, err := os.ReadDir(installed)
	Expect(err).NotTo(HaveOccurred())
	modules := filepath.Join(folder, "tools", "node_modules")
	Expect(os.MkdirAll(modules, 0o755)).To(Succeed())
	for _, entry := range entries {
		source := entry.Name()
		if source == name {
			source = replacement
		}
		Expect(os.Symlink(filepath.Join(installed, source), filepath.Join(modules, entry.Name()))).To(Succeed())
	}
	return folder
}

var _ = Describe("the install tests when something other than coach is wrong", func() {
	It("fail when a tool is not the version that the names of its cases promise", func() {
		command := exec.Command("node", "run.mjs", "--packages", packagesOf(testVersion), "--suite", "npm-only")
		command.Dir = harnessWithTool("npm11", "npm12")

		output, _ := command.CombinedOutput()

		Expect(command.ProcessState.ExitCode()).To(Equal(1))
		Expect(string(output)).To(MatchRegexp(`FAIL .* npm 11: global install\nthis is version 12\.\d+\.\d+, not 11`))
	})

	It("give no command a way to a host other than this machine", func() {
		output := evaluate(`
			import { npm } from "./cases.mjs";
			import { isolate, run } from "./isolation.mjs";
			const place = isolate("` + GinkgoT().TempDir() + `", { url: "http://127.0.0.1:1/" });
			const other = ["view", "left-pad", "--registry", "https://registry.npmjs.org/", "--fetch-retries", "0"];
			const { code, stderr } = await run([...npm(12), ...other], { cwd: place.project, env: place.env });
			console.log(code, stderr);`)

		Expect(output).To(HavePrefix("1 "))
		Expect(output).To(ContainSubstring("ECONNREFUSED 127.0.0.1:9"))
	})

	It("end a command that hangs, with everything that it started, and say so", func() {
		output := evaluate(`
			import { runOrThrow } from "./isolation.mjs";
			const child = "setInterval(() => {}, 1000)";
			const parent = "require('node:child_process').spawn(process.execPath, ['-e', " + JSON.stringify(child) + "], { stdio: 'inherit' })";
			await runOrThrow([process.execPath, "-e", parent], { cwd: ".", env: process.env, timeout: 1000 }).catch((error) => console.log(error.message));`)

		Expect(output).To(ContainSubstring("timed out after 1 s"))
	})

	It("end the command that they run when they are interrupted", func() {
		addressFile := filepath.Join(GinkgoT().TempDir(), "address")
		harness := exec.Command("node", "--input-type=module", "-e", `
			import { run } from "./isolation.mjs";
			const listen = "const server = require('node:net').createServer().listen(0, '127.0.0.1', () => require('node:fs').writeFileSync(process.argv[1], '127.0.0.1:' + server.address().port))";
			await run([process.execPath, "-e", listen, process.argv[1]], { cwd: ".", env: process.env });`, addressFile)
		Expect(harness.Start()).To(Succeed())
		var address string
		Eventually(func() string {
			body, _ := os.ReadFile(addressFile)
			address = string(body)
			return address
		}, 20*time.Second).Should(HavePrefix("127.0.0.1:"))

		Expect(harness.Process.Signal(os.Interrupt)).To(Succeed())
		_ = harness.Wait()

		Expect(harness.ProcessState.ExitCode()).To(Equal(130))
		Eventually(func() error {
			connection, err := net.Dial("tcp", address)
			if err == nil {
				_ = connection.Close()
			}
			return err
		}, 5*time.Second).Should(MatchError(ContainSubstring("refused")))
	})

	It("stop with the registry's log when the registry ends on its own", func() {
		output := evaluate(`
			import { startRegistry } from "./local-registry.mjs";
			const registry = await startRegistry("` + GinkgoT().TempDir() + `");
			registry.expectRunning();
			process.kill(registry.pid, "SIGKILL");
			await registry.stop();
			try { registry.expectRunning(); } catch (error) { console.log(error.message); }`)

		Expect(output).To(ContainSubstring("the local registry ended with SIGKILL"))
		Expect(output).To(ContainSubstring("http address"), "the registry's own log says why")
	})
})
