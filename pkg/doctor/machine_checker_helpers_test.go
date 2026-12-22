package doctor_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// checker checks the checkout at dir, on this machine as the process finds it, and returns the report's JSON. The
// machine-independence specs hold a checker as a black box, so each runs unchanged against the library and against a
// deliberately machine-dependent stub.
type checker func(dir string) string

// checkThroughOSFS is the library as the package documents it for a real checkout: osfs over the directory.
func checkThroughOSFS(dir string) string {
	return marshalled(runListing(doctor.Input{FS: osfsAt(dir)}))
}

// checkThroughMapFS is the library over an fstest.MapFS that holds the checkout's bytes and links, read without
// following a link.
func checkThroughMapFS(dir string) string {
	return marshalled(runListing(doctor.Input{FS: copyCheckout(dir, refuseUnlisted)}))
}

// listingRefusal says what a copy does with a directory it cannot list: fail the test, or leave it empty.
type listingRefusal func(dir string, err error) error

func refuseUnlisted(dir string, err error) error {
	Expect(err).NotTo(HaveOccurred(), "copying the checkout at %s", dir)
	return err
}

// copyCheckout reads dir into an fstest.MapFS without following a link: a link keeps its text, a directory its mode,
// a file its bytes.
func copyCheckout(dir string, refused listingRefusal) fstest.MapFS {
	tree := fstest.MapFS{}
	Expect(filepath.WalkDir(dir, func(at string, entry fs.DirEntry, err error) error {
		if err != nil {
			return refused(at, err)
		}
		rel, relErr := filepath.Rel(dir, at)
		Expect(relErr).NotTo(HaveOccurred())
		if rel != "." {
			tree[filepath.ToSlash(rel)] = copiedEntry(at, entry)
		}
		return nil
	})).To(Succeed())
	return tree
}

func copiedEntry(at string, entry fs.DirEntry) *fstest.MapFile {
	switch {
	case entry.Type()&fs.ModeSymlink != 0:
		target, err := os.Readlink(at)
		Expect(err).NotTo(HaveOccurred())
		return link(target)
	case entry.IsDir():
		return &fstest.MapFile{Mode: fs.ModeDir | 0o755}
	default:
		data, err := os.ReadFile(at)
		Expect(err).NotTo(HaveOccurred())
		return &fstest.MapFile{Data: data, Mode: 0o644}
	}
}

// useHome points HOME and XDG_CONFIG_HOME at home for the rest of the spec, so a check that read either would read
// home and nothing of the machine's user.
func useHome(home, config string) {
	GinkgoT().Setenv("HOME", home)
	GinkgoT().Setenv("XDG_CONFIG_HOME", config)
}

// emptyHome is a new empty folder, used as HOME and XDG_CONFIG_HOME.
func emptyHome() string {
	home := filepath.Join(GinkgoT().TempDir(), "home")
	Expect(os.MkdirAll(home, 0o755)).To(Succeed())
	return home
}

// isolateHome sets HOME and XDG_CONFIG_HOME to a new empty folder, as every machine-independence spec runs.
func isolateHome() {
	home := emptyHome()
	useHome(home, home)
}
