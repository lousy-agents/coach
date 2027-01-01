package npmpackages_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const resolveScript = `const { binaryPath } = require("@lousy-agents/noshow-scan");
try {
	console.log(JSON.stringify({ path: binaryPath() }));
} catch (error) {
	console.log(JSON.stringify({ code: error.code, message: error.message }));
}
`

type resolved struct{ Path, Code, Message string }

// resolution is a machine with a project that has noshow-scan installed, and places where another program or package
// of the same name could come from.
type resolution struct {
	base, project, nodeModules, scanned, home, nodePath, onPath string
	preload                                                     []string
}

func newResolution() *resolution {
	GinkgoHelper()
	base, err := filepath.EvalSymlinks(GinkgoT().TempDir())
	Expect(err).NotTo(HaveOccurred())
	machine := &resolution{
		base:     base,
		project:  filepath.Join(base, "project"),
		scanned:  filepath.Join(base, "scanned"),
		home:     filepath.Join(base, "home"),
		nodePath: filepath.Join(base, "node-path"),
		onPath:   filepath.Join(base, "on-path"),
	}
	machine.nodeModules = filepath.Join(machine.project, "node_modules")
	for _, directory := range []string{machine.project, machine.scanned, machine.home, machine.onPath} {
		Expect(os.MkdirAll(directory, 0o755)).To(Succeed())
	}
	Expect(os.WriteFile(filepath.Join(machine.onPath, "noshow-scan"), []byte("#!/bin/sh\n"), 0o755)).To(Succeed())
	for _, folder := range []string{filepath.Join(machine.scanned, "node_modules"), machine.nodePath, filepath.Join(machine.home, ".node_modules")} {
		installNoshow(folder, noshowPlatformPackage(hostTarget()))
	}
	return machine
}

// resolve runs a program of the project from inside the scanned repository.
func (machine *resolution) resolve(script string) resolved {
	GinkgoHelper()
	Expect(os.MkdirAll(filepath.Dir(script), 0o755)).To(Succeed())
	Expect(os.WriteFile(script, []byte(resolveScript), 0o644)).To(Succeed())
	node, err := exec.LookPath("node")
	Expect(err).NotTo(HaveOccurred())
	command := exec.Command(node, append(machine.preload, script)...)
	command.Dir = machine.scanned
	command.Env = []string{"HOME=" + machine.home, "NODE_PATH=" + machine.nodePath, "PATH=" + machine.onPath}
	result := run(command)
	Expect(result.exitCode).To(BeZero(), result.stderr)
	var got resolved
	Expect(json.Unmarshal([]byte(result.stdout), &got)).To(Succeed(), result.stdout)
	return got
}

func (machine *resolution) script() string { return filepath.Join(machine.project, "resolve.js") }

func (machine *resolution) binaryUnder(nodeModules string) string {
	return filepath.Join(nodeModules, filepath.FromSlash(noshowPlatformPackage(hostTarget())), filepath.FromSlash(executableName(hostTarget())))
}

var _ = Describe("the program that @lousy-agents/noshow-scan names", func() {
	var machine *resolution

	BeforeEach(func() {
		machine = newResolution()
		installNoshow(machine.nodeModules, noshowPackage)
	})

	It("is the one of its own install, whatever else the machine holds", func() {
		installNoshow(machine.nodeModules, noshowPlatformPackage(hostTarget()))

		Expect(machine.resolve(machine.script())).To(Equal(resolved{Path: machine.binaryUnder(machine.nodeModules)}))
	})

	It("is found when the main package is nested below the platform package", func() {
		nested := filepath.Join(machine.nodeModules, "cli", "node_modules")
		Expect(os.MkdirAll(nested, 0o755)).To(Succeed())
		Expect(os.Rename(filepath.Join(machine.nodeModules, "@lousy-agents"), filepath.Join(nested, "@lousy-agents"))).To(Succeed())
		installNoshow(machine.nodeModules, noshowPlatformPackage(hostTarget()))

		got := machine.resolve(filepath.Join(machine.nodeModules, "cli", "resolve.js"))

		Expect(got).To(Equal(resolved{Path: machine.binaryUnder(machine.nodeModules)}))
	})

	It("is found through the links of a pnpm install", func() {
		store := filepath.Join(machine.nodeModules, ".pnpm", "main", "node_modules")
		platform := filepath.Join(machine.nodeModules, ".pnpm", "platform", "node_modules")
		Expect(os.RemoveAll(filepath.Join(machine.nodeModules, "@lousy-agents"))).To(Succeed())
		installNoshow(store, noshowPackage)
		installNoshow(platform, noshowPlatformPackage(hostTarget()))
		for from, to := range map[string]string{
			filepath.Join(machine.nodeModules, filepath.FromSlash(noshowPackage)):         filepath.Join(store, filepath.FromSlash(noshowPackage)),
			filepath.Join(store, filepath.FromSlash(noshowPlatformPackage(hostTarget()))): filepath.Join(platform, filepath.FromSlash(noshowPlatformPackage(hostTarget()))),
		} {
			Expect(os.MkdirAll(filepath.Dir(from), 0o755)).To(Succeed())
			Expect(os.Symlink(to, from)).To(Succeed())
		}

		got := machine.resolve(machine.script())

		Expect(got.Path).To(HaveSuffix(filepath.FromSlash(executableName(hostTarget()))), got.Message)
		Expect(got.Path).To(HavePrefix(machine.project))
	})

	It("is not taken from a folder above the install, such as a repository that holds a package cache", func() {
		cache := filepath.Join(machine.scanned, ".cache", "node_modules")
		installNoshow(cache, noshowPackage)

		got := machine.resolve(filepath.Join(machine.scanned, ".cache", "resolve.js"))

		Expect(got.Code).To(Equal("NOSHOW_SCAN_NOT_INSTALLED"), got.Path)
	})

	It("is missing, with the cause and a next step, when optional packages were left out", func() {
		got := machine.resolve(machine.script())

		Expect(got.Code).To(Equal("NOSHOW_SCAN_NOT_INSTALLED"), got.Path)
		Expect(got.Message).To(And(ContainSubstring(noshowPlatformPackage(hostTarget())), ContainSubstring("--omit=optional")))
	})

	It("is refused when the platform package has another version", func() {
		directory := installNoshow(machine.nodeModules, noshowPlatformPackage(hostTarget()))
		Expect(os.WriteFile(filepath.Join(directory, "package.json"), []byte(`{"version":"9.9.9"}`), 0o644)).To(Succeed())

		got := machine.resolve(machine.script())

		Expect(got.Code).To(Equal("NOSHOW_SCAN_VERSION_MISMATCH"), got.Path)
		Expect(got.Message).To(And(ContainSubstring("9.9.9"), ContainSubstring("1.2.3")))
	})

	It("is refused with a code when the platform package is damaged", func() {
		directory := installNoshow(machine.nodeModules, noshowPlatformPackage(hostTarget()))
		Expect(os.WriteFile(filepath.Join(directory, "package.json"), []byte(`{"vers`), 0o644)).To(Succeed())

		Expect(machine.resolve(machine.script()).Code).To(Equal("NOSHOW_SCAN_DAMAGED_PACKAGE"))
	})

	It("is missing when something removed the program from its package", func() {
		directory := installNoshow(machine.nodeModules, noshowPlatformPackage(hostTarget()))
		Expect(os.Remove(filepath.Join(directory, filepath.FromSlash(executableName(hostTarget()))))).To(Succeed())

		Expect(machine.resolve(machine.script()).Code).To(Equal("NOSHOW_SCAN_MISSING_PROGRAM"))
	})

	It("does not exist for a platform without a package", func() {
		preload := filepath.Join(machine.base, "other-cpu.js")
		Expect(os.WriteFile(preload, []byte(`Object.defineProperty(process, "arch", { value: "mips" });`), 0o644)).To(Succeed())
		machine.preload = []string{"--require", preload}

		got := machine.resolve(machine.script())

		Expect(got.Code).To(Equal("NOSHOW_SCAN_UNSUPPORTED_PLATFORM"), got.Path)
		Expect(got.Message).To(And(ContainSubstring("-mips"), ContainSubstring("win32-arm64")))
	})
})

// Windows is stood in for here: its rule for long paths is the only thing these rows are about.
var _ = Describe("the path that @lousy-agents/noshow-scan gives on Windows", func() {
	DescribeTable("is namespaced only when Windows could not start it as it is",
		func(folder, prefix string) {
			machine := newResolution()
			machine.nodeModules = filepath.Join(machine.project, folder, "node_modules")
			machine.project = filepath.Dir(machine.nodeModules)
			installNoshow(machine.nodeModules, noshowPackage)
			installed := installNoshow(machine.nodeModules, noshowPlatformPackage("win32-x64"))
			preload := filepath.Join(machine.base, "windows.js")
			Expect(os.WriteFile(preload, []byte(`Object.defineProperty(process, "platform", { value: "win32" });
Object.defineProperty(process, "arch", { value: "x64" });
// Node calls this itself while it loads modules, so only the program's path is marked.
require("node:path").toNamespacedPath = (path) => (path.endsWith(".exe") ? "namespaced:" + path : path);
`), 0o644)).To(Succeed())
			machine.preload = []string{"--require", preload}

			got := machine.resolve(machine.script())

			Expect(got.Path).To(Equal(prefix+filepath.Join(installed, "bin", "noshow-scan.exe")), got.Message)
		},
		Entry("a short path", "short", ""),
		Entry("a path of 260 characters or more", filepath.Join(strings.Repeat("a", 120), strings.Repeat("b", 120)), "namespaced:"),
	)
})
