package main

import (
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"golang.org/x/mod/module"
	modzip "golang.org/x/mod/zip"
)

const coachModule = "github.com/lousy-agents/coach"

// sourceFile is one file of the module that a build of coach reads, with its path from the module root.
type sourceFile struct {
	root string
	path string
}

func (file sourceFile) Path() string { return file.path }
func (file sourceFile) Lstat() (os.FileInfo, error) {
	return os.Lstat(filepath.Join(file.root, file.path))
}
func (file sourceFile) Open() (io.ReadCloser, error) {
	return os.Open(filepath.Join(file.root, file.path))
}

// isShippedSource says whether a build of coach reads the file, which leaves out tests and their data.
func isShippedSource(path string) bool {
	return !strings.HasSuffix(path, "_test.go") && !strings.Contains(path, "/testdata/")
}

func coachSource() []modzip.File {
	GinkgoHelper()
	root := repositoryRoot()
	files := []modzip.File{sourceFile{root, "go.mod"}, sourceFile{root, "go.sum"}, sourceFile{root, "LICENSE"}}
	for _, tree := range []string{"cmd/coach", "internal", "pkg"} {
		Expect(fs.WalkDir(os.DirFS(root), tree, func(path string, entry fs.DirEntry, err error) error {
			if err == nil && entry.Type().IsRegular() && isShippedSource(path) {
				files = append(files, sourceFile{root, path})
			}
			return err
		})).To(Succeed())
	}
	return files
}

// moduleUser runs go as a user of the published module does. It downloads only from a module proxy on this disk, and
// nothing in the settings of the machine or its user reaches it.
type moduleUser struct {
	directory string
	bin       string
	env       []string
}

func userOfCoachModule(version string) moduleUser {
	GinkgoHelper()
	proxy, bin := GinkgoT().TempDir(), GinkgoT().TempDir()
	publishCoachModule(proxy, version)
	downloads := filepath.Join(goSetting("GOMODCACHE"), "cache", "download")
	return moduleUser{directory: GinkgoT().TempDir(), bin: bin, env: sealedGoEnvironment(
		"GOBIN="+bin, "GOMODCACHE="+GinkgoT().TempDir(), "GOPRIVATE=", "GONOPROXY=none", "GONOSUMDB=", "GOSUMDB=off",
		"GOPROXY=file://"+proxy+",file://"+downloads+",off")}
}

func sealedGoEnvironment(extra ...string) []string {
	return environmentNamingNoRepository(append([]string{"GOENV=off", "CGO_ENABLED=0", "GOFLAGS=", "GOWORK=off"}, extra...)...)
}

func (user moduleUser) runGo(arguments ...string) {
	GinkgoHelper()
	command := exec.Command("go", arguments...)
	command.Dir, command.Env = user.directory, user.env
	output, err := command.CombinedOutput()
	Expect(err).NotTo(HaveOccurred(), "go %s: %s", strings.Join(arguments, " "), output)
}

// install builds coach with `go install` and the arguments. -trimpath lets the builds of several specs share Go's
// build cache, because each has a module cache of its own.
func (user moduleUser) install(arguments ...string) string {
	GinkgoHelper()
	user.runGo(append([]string{"install", "-trimpath", "-modcacherw"}, arguments...)...)
	return filepath.Join(user.bin, "coach")
}

func installCoachModule(version string, flags ...string) string {
	GinkgoHelper()
	return userOfCoachModule(version).install(append(flags, coachModule+"/cmd/coach@"+version)...)
}

// pinCoachAsTool makes the user's folder a module that names coach as a tool.
func (user moduleUser) pinCoachAsTool(version string) {
	GinkgoHelper()
	user.runGo("mod", "init", "example.com/team")
	user.runGo("get", "-modcacherw", "-tool", coachModule+"/cmd/coach@"+version)
}

func publishCoachModule(proxy, version string) {
	GinkgoHelper()
	directory := filepath.Join(proxy, coachModule, "@v")
	Expect(os.MkdirAll(directory, 0o755)).To(Succeed())
	archive, err := os.Create(filepath.Join(directory, version+".zip"))
	Expect(err).NotTo(HaveOccurred())
	Expect(modzip.Create(archive, module.Version{Path: coachModule, Version: version}, coachSource())).To(Succeed())
	Expect(archive.Close()).To(Succeed())

	manifest, err := os.ReadFile(filepath.Join(repositoryRoot(), "go.mod"))
	Expect(err).NotTo(HaveOccurred())
	Expect(os.WriteFile(filepath.Join(directory, version+".mod"), manifest, 0o644)).To(Succeed())
	info, err := json.Marshal(map[string]any{"Version": version, "Time": time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)})
	Expect(err).NotTo(HaveOccurred())
	Expect(os.WriteFile(filepath.Join(directory, version+".info"), info, 0o644)).To(Succeed())
	Expect(os.WriteFile(filepath.Join(directory, "list"), nil, 0o644)).To(Succeed())
	Expect(os.WriteFile(filepath.Join(proxy, coachModule, "@latest"), info, 0o644)).To(Succeed())
}

func goSetting(name string) string {
	GinkgoHelper()
	output, err := exec.Command("go", "env", name).Output()
	Expect(err).NotTo(HaveOccurred())
	return strings.TrimSpace(string(output))
}

// commitEverything makes the user's folder a Git repository, which Go could mistake for the source of coach.
func (user moduleUser) commitEverything() {
	GinkgoHelper()
	runGitInRepo(user.directory, "init", "--quiet")
	runGitInRepo(user.directory, "add", "--all", "--force")
	runGitInRepo(user.directory, "commit", "--quiet", "-m", "pin coach")
}

func copyCoachSource(directory string) {
	GinkgoHelper()
	for _, file := range coachSource() {
		target := filepath.Join(directory, file.Path())
		Expect(os.MkdirAll(filepath.Dir(target), 0o755)).To(Succeed())
		body, err := os.ReadFile(filepath.Join(repositoryRoot(), file.Path()))
		Expect(err).NotTo(HaveOccurred())
		Expect(os.WriteFile(target, body, 0o644)).To(Succeed())
	}
}

// buildCoachInTaggedCheckout builds coach in a clean Git checkout of a tag. With -buildvcs=true, Go stamps the build
// with the tag's version.
func buildCoachInTaggedCheckout(tag, stamping string) string {
	GinkgoHelper()
	repo := newTempGitRepo()
	copyCoachSource(repo)
	runGitInRepo(repo, "add", "--all", "--force")
	runGitInRepo(repo, "commit", "--quiet", "-m", "release")
	runGitInRepo(repo, "tag", "--no-sign", tag)

	return buildCoachIn(repo, stamping, "./cmd/coach")
}

func buildCoachFromFiles() string {
	GinkgoHelper()
	directory := filepath.Join(repositoryRoot(), "cmd", "coach")
	list := exec.Command("go", "list", "-f", `{{join .GoFiles " "}}`, ".")
	list.Dir, list.Env = directory, sealedGoEnvironment()
	files, err := list.Output()
	Expect(err).NotTo(HaveOccurred())
	return buildCoachIn(directory, strings.Fields(string(files))...)
}

func buildCoachIn(directory string, arguments ...string) string {
	GinkgoHelper()
	binary := filepath.Join(GinkgoT().TempDir(), "coach")
	build := exec.Command("go", append([]string{"build", "-trimpath", "-o", binary}, arguments...)...)
	build.Dir, build.Env = directory, sealedGoEnvironment()
	output, err := build.CombinedOutput()
	Expect(err).NotTo(HaveOccurred(), "go build: %s", output)
	return binary
}
