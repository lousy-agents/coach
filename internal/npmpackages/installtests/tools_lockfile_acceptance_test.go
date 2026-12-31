package installtests

import (
	"encoding/json"
	"os"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"golang.org/x/mod/semver"
)

// The npm releases ship their dependencies inside their own tarballs, where no override reaches.
var bundledNpmTrees = []string{"node_modules/npm10/", "node_modules/npm11/", "node_modules/npm12/"}

// installedVersions lists the versions of a package that the lock file installs outside the bundled npm trees, by path.
func installedVersions(name string) map[string]string {
	GinkgoHelper()
	content, err := os.ReadFile("tools/package-lock.json")
	Expect(err).NotTo(HaveOccurred())
	var lock struct {
		Packages map[string]struct {
			Version string `json:"version"`
		} `json:"packages"`
	}
	Expect(json.Unmarshal(content, &lock)).To(Succeed())
	versions := map[string]string{}
	for path, entry := range lock.Packages {
		if strings.HasSuffix(path, "node_modules/"+name) && !inBundledNpmTree(path) {
			versions[path] = entry.Version
		}
	}
	return versions
}

func inBundledNpmTree(path string) bool {
	for _, tree := range bundledNpmTrees {
		if strings.HasPrefix(path, tree) {
			return true
		}
	}
	return false
}

var _ = Describe("the lock file of the install tests' tools", func() {
	It("installs no minimatch below 11.0.25 outside the bundled npm trees", func() {
		versions := installedVersions("minimatch")
		Expect(versions).NotTo(BeEmpty(), "the local registry depends on minimatch")
		for path, version := range versions {
			Expect(semver.Compare("v"+version, "v11.0.25")).To(BeNumerically(">=", 0), "%s is %s", path, version)
		}
	})
})
