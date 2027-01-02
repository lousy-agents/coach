package main

import (
	"crypto/sha256"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// initSandbox is every place an install could land: a fresh HOME, the npm global prefix and cache, and TMPDIR all sit
// under root, and the host's tools come first on PATH from one directory.
type initSandbox struct {
	root, home, prefix, npmCache, tools string
	withNode                            bool
}

func newInitSandbox(tools ...string) initSandbox {
	GinkgoHelper()
	root := GinkgoT().TempDir()
	box := initSandbox{root: root, home: filepath.Join(root, "home"), prefix: filepath.Join(root, "prefix"),
		npmCache: filepath.Join(root, "npm-cache"), tools: filepath.Join(root, "tools")}
	for _, dir := range []string{box.home, box.prefix, box.npmCache, box.tools, filepath.Join(root, "tmp")} {
		Expect(os.Mkdir(dir, 0o755)).To(Succeed())
	}
	for _, name := range tools {
		if name == "npm" {
			// Some installs' npm is a script that finds its files from where it was started, which a link would move.
			Expect(os.WriteFile(filepath.Join(box.tools, name), []byte("#!/bin/sh\nexec '"+onPath(name)+"' \"$@\"\n"), 0o755)).To(Succeed())
			continue
		}
		box.withNode = box.withNode || name == "node"
		Expect(os.Symlink(onPath(name), filepath.Join(box.tools, name))).To(Succeed())
	}
	return box
}

func (box initSandbox) env() []string {
	path := box.tools
	if box.withNode {
		// npm's own script may need a shell and the base utilities.
		path += string(os.PathListSeparator) + "/usr/bin" + string(os.PathListSeparator) + "/bin"
	}
	return append(os.Environ(), "PATH="+path, "HOME="+box.home, "TMPDIR="+filepath.Join(box.root, "tmp"),
		"XDG_CACHE_HOME="+filepath.Join(box.home, ".cache"), "XDG_CONFIG_HOME="+filepath.Join(box.home, ".config"),
		"XDG_DATA_HOME="+filepath.Join(box.home, ".local", "share"),
		"npm_config_prefix="+box.prefix, "npm_config_cache="+box.npmCache)
}

func (box initSandbox) coachCache() string {
	if runtime.GOOS == "darwin" {
		return filepath.Join(box.home, "Library", "Caches", "coach")
	}
	return filepath.Join(box.home, ".cache", "coach")
}

// filesOutsideCaches lists every file under the sandbox that is in neither coach's cache nor one of npm's.
func (box initSandbox) filesOutsideCaches() []string {
	GinkgoHelper()
	var outside []string
	Expect(filepath.WalkDir(box.root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		// npm turns on Node's compile cache, which it keeps in TMPDIR.
		compileCache := filepath.Join(box.root, "tmp", "node-compile-cache")
		for _, allowed := range []string{box.coachCache(), box.npmCache, box.tools, compileCache} {
			if strings.HasPrefix(path, allowed+string(os.PathSeparator)) {
				return nil
			}
		}
		outside = append(outside, path)
		return nil
	})).To(Succeed())
	return outside
}

// contentsOf maps each entry under dir, apart from git's own directory, to its mode and what it holds.
func contentsOf(dir string) map[string]string {
	GinkgoHelper()
	contents := map[string]string{}
	Expect(filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.Name() == ".git" {
			return filepath.SkipDir
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		held := info.Mode().String()
		switch {
		case info.Mode()&fs.ModeSymlink != 0:
			target, err := os.Readlink(path)
			if err != nil {
				return err
			}
			held += " " + target
		case info.Mode().IsRegular():
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			sum := sha256.Sum256(data)
			held += " " + string(sum[:])
		}
		contents[path] = held
		return nil
	})).To(Succeed())
	return contents
}

// namesIn lists the entries of the directories the host's own tools are installed in.
func namesIn(tools ...string) []string {
	GinkgoHelper()
	var names []string
	for _, tool := range tools {
		dir := filepath.Dir(onPath(tool))
		entries, err := os.ReadDir(dir)
		Expect(err).NotTo(HaveOccurred())
		for _, entry := range entries {
			names = append(names, filepath.Join(dir, entry.Name()))
		}
	}
	return names
}

var _ = Describe("what coach codesignal --init installs for a TypeScript project", Label("ts-project-backend"), func() {
	var repo string

	BeforeEach(func() {
		repo = newTypeScriptShopRepo()
	})

	// unchanged runs --init in box and holds the repository, PATH and the npm global prefix to what they were.
	unchanged := func(box initSandbox) (initLanguagesReport, string) {
		GinkgoHelper()
		before, path, hostDirs := contentsOf(repo), contentsOf(box.tools), namesIn("node", "npm", "sh")

		report, stderr := runCoachInitLanguages(repo, box.env())

		Expect(contentsOf(repo)).To(Equal(before))
		Expect(contentsOf(box.tools)).To(Equal(path))
		Expect(namesIn("node", "npm", "sh")).To(Equal(hostDirs))
		Expect(filesUnder(box.prefix)).To(BeEmpty())
		Expect(box.filesOutsideCaches()).To(BeEmpty())
		return report, stderr
	}

	It("AC-3.2: writes only coach's cache and npm's when it fetches the compiler into an empty cache", func() {
		box := newInitSandbox("git", "node", "npm")

		report, stderr := unchanged(box)

		Expect(report.Status).To(Equal("proposed"), "report: %+v\nstderr: %s", report, stderr)
		Expect(stderr).To(ContainSubstring("downloading TypeScript"))
		Expect(filesUnder(box.coachCache())).NotTo(BeEmpty())
	})

	DescribeTable("AC-3.2: names the next step and installs nothing where a prerequisite is missing",
		func(tools []string, removed, next string) {
			Expect(os.RemoveAll(filepath.Join(repo, removed))).To(Succeed())
			box := newInitSandbox(tools...)

			report, stderr := unchanged(box)

			Expect(report.Status).To(Equal("needs_prerequisite"), "report: %+v\nstderr: %s", report, stderr)
			Expect(report.NextAction.Kind).To(Equal(next))
			Expect(box.coachCache()).NotTo(BeADirectory())
			Expect(filesUnder(box.npmCache)).To(BeEmpty())
		},
		Entry("no Node on PATH", []string{"git", "npm"}, "nothing-removed", "install_node"),
		Entry("no TypeScript in the project", []string{"git", "node", "npm"}, "node_modules", "add_compiler"),
	)
})
