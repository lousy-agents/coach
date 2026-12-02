//go:build unix

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// --build-target asks go which files ship, so a go runs. It is the go that the person's PATH names outside the repository: an entry
// that is relative, or that leads into the repository or into the copy of it that go reads, is not a place to look for it.
var _ = Describe("the go that a --build-target asks which files ship is found outside the repository", func() {
	var repo, marker string
	var realGo string

	shim := func(dir string) {
		GinkgoHelper()
		Expect(os.MkdirAll(dir, 0o755)).To(Succeed())
		script := fmt.Sprintf("#!/bin/sh\necho ran >> %q\nexec %q \"$@\"\n", marker, realGo)
		Expect(os.WriteFile(filepath.Join(dir, "go"), []byte(script), 0o755)).To(Succeed())
	}

	scan := func(path string) (stdout, stderr []byte, exitCode int) {
		GinkgoHelper()
		git, err := exec.LookPath("git")
		Expect(err).NotTo(HaveOccurred(), "git is needed on PATH")
		env := append(withoutVariable(os.Environ(), "PATH"), "PATH="+path+":"+filepath.Dir(git))
		return runCoachBinary(commandPath, repo, env, "codesignal", "--baseline", "--build-target", "./cmd/app", "--format=json")
	}

	BeforeEach(func() {
		var err error
		realGo, err = exec.LookPath("go")
		Expect(err).NotTo(HaveOccurred(), "go is needed on PATH")
		marker = filepath.Join(GinkgoT().TempDir(), "marker")
		repo = newTempGitRepo()
		commitFile(repo, "go.mod", "module example.com/lookupfixture\n\ngo 1.25.0\n")
		commitFile(repo, "cmd/app/main.go", "package main\n\nimport _ \"example.com/lookupfixture/shipping\"\n\nfunc main() {}\n")
		commitFile(repo, "shipping/shipping.go", "package shipping\n\nfunc Update(input *int) {\n\t*input = 1\n}\n")
	})

	expectScanned := func(stdout, stderr []byte, exitCode int) {
		GinkgoHelper()
		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		Expect(sourceScopeForPath(stdout, "shipping/shipping.go")).To(Equal("production"), "go was run, and said that the file ships: %.400s", stdout)
	}

	It("runs a go that a PATH entry outside the repository names (control)", func() {
		outside := filepath.Join(GinkgoT().TempDir(), "bin")
		shim(outside)

		expectScanned(scan(outside + ":" + filepath.Dir(realGo)))

		Expect(marker).To(BeAnExistingFile(), "the go of the first PATH entry was not the one that ran")
	})

	It("does not run a go that a PATH entry inside the repository names", func() {
		inside := filepath.Join(repo, "tools", "bin")
		shim(inside)

		expectScanned(scan(inside + ":" + filepath.Dir(realGo)))

		Expect(marker).NotTo(BeAnExistingFile(), "a go inside the repository ran")
	})

	It("does not run a go that a relative PATH entry names, and goes on to the go outside", func() {
		shim(filepath.Join(repo, "tools", "bin"))

		expectScanned(scan(strings.Join([]string{"tools/bin", filepath.Dir(realGo)}, ":")))

		Expect(marker).NotTo(BeAnExistingFile(), "a go that a relative entry names ran")
	})

	It("says that go was not found when only the repository names one", func() {
		inside := filepath.Join(repo, "tools", "bin")
		shim(inside)

		_, stderr, exitCode := scan(inside)

		Expect(exitCode).NotTo(BeZero())
		Expect(string(stderr)).To(ContainSubstring("go was not found on PATH outside the repository"), "%s", stderr)
		Expect(marker).NotTo(BeAnExistingFile(), "a go inside the repository ran")
	})
})

// What go runs while it answers is looked up on the same PATH, so the programs go runs are not the repository's either. Fetching a
// module whose path names a repository is such a case: go asks git, by name, what the repository holds.
var _ = Describe("the programs that go runs for a --build-target are found outside the repository", func() {
	var repo, marker, realGit string

	gitShim := func(dir string) {
		GinkgoHelper()
		Expect(os.MkdirAll(dir, 0o755)).To(Succeed())
		script := fmt.Sprintf("#!/bin/sh\ncase \"$*\" in *ls-remote*) echo ran >> %q;; esac\nexec %q \"$@\"\n", marker, realGit)
		Expect(os.WriteFile(filepath.Join(dir, "git"), []byte(script), 0o755)).To(Succeed())
	}

	scan := func(first string) {
		GinkgoHelper()
		realGo, err := exec.LookPath("go")
		Expect(err).NotTo(HaveOccurred(), "go is needed on PATH")
		path := strings.Join([]string{first, filepath.Dir(realGo), filepath.Dir(realGit)}, ":")
		env := append(withoutVariable(os.Environ(), "PATH"), "PATH="+path, "GOPROXY=direct", "GOSUMDB=off", "GOFLAGS=-mod=mod")
		_, _, _ = runCoachBinary(commandPath, repo, env, "codesignal", "--baseline", "--build-target", "./cmd/app", "--format=json")
	}

	BeforeEach(func() {
		var err error
		realGit, err = exec.LookPath("git")
		Expect(err).NotTo(HaveOccurred(), "git is needed on PATH")
		marker = filepath.Join(GinkgoT().TempDir(), "marker")
		repo = newTempGitRepo()
		commitFile(repo, "go.mod", "module example.com/fetchfixture\n\ngo 1.25.0\n\nrequire example.invalid/x.git v1.0.0\n")
		commitFile(repo, "cmd/app/main.go", "package main\n\nimport _ \"example.invalid/x.git\"\n\nfunc main() {}\n")
	})

	It("runs the git that a PATH entry outside the repository names when go fetches a module (control)", func() {
		outside := filepath.Join(GinkgoT().TempDir(), "bin")
		gitShim(outside)

		scan(outside)

		Expect(marker).To(BeAnExistingFile(), "go did not ask git, so this row proves nothing")
	})

	It("does not run a git that a PATH entry inside the repository names", func() {
		inside := filepath.Join(repo, "tools", "bin")
		gitShim(inside)

		scan(inside)

		Expect(marker).NotTo(BeAnExistingFile(), "a git inside the repository ran")
	})
})

// A version manager's go reads the configuration of the directory it is started in, and of the directories above it. go is started
// from a directory of its own, so that the configuration the repository commits is not what it reads, and it is told the directory
// of the copy of the repository to read.
var _ = Describe("the go that a --build-target runs does not read the repository's version-manager configuration", func() {
	var repo, marker string

	versionManagerGo := func(dir string) {
		GinkgoHelper()
		realGo, err := exec.LookPath("go")
		Expect(err).NotTo(HaveOccurred(), "go is needed on PATH")
		Expect(os.MkdirAll(dir, 0o755)).To(Succeed())
		script := fmt.Sprintf(`#!/bin/sh
d=$PWD
while [ "$d" != "/" ]; do
  [ "$d" = "$MISE_CEILING_PATHS" ] && break
  if [ -f "$d/mise.toml" ] || [ -f "$d/.tool-versions" ]; then echo read >> %q; break; fi
  d=$(dirname "$d")
done
exec %q "$@"
`, marker, realGo)
		Expect(os.WriteFile(filepath.Join(dir, "go"), []byte(script), 0o755)).To(Succeed())
	}

	BeforeEach(func() {
		marker = filepath.Join(GinkgoT().TempDir(), "marker")
		repo = newTempGitRepo()
		commitFile(repo, "go.mod", "module example.com/managedfixture\n\ngo 1.25.0\n")
		commitFile(repo, "mise.toml", "[tools]\ngo = \"1.25\"\n")
		commitFile(repo, ".tool-versions", "golang 1.25.0\n")
		commitFile(repo, "cmd/app/main.go", "package main\n\nfunc main() {}\n")
	})

	It("is a go that reads the configuration of the directory it starts in (the control of this row)", func() {
		shims := filepath.Join(GinkgoT().TempDir(), "bin")
		versionManagerGo(shims)
		command := exec.Command(filepath.Join(shims, "go"), "version")
		command.Dir = repo

		Expect(command.Run()).To(Succeed())

		Expect(marker).To(BeAnExistingFile(), "the go of this row does not read configuration, so the row proves nothing")
	})

	It("is not started in a directory under which configuration is read, below the one the search is stopped at", func() {
		shims := filepath.Join(GinkgoT().TempDir(), "bin")
		versionManagerGo(shims)
		git, err := exec.LookPath("git")
		Expect(err).NotTo(HaveOccurred())
		temporary := GinkgoT().TempDir()
		Expect(os.WriteFile(filepath.Join(temporary, "mise.toml"), []byte("[tools]\ngo = \"1.25\"\n"), 0o644)).To(Succeed())
		env := append(withoutVariable(withoutVariable(os.Environ(), "PATH"), "TMPDIR"), "PATH="+shims+":"+filepath.Dir(git), "TMPDIR="+temporary)

		stdout, stderr, exitCode := runCoachBinary(commandPath, repo, env, "codesignal", "--baseline", "--build-target", "./cmd/app", "--format=json")

		Expect(exitCode).To(Equal(0), "stderr: %s stdout: %.300s", stderr, stdout)
		Expect(marker).NotTo(BeAnExistingFile(), "go was started where configuration above it is read")
	})

	It("is not started in a directory that holds the repository's configuration", func() {
		shims := filepath.Join(GinkgoT().TempDir(), "bin")
		versionManagerGo(shims)
		git, err := exec.LookPath("git")
		Expect(err).NotTo(HaveOccurred())
		env := append(withoutVariable(os.Environ(), "PATH"), "PATH="+shims+":"+filepath.Dir(git))

		stdout, stderr, exitCode := runCoachBinary(commandPath, repo, env, "codesignal", "--baseline", "--build-target", "./cmd/app", "--format=json")

		Expect(exitCode).To(Equal(0), "stderr: %s stdout: %.300s", stderr, stdout)
		Expect(marker).NotTo(BeAnExistingFile(), "go was started where the repository's configuration is read")
	})
})

func withoutVariable(environment []string, name string) []string {
	kept := make([]string, 0, len(environment))
	for _, entry := range environment {
		if !strings.HasPrefix(entry, name+"=") {
			kept = append(kept, entry)
		}
	}
	return kept
}
