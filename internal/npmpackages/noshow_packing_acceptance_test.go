package npmpackages_test

import (
	"bytes"
	"debug/elf"
	"debug/macho"
	"debug/pe"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// machineOf names the platform that a program is built for, and fails for one that needs a system library loader.
func machineOf(body []byte) string {
	GinkgoHelper()
	reader := bytes.NewReader(body)
	if program, err := elf.NewFile(reader); err == nil {
		for _, segment := range program.Progs {
			Expect(segment.Type).NotTo(Equal(elf.PT_INTERP), "a Linux program that needs a loader cannot run on both glibc and musl")
		}
		return map[elf.Machine]string{elf.EM_X86_64: "linux-x64", elf.EM_AARCH64: "linux-arm64"}[program.Machine]
	}
	if program, err := macho.NewFile(reader); err == nil {
		return map[macho.Cpu]string{macho.CpuAmd64: "darwin-x64", macho.CpuArm64: "darwin-arm64"}[program.Cpu]
	}
	program, err := pe.NewFile(reader)
	Expect(err).NotTo(HaveOccurred(), "not a program for Linux, macOS or Windows")
	return map[uint16]string{pe.IMAGE_FILE_MACHINE_AMD64: "win32-x64", pe.IMAGE_FILE_MACHINE_ARM64: "win32-arm64"}[program.Machine]
}

var _ = Describe("the npm packages of noshow-scan", func() {
	It("are the main package and one for each platform on the list", func() {
		expected := []string{noshowPackage}
		for _, target := range noshowTargets {
			expected = append(expected, noshowPlatformPackage(target))
		}
		var names []string
		for name := range noshowPacked().packages {
			names = append(names, name)
		}

		Expect(names).To(ConsistOf(expected))
	})

	DescribeTable("hold the program for their platform, which runs on glibc and musl alike on Linux",
		func(target string) {
			packed := noshowPacked().packages[noshowPlatformPackage(target)]
			operatingSystem, cpu, _ := bytes.Cut([]byte(target), []byte("-"))

			Expect(packed.paths()).To(ConsistOf("LICENSE", "README.md", "package.json", executableName(target)))
			Expect(packed.files[executableName(target)].mode).To(Equal(int64(0o755)))
			checkout, err := filepath.Abs("../..")
			Expect(err).NotTo(HaveOccurred())
			Expect(string(packed.files[executableName(target)].body)).NotTo(ContainSubstring(checkout), "the program names no folder of the machine that built it")
			Expect(machineOf(packed.files[executableName(target)].body)).To(Equal(target))
			Expect(packed.manifest).To(HaveKeyWithValue("os", []any{string(operatingSystem)}))
			Expect(packed.manifest).To(HaveKeyWithValue("cpu", []any{string(cpu)}))
			Expect(packed.manifest).To(HaveKeyWithValue("preferUnplugged", true))
			Expect(packed.manifest).NotTo(HaveKey("libc"))
		},
		Entry("darwin arm64", "darwin-arm64"),
		Entry("darwin x64", "darwin-x64"),
		Entry("linux arm64", "linux-arm64"),
		Entry("linux x64", "linux-x64"),
		Entry("win32 arm64", "win32-arm64"),
		Entry("win32 x64", "win32-x64"),
	)

	It("pin the platform packages to their own version, as optional dependencies", func() {
		manifest := noshowPacked().packages[noshowPackage].manifest
		expected := map[string]any{}
		for _, target := range noshowTargets {
			expected[noshowPlatformPackage(target)] = "1.2.3"
		}

		Expect(manifest).To(HaveKeyWithValue("version", "1.2.3"))
		Expect(manifest).To(HaveKeyWithValue("optionalDependencies", expected))
		Expect(manifest).NotTo(HaveKey("dependencies"))
	})

	It("add no command, run nothing at install time and take no part of coach's npm package", func() {
		for name, packed := range noshowPacked().packages {
			Expect(name).NotTo(HavePrefix(mainPackage), name)
			Expect(packed.manifest).NotTo(HaveKey("bin"), name)
			Expect(packed.manifest).NotTo(HaveKey("scripts"), name)
			Expect(packed.paths()).NotTo(ContainElements("binding.gyp"), name)
			Expect(packed.paths()).NotTo(ContainElement(MatchRegexp(`(^|/)coach(\.js|\.exe)?$`)), name)
		}
	})

	It("can fetch nothing at run time from the main package's code", func() {
		packed := noshowPacked().packages[noshowPackage]

		Expect(packed.paths()).To(ConsistOf("LICENSE", "README.md", "package.json", "index.js", "index.d.ts"))
		Expect(string(packed.files["index.js"].body)).NotTo(MatchRegexp(`https?|fetch\(|child_process|node:net|process\.env`))
	})

	It("scan with the packed program of this machine", func() {
		directory := installNoshow(GinkgoT().TempDir(), noshowPlatformPackage(hostTarget()))
		root := GinkgoT().TempDir()
		Expect(os.WriteFile(filepath.Join(root, "CLAUDE.md"), []byte("@gone.md\n"), 0o644)).To(Succeed())
		request, err := json.Marshal(map[string]any{
			"schema_version": "1", "root": root, "ignored": []string{},
			"deadline": time.Now().Add(time.Minute).Format(time.RFC3339Nano),
		})
		Expect(err).NotTo(HaveOccurred())
		scan := exec.Command(filepath.Join(directory, filepath.FromSlash(executableName(hostTarget()))))
		scan.Stdin = bytes.NewReader(request)

		result := run(scan)

		Expect(result.exitCode).To(BeZero(), result.stderr)
		Expect(result.stdout).To(And(ContainSubstring(`"schema_version":"1"`), ContainSubstring("gone.md")))
	})

	DescribeTable("are not packed",
		func(tag string, prepare func(out string), reason string) {
			out := GinkgoT().TempDir()
			prepare(out)

			result := run(exec.Command("node", noshowPackScript, "--tag", tag, "--out", out))

			Expect(result.exitCode).To(Equal(1), result.stderr)
			Expect(result.stderr).To(ContainSubstring(reason))
		},
		Entry("under a name that is no release tag", "1.2.3", func(string) {}, "is not a release tag"),
		Entry("into a folder that holds something", noshowTag, func(out string) {
			Expect(os.WriteFile(filepath.Join(out, "old.tgz"), nil, 0o644)).To(Succeed())
		}, "is not empty"),
	)
})
