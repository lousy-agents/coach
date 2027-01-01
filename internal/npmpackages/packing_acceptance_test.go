package npmpackages_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func platformOf(build platformBuild) (string, string) {
	operatingSystem, cpu, _ := strings.Cut(build.target, "-")
	return operatingSystem, cpu
}

var _ = Describe("packing a release for npm", func() {
	It("packs the main package and one package for each platform", func() {
		names := []string{mainPackage}
		for _, build := range platformBuilds {
			names = append(names, platformPackage(build.target))
		}

		Expect(released.packages).To(HaveLen(len(names)))
		for _, name := range names {
			Expect(released.packages).To(HaveKey(name))
		}
	})

	It("takes the version from the tag without its v", func() {
		for name, packed := range released.packages {
			Expect(packed.manifest).To(HaveKeyWithValue("version", "1.2.3"), name)
		}
	})

	It("keeps the pre-release part of the tag", func() {
		for name, packed := range packRelease("v1.3.0-rc.1").packages {
			Expect(packed.manifest).To(HaveKeyWithValue("version", "1.3.0-rc.1"), name)
		}
	})

	It("puts the archive's binary, byte for byte and executable, in the package for its platform", func() {
		for _, build := range platformBuilds {
			packed := released.packages[platformPackage(build.target)]
			binary := packed.files["bin/"+build.executable]

			Expect(binary.body).To(Equal(fakeBinary{target: build.target, version: "1.2.3"}.body()), build.target)
			Expect(binary.mode&0o111).To(BeEquivalentTo(0o111), build.target)
		}
	})

	It("puts only the launcher or the binary beside each license, README and manifest", func() {
		Expect(released.packages[mainPackage].paths()).To(ConsistOf("LICENSE", "README.md", "package.json", "bin/coach.js"))
		for _, build := range platformBuilds {
			Expect(released.packages[platformPackage(build.target)].paths()).To(ConsistOf("LICENSE", "README.md", "package.json", "bin/"+build.executable))
		}
	})

	It("gives every package the license from the archives", func() {
		for name, packed := range released.packages {
			Expect(string(packed.files["LICENSE"].body)).To(Equal(licenseText), name)
			Expect(packed.files["LICENSE"].mode).To(BeEquivalentTo(0o644), "%s: readable, though the archive keeps it private", name)
		}
	})

	It("writes the main package's manifest with exact pins, and no script or other dependency", func() {
		pins := map[string]any{}
		for _, build := range platformBuilds {
			pins[platformPackage(build.target)] = "1.2.3"
		}

		Expect(released.packages[mainPackage].manifest).To(Equal(map[string]any{
			"name":                 mainPackage,
			"version":              "1.2.3",
			"description":          "Reports structural risk in Go and TypeScript code before a person reads the diff: complex functions, hidden input changes, and broken layer rules",
			"keywords":             []any{"cli", "code-review", "static-analysis", "code-quality", "complexity", "architecture", "go", "golang", "typescript", "coding-agent", "claude-code", "codex", "github-copilot"},
			"license":              "BSD-2-Clause",
			"repository":           map[string]any{"type": "git", "url": "git+https://github.com/lousy-agents/coach.git"},
			"bin":                  map[string]any{"coach": "bin/coach.js"},
			"files":                []any{"bin"},
			"engines":              map[string]any{"node": ">=24"},
			"optionalDependencies": pins,
			"publishConfig":        map[string]any{"access": "public"},
		}))
	})

	It("writes each platform package's manifest for one operating system and one CPU, with no script or dependency", func() {
		for _, build := range platformBuilds {
			operatingSystem, cpu := platformOf(build)

			Expect(released.packages[platformPackage(build.target)].manifest).To(Equal(map[string]any{
				"name":            platformPackage(build.target),
				"version":         "1.2.3",
				"description":     "The " + operatingSystem + " " + cpu + " binary for " + mainPackage + ", which is the package to install",
				"license":         "BSD-2-Clause",
				"repository":      map[string]any{"type": "git", "url": "git+https://github.com/lousy-agents/coach.git"},
				"files":           []any{"bin"},
				"os":              []any{operatingSystem},
				"cpu":             []any{cpu},
				"preferUnplugged": true,
				"publishConfig":   map[string]any{"access": "public"},
			}))
		}
	})

	It("writes the same bytes whatever the umask", func() {
		out := filepath.Join(GinkgoT().TempDir(), "packages")
		command := packCommand(released.archives, released.tag, out)
		command.Args = append([]string{"sh", "-c", `umask 077 && exec "$@"`, "sh"}, command.Args...)
		command.Path, command.Err = "/bin/sh", nil

		result := run(command)

		Expect(result.exitCode).To(BeZero(), result.stderr)
		Expect(digestsIn(out)).To(Equal(digestsIn(released.directory)))
	})

	It("writes into the folder that a link points to, and keeps the link", func() {
		directory := GinkgoT().TempDir()
		link := filepath.Join(GinkgoT().TempDir(), "linked")
		Expect(os.Symlink(directory, link)).To(Succeed())

		result := runPack(released.archives, released.tag, link)

		Expect(result.exitCode).To(BeZero(), result.stderr)
		Expect(digestsIn(directory)).To(Equal(digestsIn(released.directory)))
		Expect(os.Readlink(link)).To(Equal(directory))
	})

	It("writes into the current folder without replacing it", func() {
		directory := GinkgoT().TempDir()
		before, err := os.Stat(directory)
		Expect(err).NotTo(HaveOccurred())
		script, err := filepath.Abs(packScript)
		Expect(err).NotTo(HaveOccurred())
		command := exec.Command("node", script, "--archives", released.archives, "--tag", released.tag, "--out", ".")
		command.Dir = directory

		result := run(command)

		Expect(result.exitCode).To(BeZero(), result.stderr)
		Expect(digestsIn(directory)).To(Equal(digestsIn(released.directory)))
		after, err := os.Stat(directory)
		Expect(err).NotTo(HaveOccurred())
		Expect(os.SameFile(before, after)).To(BeTrue())
	})
})
